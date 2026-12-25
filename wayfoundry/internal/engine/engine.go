// Package engine implements the Wayfoundry 0.1 deterministic graph execution engine,
// durable external-effect and approval protocols, L2 crash recovery, and event-sourced
// run projections per WF-SCHEDULE-001..009, WF-EFFECT-001..018, WF-APPROVAL-001..013,
// WF-RECOVERY-001..016, and WF-API-001..007.
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/prompt"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
)

// Clock provides injectable time for deterministic L1 testing (WF-PERSIST-007).
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

// FaultHook allows deterministic crash-recovery tests to halt at specific durable boundaries (WF-FAULT-001..005).
type FaultHook func(boundary string) error

// Options configures an Engine instance.
type Options struct {
	Config                *config.Resolved
	Manifest              *manifest.ApplicationManifest
	Registry              generated.Registry
	Store                 store.Store
	ContractSchemas       map[string]map[string]any   // contract_id -> parsed JSON schema map
	PromptTemplates       map[string]*prompt.Template // node_id -> parsed prompt template
	Clock                 Clock
	UUIDs                 canon.UUIDSource
	RandomSeed            uint64
	HasRandomSeed         bool
	AcknowledgeL1DataLoss bool
	SkipStartupRecovery   bool
	SkipRegistryCheck     bool // allow metadata-only operations (e.g. CancelRun) without compiled Go adapters/handlers
	FaultHook             FaultHook
	RetrySleepFn          func(context.Context, time.Duration) error
	MaxToolRetries        *int
}

// Engine is the Wayfoundry 0.1 single-process execution runtime.
type Engine struct {
	cfg             *config.Resolved
	manifest        *manifest.ApplicationManifest
	registry        generated.Registry
	store           store.Store
	contractSchemas map[string]map[string]any
	promptTemplates map[string]*prompt.Template
	clock           Clock
	uuids           canon.UUIDSource
	randSeed        uint64
	hasRandSeed     bool
	faultHook       FaultHook
	retrySleepFn    func(context.Context, time.Duration) error
	maxToolRetries  int

	mu           sync.Mutex
	activeCancel map[string]context.CancelFunc
	shuttingDown bool
}

// PublicError is the transport-safe public API error carrying code, safe message, correlation ID, retry hint, and entity ID (WF-API-006).
type PublicError struct {
	Failure       cap.FailureData `json:"failure"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	EntityID      string          `json:"entity_id,omitempty"`
}

func (e *PublicError) Error() string {
	return fmt.Sprintf("%s (%s): %s", e.Failure.Code, e.Failure.Kind, e.Failure.Message)
}

// New validates startup bindings, digests, L1 acknowledgment, and runs L2 recovery before accepting work (WF-CONFIG-010, WF-GENERATOR-007).
func New(opts Options) (*Engine, error) {
	if opts.Config == nil {
		return nil, errors.New("WF-CONFIG-010: missing resolved configuration")
	}
	if opts.Store == nil {
		return nil, errors.New("WF-CONFIG-010: missing store backend")
	}
	// Verify durability profile agrees with store backend (WF-PROFILE-005)
	if opts.Config.Durability != opts.Store.Profile() {
		return nil, fmt.Errorf("WF-PROFILE-005: configured durability %s does not match store profile %s", opts.Config.Durability, opts.Store.Profile())
	}
	// WF-PERSIST-008: outside test, L1 requires explicit acknowledgment flag.
	if opts.Config.Durability == "L1" && opts.Config.Environment != "test" && !opts.AcknowledgeL1DataLoss {
		return nil, errors.New("WF-PERSIST-008: starting L1 outside test environment requires --acknowledge-l1-data-loss")
	}

	m := opts.Manifest
	if m == nil && len(opts.Registry.ManifestJSON) > 0 {
		var err error
		m, err = manifest.ParseAndValidate(opts.Registry.ManifestJSON)
		if err != nil {
			return nil, fmt.Errorf("WF-CONFORMANCE-005: %w", err)
		}
	}
	if m == nil {
		return nil, errors.New("WF-GRAPH-003: missing compiled application manifest")
	}
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("WF-CONFORMANCE-005: %w", err)
	}
	// Verify manifest internal definition digest integrity (WF-COMPILER-012)
	if m.DefinitionDigest != "" {
		if computed, derr := m.ComputeDefinitionDigest(); derr == nil && computed != m.DefinitionDigest {
			return nil, fmt.Errorf("WF-COMPILER-012: manifest definition_digest %s does not match computed %s", m.DefinitionDigest, computed)
		}
	}
	// Verify registry definition digest matches manifest (WF-GRAPH-003, WF-COMPILER-011..012)
	if opts.Registry.DefinitionDigest != "" && opts.Registry.DefinitionDigest != m.DefinitionDigest {
		return nil, fmt.Errorf("WF-CONFORMANCE-005: registry definition_digest %s disagrees with manifest %s",
			opts.Registry.DefinitionDigest, m.DefinitionDigest)
	}

	// Verify every manifest graph, tool, and referenced model provider is bound in Registry (WF-GENERATOR-007)
	if !opts.SkipRegistryCheck {
		for _, g := range m.Graphs {
			if _, ok := opts.Registry.Graphs[g.GraphID]; !ok {
				return nil, fmt.Errorf("WF-GENERATOR-007: manifest graph %s missing from registry", g.GraphID)
			}
			for _, profName := range g.DeclaredModels {
				if opts.Config.Models == nil {
					return nil, fmt.Errorf("WF-MODEL-002: graph %s uses model profile %q but models config is missing", g.GraphID, profName)
				}
				prof, ok := opts.Config.Models.Profiles[profName]
				if !ok {
					return nil, fmt.Errorf("WF-MODEL-002: model profile %q missing from models config", profName)
				}
				if _, bound := opts.Registry.ModelProviders[prof.Provider]; !bound {
					return nil, fmt.Errorf("WF-GENERATOR-007: model provider %q required by profile %q is unbound", prof.Provider, profName)
				}
			}
		}
		for _, t := range m.Tools {
			if _, ok := opts.Registry.Tools[t.ToolID]; !ok {
				return nil, fmt.Errorf("WF-GENERATOR-007: manifest tool %s missing from registry", t.ToolID)
			}
		}
	}

	clk := opts.Clock
	if clk == nil {
		clk = realClock{}
	}
	uuids := opts.UUIDs
	if uuids == nil {
		uuids = canon.NewRandomUUIDv7Source(clk.Now)
	}
	schemas := opts.ContractSchemas
	if schemas == nil {
		schemas = make(map[string]map[string]any)
	}
	prompts := opts.PromptTemplates
	if prompts == nil {
		prompts = make(map[string]*prompt.Template)
	}

	maxToolRetries := 2
	if opts.MaxToolRetries != nil && *opts.MaxToolRetries >= 0 {
		maxToolRetries = *opts.MaxToolRetries
	}

	e := &Engine{
		cfg:             opts.Config,
		manifest:        m,
		registry:        opts.Registry,
		store:           opts.Store,
		contractSchemas: schemas,
		promptTemplates: prompts,
		clock:           clk,
		uuids:           uuids,
		randSeed:        opts.RandomSeed,
		hasRandSeed:     opts.HasRandomSeed || opts.RandomSeed != 0,
		faultHook:       opts.FaultHook,
		retrySleepFn:    opts.RetrySleepFn,
		maxToolRetries:  maxToolRetries,
		activeCancel:    make(map[string]context.CancelFunc),
	}

	// WF-RECOVERY-001: Startup recovery completes before accepting work on L2.
	if opts.Store.Profile() == "L2" && !opts.SkipStartupRecovery {
		if err := e.RecoverAll(context.Background()); err != nil {
			return nil, fmt.Errorf("WF-RECOVERY-001: startup recovery failed: %w", err)
		}
	}

	return e, nil
}

// StartRunRequest carries validated inputs for StartRun (WF-API-002..003).
type StartRunRequest struct {
	GraphID        string
	InputJSON      []byte
	Principal      config.Principal
	IdempotencyKey string
	CorrelationID  string
	Wait           bool
}

// StartRunResponse returns the accepted UUIDv7 workflow and run IDs (WF-API-003).
type StartRunResponse struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
	Status     string `json:"status"`
}

// StartRun validates graph ID, input contract, effective limits, idempotency, persists run.created,
// and executes (synchronously if Wait is true, or asynchronously in background).
func (e *Engine) StartRun(ctx context.Context, req StartRunRequest) (StartRunResponse, error) {
	e.mu.Lock()
	if e.shuttingDown {
		e.mu.Unlock()
		return StartRunResponse{}, &PublicError{
			Failure: cap.FailureData{Kind: "unavailable", Code: "RUNTIME_SHUTTING_DOWN", Message: "runtime is shutting down", Retryable: true},
		}
	}
	e.mu.Unlock()

	graphRec, ok := e.manifest.FindGraph(req.GraphID)
	if !ok {
		return StartRunResponse{}, &PublicError{
			Failure:  cap.FailureData{Kind: "not_found", Code: "GRAPH_NOT_FOUND", Message: fmt.Sprintf("graph %q not found in manifest", req.GraphID)},
			EntityID: req.GraphID,
		}
	}
	if req.Principal.PrincipalID == "" || req.Principal.PrincipalClass == "" {
		return StartRunResponse{}, &PublicError{
			Failure: cap.FailureData{Kind: "authentication", Code: "UNAUTHENTICATED_PRINCIPAL", Message: "authenticated principal is required"},
		}
	}

	// Fail closed before accepting a run when explicit default-deny policies exist and the caller's
	// principal_class has zero invoke grants anywhere in the graph's transitive tool closure.
	if e.cfg.HasExplicitPolicies {
		if closure, cerr := e.manifest.TransitiveClosure(req.GraphID); cerr == nil && len(closure.ToolIDs) > 0 {
			if !e.cfg.HasAnyInvokeGrantForClosure(req.Principal, closure.GraphIDs, closure.ToolIDs) {
				return StartRunResponse{}, &PublicError{
					Failure: cap.FailureData{
						Kind:    "authorization",
						Code:    "RUN_AUTHORIZATION_DENIED",
						Message: fmt.Sprintf("default deny: principal class %q has no invoke grants for graph %s in environment %q", req.Principal.PrincipalClass, req.GraphID, e.cfg.Environment),
					},
					EntityID: req.GraphID,
				}
			}
		}
	}

	// Strictly validate input JSON and check contract schema (WF-API-003, WF-CONTRACT-003..006)
	inputDigest, canonInput, err := canon.DigestRawJSON(req.InputJSON)
	if err != nil {
		return StartRunResponse{}, &PublicError{
			Failure:  cap.FailureData{Kind: "validation", Code: "INVALID_INPUT_JSON", Message: err.Error()},
			EntityID: req.GraphID,
		}
	}
	if int64(len(canonInput)) > config.MaxStateBytes {
		return StartRunResponse{}, &PublicError{
			Failure:  cap.FailureData{Kind: "validation", Code: "INPUT_TOO_LARGE", Message: "input exceeds size ceiling"},
			EntityID: req.GraphID,
		}
	}
	if err := e.validateContract(graphRec.InputSchema, canonInput); err != nil {
		return StartRunResponse{}, &PublicError{
			Failure:  cap.FailureData{Kind: "validation", Code: "INPUT_CONTRACT_VIOLATION", Message: err.Error()},
			EntityID: req.GraphID,
		}
	}

	// Check caller idempotency key (WF-API-002..003, WF-PERSIST-026)
	reqDigest, _, err := canon.DigestJSON(map[string]any{
		"graph_id":     req.GraphID,
		"input_digest": inputDigest,
	})
	if err != nil {
		return StartRunResponse{}, err
	}
	if req.IdempotencyKey != "" {
		cached, found, err := e.store.CheckIdempotency("start_run", req.Principal.PrincipalID, req.IdempotencyKey, reqDigest)
		if err != nil {
			return StartRunResponse{}, &PublicError{
				Failure: cap.FailureData{Kind: "conflict", Code: "IDEMPOTENCY_CONFLICT", Message: err.Error()},
			}
		}
		if found {
			var prev StartRunResponse
			if err := json.Unmarshal(cached, &prev); err == nil {
				if cur, gerr := e.store.GetRun(prev.RunID); gerr == nil {
					prev.Status = cur.Status
				}
				return prev, nil
			}
		}
	}

	effLimits := manifest.GraphLimits{
		WallClockMS: config.ResolveRuntimeLimit(graphRec.Limits.WallClockMS, e.cfg.BaseLimits.WallClockMS, e.cfg.Limits.WallClockMS),
		Transitions: config.ResolveRuntimeLimit(graphRec.Limits.Transitions, e.cfg.BaseLimits.Transitions, e.cfg.Limits.Transitions),
		ModelCalls:  config.ResolveRuntimeLimit(graphRec.Limits.ModelCalls, e.cfg.BaseLimits.ModelCalls, e.cfg.Limits.ModelCalls),
		ToolCalls:   config.ResolveRuntimeLimit(graphRec.Limits.ToolCalls, e.cfg.BaseLimits.ToolCalls, e.cfg.Limits.ToolCalls),
		Retries:     config.ResolveRuntimeLimit(graphRec.Limits.Retries, e.cfg.BaseLimits.Retries, e.cfg.Limits.Retries),
		Concurrency: config.ResolveRuntimeLimit(graphRec.Limits.Concurrency, e.cfg.BaseLimits.Concurrency, e.cfg.Limits.Concurrency),
	}

	now := e.clock.Now().UTC()
	nowStr := canon.FormatTimestamp(now)
	deadlineStr := canon.FormatTimestamp(now.Add(time.Duration(effLimits.WallClockMS) * time.Millisecond))

	workflowID := e.uuids.NewUUIDv7()
	runID := e.uuids.NewUUIDv7()
	attemptID := e.uuids.NewUUIDv7()
	var corrPtr *string
	if req.CorrelationID != "" && canon.IsValidUUIDv7(req.CorrelationID) {
		c := req.CorrelationID
		corrPtr = &c
	}

	evID := e.uuids.NewUUIDv7()
	createdData := map[string]any{
		"workflow_id":       workflowID,
		"status":            "queued",
		"definition_digest": e.manifest.DefinitionDigest,
		"principal":         req.Principal,
	}
	if req.IdempotencyKey != "" {
		createdData["idempotency_key"] = req.IdempotencyKey
	}
	createdEv := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          evID,
		RunID:            runID,
		Sequence:         1,
		OccurredAt:       nowStr,
		Type:             "run.created",
		Subject:          store.EventSubject{Kind: "run", ID: runID},
		Execution:        store.EventExecution{GraphID: req.GraphID, Attempt: 1},
		Data:             createdData,
		CausationEventID: nil,
		CorrelationID:    corrPtr,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}

	graphDefDig, graphCfgDig, err := e.graphDigests(req.GraphID)
	if err != nil {
		return StartRunResponse{}, err
	}

	runRec := store.RunRecord{
		WorkflowID:               workflowID,
		RunID:                    runID,
		GraphID:                  req.GraphID,
		Environment:              e.cfg.Environment,
		Durability:               e.cfg.Durability,
		ApplicationID:            e.manifest.ApplicationID,
		RuntimeSpecVersion:       wayfoundry.SpecVersion,
		CoreSourceCommit:         wayfoundry.CoreSourceCommit,
		DefinitionDigest:         e.manifest.DefinitionDigest,
		GraphDefinitionDigest:    graphDefDig,
		ConfigurationDigest:      e.cfg.ConfigurationDigest,
		GraphConfigurationDigest: graphCfgDig,
		BuildID:                  e.manifest.BuildID,
		Status:                   "queued",
		Principal:                req.Principal,
		IdempotencyKey:           req.IdempotencyKey,
		CorrelationID:            corrPtr,
		InputJSON:                canonInput,
		Limits:                   effLimits,
		AttemptNumber:            1,
		AttemptID:                attemptID,
		OwnerEpoch:               e.store.OwnerEpoch(),
		LastSequence:             1,
		LastEventID:              evID,
		CreatedAt:                nowStr,
		DeadlineAt:               deadlineStr,
	}

	resp := StartRunResponse{WorkflowID: workflowID, RunID: runID, Status: "queued"}
	respBytes, _ := json.Marshal(resp)

	if err := e.triggerFault("before_run_accept"); err != nil {
		return StartRunResponse{}, err
	}
	if err := e.store.CreateRun(runRec, "start_run", req.IdempotencyKey, reqDigest, respBytes, []store.EventEnvelope{createdEv}); err != nil {
		if errors.Is(err, store.ErrConflict) {
			return StartRunResponse{}, &PublicError{
				Failure: cap.FailureData{Kind: "conflict", Code: "RUN_CREATE_CONFLICT", Message: err.Error()},
			}
		}
		return StartRunResponse{}, err
	}
	if err := e.triggerFault("after_run_accept"); err != nil {
		return resp, err
	}

	if req.Wait {
		if err := e.executeRun(ctx, runID); err != nil {
			// Execution errors are persisted as terminal run status; still fetch latest status.
			if cur, gerr := e.store.GetRun(runID); gerr == nil {
				resp.Status = cur.Status
			}
			return resp, err
		}
		if cur, gerr := e.store.GetRun(runID); gerr == nil {
			resp.Status = cur.Status
		}
		return resp, nil
	}

	// Non-blocking execution: on L3, leave run queued for the multi-worker pool to claim.
	if e.store.Profile() == "L3" {
		return resp, nil
	}
	go func() {
		_ = e.executeRun(context.Background(), runID)
	}()
	return resp, nil
}

// GetRun returns the persisted RunRecord summary (WF-API-001).
func (e *Engine) GetRun(runID string) (store.RunRecord, error) {
	rec, err := e.store.GetRun(runID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.RunRecord{}, &PublicError{
				Failure:  cap.FailureData{Kind: "not_found", Code: "RUN_NOT_FOUND", Message: fmt.Sprintf("run %q not found", runID)},
				EntityID: runID,
			}
		}
		return store.RunRecord{}, err
	}
	return rec, nil
}

// ListRuns returns persisted RunRecords from the configured store.
func (e *Engine) ListRuns() ([]store.RunRecord, error) {
	runs, err := e.store.ListRuns()
	if err != nil {
		return nil, err
	}
	if runs == nil {
		runs = []store.RunRecord{}
	}
	return runs, nil
}

// CancelRun durably cancels a run, cancelling pending approvals and unstarted work (WF-API-001, WF-APPROVAL-013, WF-PERSIST-045).
func (e *Engine) CancelRun(runID string, principal config.Principal, idempotencyKey, reason string) (store.RunRecord, error) {
	if reason == "" {
		reason = "cancelled by operator"
	}
	run, err := e.GetRun(runID)
	if err != nil {
		return store.RunRecord{}, err
	}
	if store.IsTerminalRunStatus(run.Status) {
		return run, nil
	}

	// Signal cooperative in-process cancellation if active
	e.mu.Lock()
	if cancelFn, ok := e.activeCancel[runID]; ok {
		cancelFn()
	}
	e.mu.Unlock()

	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())

	// Cancel any pending approvals atomically (WF-APPROVAL-013)
	pendingApprovals, _ := e.store.ListApprovals(runID, true)
	for _, ap := range pendingApprovals {
		run, _ = e.store.GetRun(runID)
		seq := run.LastSequence + 1
		evID := e.uuids.NewUUIDv7()
		cause := run.LastEventID
		ev := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       evID,
			RunID:         runID,
			Sequence:      seq,
			OccurredAt:    nowStr,
			Type:          "approval.decided",
			Subject:       store.EventSubject{Kind: "approval", ID: ap.ApprovalID},
			Execution:     store.EventExecution{GraphID: ap.RequestedBy.GraphID, NodeID: ap.RequestedBy.NodeID, OperationID: ap.Proposal.OperationID, Attempt: run.AttemptNumber},
			Data: map[string]any{
				"status":                "cancelled",
				"source":                "runtime",
				"binding_digest":        ap.BindingDigest,
				"resume_id":             nil,
				"principal":             nil,
				"policy_digest":         nil,
				"authorization_rule_id": nil,
				"reason":                reason,
			},
			CausationEventID: &cause,
			CorrelationID:    run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		dec := store.ApprovalDecision{
			Status:        "cancelled",
			DecidedAt:     nowStr,
			Source:        "runtime",
			Reason:        reason,
			BindingDigest: ap.BindingDigest,
		}
		_, _ = e.store.DecideApprovalCAS(ap.ApprovalID, ap.BindingDigest, dec, "cancelled",
			principal.PrincipalID, "", "", e.store.OwnerEpoch(), []store.EventEnvelope{ev}, &run, nil)
	}

	// Check if any external effect was already started and remains uncertain (WF-EVENT-019)
	run, _ = e.store.GetRun(runID)
	if store.IsTerminalRunStatus(run.Status) {
		return run, nil
	}
	ops, _ := e.store.ListOperations(runID)
	hasStartedUncertain := false
	hasCompleted := false
	for _, op := range ops {
		if op.Status == "started" || op.Status == "unknown" || op.Status == "reconciling" {
			hasStartedUncertain = true
		}
		if op.Status == "completed" && op.OutcomeStatus == "ok" {
			hasCompleted = true
		}
	}

	targetStatus := "cancelled"
	var failData *cap.FailureData
	if hasStartedUncertain {
		if hasCompleted {
			targetStatus = "partially_completed"
		} else {
			targetStatus = "outcome_unknown"
		}
		failData = &cap.FailureData{
			Kind:      "cancelled",
			Code:      "CANCELLED_WITH_IN_DOUBT_EFFECT",
			Message:   "run cancelled while an external effect remained uncertain",
			Retryable: false,
		}
	}

	prevStatus := run.Status
	run.Status = targetStatus
	run.CompletedAt = &nowStr
	run.Failure = failData

	// Close any open node visits and graph instances so run projections never leave active/running
	// nodes or graph instances behind on a cancelled run.
	cancelEvs, seq, lastEvID := e.buildCloseOpenNodesAndGraphsEvents(run, "cancelled", failData, nowStr, run.LastSequence, run.LastEventID)

	redactedReason, _ := canon.RedactString(reason)
	seq++
	ev1ID := e.uuids.NewUUIDv7()
	cause1 := lastEvID
	scData := map[string]any{
		"from":          prevStatus,
		"to":            targetStatus,
		"attempt_id":    run.AttemptID,
		"cancel_reason": redactedReason,
	}
	if principal.PrincipalID != "" {
		scData["principal"] = principal
	}
	ev1 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev1ID,
		RunID:            runID,
		Sequence:         seq,
		OccurredAt:       nowStr,
		Type:             "run.status_changed",
		Subject:          store.EventSubject{Kind: "run", ID: runID},
		Execution:        store.EventExecution{GraphID: run.GraphID, Attempt: run.AttemptNumber},
		Data:             scData,
		CausationEventID: &cause1,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	lastEvID = ev1ID

	seq++
	ev2ID := e.uuids.NewUUIDv7()
	compData := map[string]any{
		"status":        targetStatus,
		"cancel_reason": redactedReason,
	}
	if principal.PrincipalID != "" {
		compData["principal"] = principal
	}
	if failData != nil {
		compData["failure"] = failData
	}
	ev2 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev2ID,
		RunID:            runID,
		Sequence:         seq,
		OccurredAt:       nowStr,
		Type:             "run.completed",
		Subject:          store.EventSubject{Kind: "run", ID: runID},
		Execution:        store.EventExecution{GraphID: run.GraphID, Attempt: run.AttemptNumber},
		Data:             compData,
		CausationEventID: &lastEvID,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	cancelEvs = append(cancelEvs, ev1, ev2)
	if err := e.store.UpdateRunAndAppendEvents(run, e.store.OwnerEpoch(), cancelEvs, nil); err != nil {
		return store.RunRecord{}, err
	}
	return e.store.GetRun(runID)
}

// ListReadyApprovals returns pending approval records (optionally filtered by runID) (WF-API-001).
func (e *Engine) ListReadyApprovals(runID string) ([]store.ApprovalRecord, error) {
	return e.store.ListApprovals(runID, true)
}

// DecideApprovalRequest holds caller arguments for DecideApproval (WF-APPROVAL-005..007).
type DecideApprovalRequest struct {
	ApprovalID     string
	Approve        bool
	BindingDigest  string
	Principal      config.Principal
	IdempotencyKey string
	Reason         string
	ResumeNow      bool
}

// DecideApproval executes an atomic CAS approval decision with authorization and self-approval checks (WF-APPROVAL-005..012).
func (e *Engine) DecideApproval(ctx context.Context, req DecideApprovalRequest) (store.ApprovalRecord, error) {
	if req.IdempotencyKey == "" {
		return store.ApprovalRecord{}, &PublicError{
			Failure: cap.FailureData{Kind: "validation", Code: "MISSING_IDEMPOTENCY_KEY", Message: "WF-APPROVAL-007: approve/reject requires an idempotency key"},
		}
	}
	if req.Principal.PrincipalID == "" || req.Principal.PrincipalClass == "" {
		return store.ApprovalRecord{}, &PublicError{
			Failure: cap.FailureData{Kind: "authentication", Code: "UNAUTHENTICATED_PRINCIPAL", Message: "authenticated principal is required"},
		}
	}
	ap, err := e.store.GetApproval(req.ApprovalID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.ApprovalRecord{}, &PublicError{
				Failure:  cap.FailureData{Kind: "not_found", Code: "APPROVAL_NOT_FOUND", Message: "approval record not found"},
				EntityID: req.ApprovalID,
			}
		}
		return store.ApprovalRecord{}, err
	}

	// Check expiry against persisted UTC deadline (WF-APPROVAL-010)
	now := e.clock.Now().UTC()
	expTime, err := time.Parse(time.RFC3339Nano, ap.ExpiresAt)
	if err == nil && now.After(expTime) {
		_, _ = e.expireApproval(ap, now)
		return store.ApprovalRecord{}, &PublicError{
			Failure:  cap.FailureData{Kind: "conflict", Code: "APPROVAL_EXPIRED", Message: "approval request has expired"},
			EntityID: req.ApprovalID,
		}
	}

	// Verify binding_digest fail-closed (WF-APPROVAL-001)
	if req.BindingDigest == "" {
		return store.ApprovalRecord{}, &PublicError{
			Failure:  cap.FailureData{Kind: "validation", Code: "MISSING_BINDING_DIGEST", Message: "WF-APPROVAL-001: binding_digest is required to decide an approval"},
			EntityID: req.ApprovalID,
		}
	}
	if req.BindingDigest != ap.BindingDigest {
		return store.ApprovalRecord{}, &PublicError{
			Failure:  cap.FailureData{Kind: "conflict", Code: "APPROVAL_BINDING_MISMATCH", Message: "binding_digest does not match approval request"},
			EntityID: req.ApprovalID,
		}
	}

	// Check authorization for action "approve" & self-approval policy (WF-APPROVAL-006)
	isWorkflowGate := ap.IsWorkflowGate || ap.MatchedRuleID == "workflow_approve_gate"
	authzRuleID := "workflow_gate_approve"
	policyDigest := e.cfg.PolicyDigest
	if !isWorkflowGate {
		authz := e.cfg.Authorize(req.Principal, ap.RequestedBy.GraphID, ap.Proposal.ToolID, ap.Proposal.Effects, ap.Proposal.ResourceScopes, "approve")
		if !authz.Allowed {
			return store.ApprovalRecord{}, &PublicError{
				Failure:  cap.FailureData{Kind: "authorization", Code: "APPROVAL_UNAUTHORIZED", Message: authz.Reason},
				EntityID: req.ApprovalID,
			}
		}
		authzRuleID = authz.MatchedRuleID
		policyDigest = authz.PolicyDigest
		appReq := e.cfg.EvaluateApproval(ap.RequestingPrincipal, ap.RequestedBy.GraphID, ap.Proposal.ToolID, ap.Proposal.Effects, ap.Proposal.ResourceScopes)
		if req.Principal.PrincipalID == ap.RequestingPrincipal.PrincipalID && !appReq.SelfApprovalAllowed {
			return store.ApprovalRecord{}, &PublicError{
				Failure:  cap.FailureData{Kind: "authorization", Code: "SELF_APPROVAL_DENIED", Message: "WF-APPROVAL-006: self-approval is denied by policy"},
				EntityID: req.ApprovalID,
			}
		}
		if len(appReq.DeciderPrincipalClasses) > 0 {
			allowedClass := false
			for _, c := range appReq.DeciderPrincipalClasses {
				if c == req.Principal.PrincipalClass {
					allowedClass = true
					break
				}
			}
			if !allowedClass {
				return store.ApprovalRecord{}, &PublicError{
					Failure:  cap.FailureData{Kind: "authorization", Code: "APPROVER_CLASS_DENIED", Message: "principal class not permitted to decide this approval"},
					EntityID: req.ApprovalID,
				}
			}
		}
	} else if req.Principal.PrincipalID == ap.RequestingPrincipal.PrincipalID && e.cfg.Environment == "production" {
		return store.ApprovalRecord{}, &PublicError{
			Failure:  cap.FailureData{Kind: "authorization", Code: "SELF_APPROVAL_DENIED", Message: "self-approval is denied by default"},
			EntityID: req.ApprovalID,
		}
	}

	newStatus := "rejected"
	if req.Approve {
		newStatus = "approved"
	}
	reason := req.Reason
	if reason == "" {
		reason = newStatus + " by " + req.Principal.PrincipalID
	}
	reason, _ = canon.RedactString(reason)

	reqDigest, _, _ := canon.DigestJSON(map[string]any{
		"approval_id":    req.ApprovalID,
		"status":         newStatus,
		"binding_digest": ap.BindingDigest,
	})

	run, err := e.store.GetRun(ap.RunID)
	if err != nil {
		return store.ApprovalRecord{}, err
	}

	nowStr := canon.FormatTimestamp(now)
	resumeID := e.uuids.NewUUIDv7()
	pCopy := req.Principal
	dec := store.ApprovalDecision{
		Status:              newStatus,
		DecidedAt:           nowStr,
		Source:              "authenticated_principal",
		Principal:           &pCopy,
		ResumeID:            &resumeID,
		Reason:              reason,
		BindingDigest:       ap.BindingDigest,
		PolicyDigest:        &policyDigest,
		AuthorizationRuleID: &authzRuleID,
	}

	evID := e.uuids.NewUUIDv7()
	cause := run.LastEventID
	execToolID := ap.Proposal.ToolID
	if isWorkflowGate {
		execToolID = ""
	}
	ev := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       evID,
		RunID:         ap.RunID,
		Sequence:      run.LastSequence + 1,
		OccurredAt:    nowStr,
		Type:          "approval.decided",
		Subject:       store.EventSubject{Kind: "approval", ID: ap.ApprovalID},
		Execution: store.EventExecution{
			GraphID:     ap.RequestedBy.GraphID,
			NodeID:      ap.RequestedBy.NodeID,
			ToolID:      execToolID,
			OperationID: ap.Proposal.OperationID,
			Attempt:     run.AttemptNumber,
		},
		Data: map[string]any{
			"status":                newStatus,
			"source":                "authenticated_principal",
			"binding_digest":        ap.BindingDigest,
			"resume_id":             resumeID,
			"principal":             pCopy,
			"policy_digest":         policyDigest,
			"authorization_rule_id": authzRuleID,
			"reason":                reason,
		},
		CausationEventID: &cause,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}

	if req.ResumeNow || (req.Approve && run.Status == "suspended") {
		if compatErr := e.checkRunCompatibility(run); compatErr != nil {
			return store.ApprovalRecord{}, &PublicError{
				Failure:  cap.FailureData{Kind: "incompatible_definition", Code: "INCOMPATIBLE_DEFINITION", Message: compatErr.Error()},
				EntityID: ap.RunID,
			}
		}
	}
	if err := e.triggerFault("before_approval_decide"); err != nil {
		return store.ApprovalRecord{}, err
	}
	updated, err := e.store.DecideApprovalCAS(
		ap.ApprovalID, ap.BindingDigest, dec, newStatus,
		req.Principal.PrincipalID, req.IdempotencyKey, reqDigest,
		e.store.OwnerEpoch(), []store.EventEnvelope{ev}, &run, nil,
	)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return store.ApprovalRecord{}, &PublicError{
				Failure:  cap.FailureData{Kind: "conflict", Code: "APPROVAL_CONFLICT", Message: err.Error()},
				EntityID: ap.ApprovalID,
			}
		}
		return store.ApprovalRecord{}, err
	}
	if err := e.triggerFault("after_approval_decide"); err != nil {
		return updated, err
	}

	if req.ResumeNow {
		if compatErr := e.checkRunCompatibility(run); compatErr != nil {
			return updated, &PublicError{
				Failure:  cap.FailureData{Kind: "incompatible_definition", Code: "INCOMPATIBLE_DEFINITION", Message: compatErr.Error()},
				EntityID: ap.RunID,
			}
		}
		if execErr := e.executeRun(ctx, ap.RunID); execErr != nil {
			return updated, execErr
		}
	} else if e.store.Profile() == "L3" {
		// On L3, re-queue a waiting_approval run once a decision is recorded so any worker can claim and progress it.
		if curRun, gerr := e.store.GetRun(ap.RunID); gerr == nil && curRun.Status == "waiting_approval" {
			requeueNow := canon.FormatTimestamp(e.clock.Now().UTC())
			evID := e.uuids.NewUUIDv7()
			cause := curRun.LastEventID
			curRun.Status = "queued"
			ev := store.EventEnvelope{
				SchemaVersion:    wayfoundry.SpecVersion,
				EventID:          evID,
				RunID:            curRun.RunID,
				Sequence:         curRun.LastSequence + 1,
				OccurredAt:       requeueNow,
				Type:             "run.status_changed",
				Subject:          store.EventSubject{Kind: "run", ID: curRun.RunID},
				Execution:        store.EventExecution{GraphID: curRun.GraphID, Attempt: curRun.AttemptNumber},
				Data:             map[string]any{"from": "waiting_approval", "to": "queued", "attempt_id": curRun.AttemptID},
				CausationEventID: &cause,
				CorrelationID:    curRun.CorrelationID,
				Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
			}
			_ = e.store.UpdateRunAndAppendEvents(curRun, curRun.OwnerEpoch, []store.EventEnvelope{ev}, nil)
		}
	}
	return updated, nil
}

func (e *Engine) approvalNodeAttemptID(ap store.ApprovalRecord) string {
	if ap.NodeAttemptID != "" {
		return ap.NodeAttemptID
	}
	if ap.RequestEventID == "" {
		return ""
	}
	evs, err := e.store.ListEvents(ap.RunID, 0)
	if err != nil {
		return ""
	}
	for _, ev := range evs {
		if ev.EventID == ap.RequestEventID {
			return ev.Execution.NodeAttemptID
		}
	}
	return ""
}

// ResumeRun resumes a suspended or waiting_approval run when compatible (WF-API-001, WF-RECOVERY-008..011).
func (e *Engine) ResumeRun(ctx context.Context, runID string) (store.RunRecord, error) {
	if e.store.Profile() == "L1" {
		// L1 forbids resume of suspended runs after restart (WF-PERSIST-006, WF-RECOVERY-009)
		run, err := e.GetRun(runID)
		if err != nil {
			return store.RunRecord{}, err
		}
		if run.Status == "suspended" {
			return store.RunRecord{}, &PublicError{
				Failure:  cap.FailureData{Kind: "incompatible_definition", Code: "L1_RESUME_FORBIDDEN", Message: "WF-PERSIST-006: L1 durability forbids resume of suspended runs"},
				EntityID: runID,
			}
		}
		// Still allow continuing an in-process waiting_approval run after approval decision
		if run.Status == "waiting_approval" {
			if err := e.executeRun(ctx, runID); err != nil {
				return store.RunRecord{}, err
			}
			return e.store.GetRun(runID)
		}
		if store.IsTerminalRunStatus(run.Status) {
			return store.RunRecord{}, runAlreadyTerminalError(run)
		}
		return run, nil
	}

	run, err := e.GetRun(runID)
	if err != nil {
		return store.RunRecord{}, err
	}
	if store.IsTerminalRunStatus(run.Status) {
		return store.RunRecord{}, runAlreadyTerminalError(run)
	}
	if err := e.checkRunCompatibility(run); err != nil {
		return store.RunRecord{}, &PublicError{
			Failure:  cap.FailureData{Kind: "incompatible_definition", Code: "INCOMPATIBLE_DEFINITION", Message: err.Error()},
			EntityID: runID,
		}
	}

	if run.Status == "suspended" {
		// WF-EVENT-018: suspended -> queued, then scheduler transitions queued -> running.
		nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
		evID := e.uuids.NewUUIDv7()
		cause := run.LastEventID
		run.Status = "queued"
		run.Failure = nil
		run.AttemptNumber++
		run.AttemptID = e.uuids.NewUUIDv7()
		run.OwnerEpoch = e.store.OwnerEpoch()
		ev := store.EventEnvelope{
			SchemaVersion:    wayfoundry.SpecVersion,
			EventID:          evID,
			RunID:            runID,
			Sequence:         run.LastSequence + 1,
			OccurredAt:       nowStr,
			Type:             "run.status_changed",
			Subject:          store.EventSubject{Kind: "run", ID: runID},
			Execution:        store.EventExecution{GraphID: run.GraphID, Attempt: run.AttemptNumber},
			Data:             map[string]any{"from": "suspended", "to": "queued", "attempt_id": run.AttemptID},
			CausationEventID: &cause,
			CorrelationID:    run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		if err := e.store.UpdateRunAndAppendEvents(run, e.store.OwnerEpoch(), []store.EventEnvelope{ev}, nil); err != nil {
			return store.RunRecord{}, err
		}
	}

	if err := e.executeRun(ctx, runID); err != nil {
		// Return latest persisted run even on terminal failure
		if cur, gerr := e.store.GetRun(runID); gerr == nil {
			return cur, nil
		}
		return store.RunRecord{}, err
	}
	return e.store.GetRun(runID)
}

// StreamEvents returns events strictly after afterSeq in ascending sequence order (WF-API-005, WF-INSPECT-008).
func (e *Engine) StreamEvents(runID string, afterSeq int64) ([]store.EventEnvelope, error) {
	evs, err := e.store.ListEvents(runID, afterSeq)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, &PublicError{
				Failure:  cap.FailureData{Kind: "not_found", Code: "RUN_NOT_FOUND", Message: fmt.Sprintf("run %q not found", runID)},
				EntityID: runID,
			}
		}
		return nil, err
	}
	return evs, nil
}

// InspectRun rebuilds the canonical RunProjection from the event stream (WF-INSPECT-001..007).
func (e *Engine) InspectRun(runID string) (*RunProjection, error) {
	run, err := e.GetRun(runID)
	if err != nil {
		return nil, err
	}
	events, err := e.store.ListEvents(runID, 0)
	if err != nil {
		return nil, err
	}
	approvals, _ := e.store.ListApprovals(runID, false)
	outcomes, _ := e.store.ListToolOutcomes(runID)
	artifacts, _ := e.store.ListArtifacts(runID)
	return BuildProjection(e.uuids.NewUUIDv7(), run, events, approvals, outcomes, artifacts)
}

// Shutdown stops accepting new runs, cancels active in-process runs after deadline, and closes the store (WF-PERSIST-043..044).
func (e *Engine) Shutdown(ctx context.Context) error {
	e.mu.Lock()
	e.shuttingDown = true
	for _, cancel := range e.activeCancel {
		cancel()
	}
	e.mu.Unlock()
	return e.store.Close()
}

// CapabilityStatement returns the machine-readable build & capability metadata (WF-SPEC-006, WF-CONFORMANCE-001, WF-CONFORMANCE-008).
type CapabilityStatement struct {
	ProfileIdentity     string   `json:"profile_identity"`
	RuntimeSpecVersion  string   `json:"runtime_spec_version"`
	CoreSpecVersion     string   `json:"core_spec_version"`
	CoreSourceCommit    string   `json:"core_source_commit"`
	GoVersion           string   `json:"go_version"`
	DurabilityProfile   string   `json:"durability_profile"`
	StoreSchemaVersion  int      `json:"store_schema_version"`
	DefinitionDigest    string   `json:"definition_digest"`
	ConfigurationDigest string   `json:"configuration_digest"`
	EnabledCapabilities []string `json:"enabled_capabilities"`
	Unsupported         []string `json:"unsupported_capabilities"`
}

func (e *Engine) CapabilityStatement() CapabilityStatement {
	enabled := []string{"L1_in_memory", "static_compiler", "durable_effects", "approvals", "artifacts", "structured_models", "projections", "visualization"}
	unsupported := []string{
		"cross_region_failover",
		"globally_exactly_once_external_effects",
		"dynamic_topology_mutation",
		"cross_major_automatic_migration",
	}
	switch e.cfg.Durability {
	case "L2":
		enabled = append(enabled, "L2_sqlite_wal", "L2_filesystem_artifacts", "L2_crash_recovery")
		unsupported = append([]string{"distributed_multi_active_scheduling"}, unsupported...)
	case "L3":
		enabled = append(enabled, "L3_postgres_store", "L3_multi_worker_leases", "L3_owner_epoch_fencing", "L3_crash_recovery")
	default:
		unsupported = append([]string{"distributed_multi_active_scheduling"}, unsupported...)
	}
	sort.Strings(enabled)
	return CapabilityStatement{
		ProfileIdentity:     wayfoundry.ProfileIdentity,
		RuntimeSpecVersion:  wayfoundry.SpecVersion,
		CoreSpecVersion:     wayfoundry.CoreSpecVersion,
		CoreSourceCommit:    wayfoundry.CoreSourceCommit,
		GoVersion:           runtime.Version(),
		DurabilityProfile:   e.cfg.Durability,
		StoreSchemaVersion:  store.CurrentStoreSchemaVersion,
		DefinitionDigest:    e.manifest.DefinitionDigest,
		ConfigurationDigest: e.cfg.ConfigurationDigest,
		EnabledCapabilities: enabled,
		Unsupported:         unsupported,
	}
}

func (e *Engine) Manifest() *manifest.ApplicationManifest { return e.manifest }
func (e *Engine) Config() *config.Resolved                { return e.cfg }
func (e *Engine) Store() store.Store                      { return e.store }

func (e *Engine) validateContract(contractID string, rawJSON []byte) error {
	if sch, ok := e.contractSchemas[contractID]; ok && sch != nil {
		return validateSchemaMap(sch, rawJSON)
	}
	// If no explicit schema map was registered (e.g., direct SDK unit tests without codegen),
	// still enforce strict JSON decoding (duplicate keys, I-JSON bounds, UTF-8).
	_, err := canon.DecodeStrict(rawJSON)
	return err
}

func (e *Engine) triggerFault(boundary string) error {
	if e.faultHook != nil {
		return e.faultHook(boundary)
	}
	return nil
}

func (e *Engine) sleepRetryDelay(ctx context.Context, deadline time.Time, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	if !deadline.IsZero() && e.clock.Now().UTC().Add(delay).After(deadline) {
		return context.DeadlineExceeded
	}
	if e.retrySleepFn != nil {
		return e.retrySleepFn(ctx, delay)
	}
	if _, isReal := e.clock.(realClock); !isReal {
		// Deterministic / virtual test clock: skip real wall-clock wait while honoring cancellation.
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (e *Engine) graphDigests(graphID string) (string, string, error) {
	defDig, err := e.manifest.ComputeGraphDefinitionDigest(graphID)
	if err != nil {
		return "", "", err
	}
	closure, err := e.manifest.TransitiveClosure(graphID)
	if err != nil {
		return "", "", err
	}
	cfgDig, err := e.cfg.GraphConfigurationDigest(closure.GraphIDs, closure.ToolIDs, closure.Models, closure.Effects)
	if err != nil {
		return "", "", err
	}
	return defDig, cfgDig, nil
}

func (e *Engine) graphDefDigest(graphID string) string {
	if d, err := e.manifest.ComputeGraphDefinitionDigest(graphID); err == nil && d != "" {
		return d
	}
	return e.manifest.DefinitionDigest
}

func (e *Engine) checkRunCompatibility(run store.RunRecord) error {
	if run.RuntimeSpecVersion != wayfoundry.SpecVersion {
		return fmt.Errorf("runtime_spec_version mismatch: run=%s runtime=%s", run.RuntimeSpecVersion, wayfoundry.SpecVersion)
	}
	if run.CoreSourceCommit != wayfoundry.CoreSourceCommit {
		return fmt.Errorf("core_source_commit mismatch: run=%s runtime=%s", run.CoreSourceCommit, wayfoundry.CoreSourceCommit)
	}
	if run.ApplicationID != e.manifest.ApplicationID {
		return fmt.Errorf("application_id mismatch: run=%s manifest=%s", run.ApplicationID, e.manifest.ApplicationID)
	}
	if _, ok := e.manifest.FindGraph(run.GraphID); !ok {
		return fmt.Errorf("graph %q no longer present in manifest", run.GraphID)
	}

	curGraphDef, curGraphCfg, err := e.graphDigests(run.GraphID)
	if err != nil {
		return fmt.Errorf("compute current graph digests for %s: %w", run.GraphID, err)
	}
	if run.GraphDefinitionDigest != "" {
		if run.GraphDefinitionDigest != curGraphDef {
			return fmt.Errorf("graph_definition_digest mismatch for %s: run=%s manifest=%s", run.GraphID, run.GraphDefinitionDigest, curGraphDef)
		}
	} else if run.DefinitionDigest != e.manifest.DefinitionDigest {
		return fmt.Errorf("definition_digest mismatch: run=%s manifest=%s", run.DefinitionDigest, e.manifest.DefinitionDigest)
	}

	// Verify checkpoint per-graph definition pins when present (WF-RECOVERY-008..011).
	if cp, cerr := e.store.GetLatestCheckpoint(run.RunID); cerr == nil && cp != nil {
		for _, pin := range cp.DefinitionPins {
			if curPinDef, perr := e.manifest.ComputeGraphDefinitionDigest(pin.ID); perr != nil {
				return fmt.Errorf("pinned graph %s unavailable: %w", pin.ID, perr)
			} else if pin.Digest != curPinDef && !(run.GraphDefinitionDigest == "" && pin.Digest == e.manifest.DefinitionDigest) {
				return fmt.Errorf("checkpoint definition_pin mismatch for %s: pinned=%s current=%s", pin.ID, pin.Digest, curPinDef)
			}
		}
	}

	if run.GraphConfigurationDigest != "" {
		if run.GraphConfigurationDigest != curGraphCfg {
			return fmt.Errorf("graph_configuration_digest mismatch for %s: run=%s config=%s", run.GraphID, run.GraphConfigurationDigest, curGraphCfg)
		}
	} else if run.ConfigurationDigest != e.cfg.ConfigurationDigest {
		return fmt.Errorf("configuration_digest mismatch: run=%s config=%s", run.ConfigurationDigest, e.cfg.ConfigurationDigest)
	}
	return nil
}

func runAlreadyTerminalError(run store.RunRecord) *PublicError {
	msg := fmt.Sprintf("run %q is already in terminal status %q and cannot be resumed", run.RunID, run.Status)
	var cause *cap.FailureData
	if run.Failure != nil {
		fCopy := *run.Failure
		cause = &fCopy
		if run.Failure.Code != "" && run.Failure.Message != "" {
			msg = fmt.Sprintf("%s (cause: %s: %s)", msg, run.Failure.Code, run.Failure.Message)
		} else if run.Failure.Code != "" {
			msg = fmt.Sprintf("%s (cause: %s)", msg, run.Failure.Code)
		}
	}
	return &PublicError{
		Failure: cap.FailureData{
			Kind:    "invalid_state",
			Code:    "RUN_ALREADY_TERMINAL",
			Message: msg,
			Cause:   cause,
		},
		EntityID: run.RunID,
	}
}

// buildCloseOpenNodesAndGraphsEvents emits paired node.completed and graph.completed events
// for any open node visits and graph instances prior to a terminal run transition (WF-PERSIST-018).
func (e *Engine) buildCloseOpenNodesAndGraphsEvents(
	run store.RunRecord,
	targetStatus string,
	fail *cap.FailureData,
	nowStr string,
	seq int64,
	lastEvID string,
) ([]store.EventEnvelope, int64, string) {
	type openNode struct {
		graphID         string
		graphInstanceID string
		nodeID          string
		nodeAttemptID   string
	}
	type openGraph struct {
		graphID         string
		graphInstanceID string
	}
	var openNodesOrder []openNode
	openNodeClosed := make(map[string]bool)
	var openGraphsOrder []openGraph
	openGraphClosed := make(map[string]bool)
	if existingEvs, lerr := e.store.ListEvents(run.RunID, 0); lerr == nil {
		for _, ev := range existingEvs {
			switch ev.Type {
			case "node.started":
				if ev.Execution.NodeAttemptID != "" {
					openNodesOrder = append(openNodesOrder, openNode{
						graphID:         ev.Execution.GraphID,
						graphInstanceID: ev.Execution.GraphInstanceID,
						nodeID:          ev.Execution.NodeID,
						nodeAttemptID:   ev.Execution.NodeAttemptID,
					})
				}
			case "node.completed":
				if ev.Execution.NodeAttemptID != "" {
					openNodeClosed[ev.Execution.NodeAttemptID] = true
				}
			case "graph.started":
				if ev.Execution.GraphInstanceID != "" {
					openGraphsOrder = append(openGraphsOrder, openGraph{
						graphID:         ev.Execution.GraphID,
						graphInstanceID: ev.Execution.GraphInstanceID,
					})
				}
			case "graph.completed":
				if ev.Execution.GraphInstanceID != "" {
					openGraphClosed[ev.Execution.GraphInstanceID] = true
				}
			}
		}
	}

	var evs []store.EventEnvelope
	for i := len(openNodesOrder) - 1; i >= 0; i-- {
		on := openNodesOrder[i]
		if openNodeClosed[on.nodeAttemptID] {
			continue
		}
		openNodeClosed[on.nodeAttemptID] = true
		seq++
		evID := e.uuids.NewUUIDv7()
		cause := lastEvID
		data := map[string]any{"status": targetStatus}
		if fail != nil {
			data["failure"] = fail
		}
		evs = append(evs, store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       evID,
			RunID:         run.RunID,
			Sequence:      seq,
			OccurredAt:    nowStr,
			Type:          "node.completed",
			Subject:       store.EventSubject{Kind: "node", ID: on.nodeID},
			Execution: store.EventExecution{
				GraphID:         on.graphID,
				NodeID:          on.nodeID,
				GraphInstanceID: on.graphInstanceID,
				NodeAttemptID:   on.nodeAttemptID,
				Attempt:         run.AttemptNumber,
			},
			Data:             data,
			CausationEventID: &cause,
			CorrelationID:    run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		})
		lastEvID = evID
	}
	for i := len(openGraphsOrder) - 1; i >= 0; i-- {
		og := openGraphsOrder[i]
		if openGraphClosed[og.graphInstanceID] {
			continue
		}
		openGraphClosed[og.graphInstanceID] = true
		seq++
		evID := e.uuids.NewUUIDv7()
		cause := lastEvID
		data := map[string]any{"status": targetStatus}
		if fail != nil {
			data["failure"] = fail
		}
		evs = append(evs, store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       evID,
			RunID:         run.RunID,
			Sequence:      seq,
			OccurredAt:    nowStr,
			Type:          "graph.completed",
			Subject:       store.EventSubject{Kind: "graph", ID: og.graphID},
			Execution: store.EventExecution{
				GraphID:         og.graphID,
				GraphInstanceID: og.graphInstanceID,
				Attempt:         run.AttemptNumber,
			},
			Data:             data,
			CausationEventID: &cause,
			CorrelationID:    run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		})
		lastEvID = evID
	}
	return evs, seq, lastEvID
}
