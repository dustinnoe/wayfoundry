// Package runtime exposes Wayfoundry 0.1's public execution, approval, recovery,
// inspection, and event-streaming interfaces per WF-API-001..007.
// It accepts and returns only versioned contract DTOs, stable IDs, statuses,
// failures, and credential-free artifact references.
package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/engine"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/prompt"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/schema"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/providers"
)

// Public DTO types (WF-API-007).
// Request/response and options structs are declared directly in package runtime
// so `go doc github.com/dustinnoe/wayfoundry/wayfoundry/runtime.<Type>` renders all fields.
type (
	Principal           = config.Principal
	RunRecord           = store.RunRecord
	ApprovalRecord      = store.ApprovalRecord
	EventEnvelope       = store.EventEnvelope
	RunProjection       = engine.RunProjection
	CapabilityStatement = engine.CapabilityStatement
	PublicError         = engine.PublicError
	Clock               = engine.Clock
	FaultHook           = engine.FaultHook
)

// StartRunRequest carries validated inputs for StartRun (WF-API-002..003).
type StartRunRequest struct {
	GraphID        string
	InputJSON      []byte
	Principal      Principal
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

// DecideApprovalRequest holds caller arguments for DecideApproval (WF-APPROVAL-005..007).
type DecideApprovalRequest struct {
	ApprovalID     string
	Approve        bool
	BindingDigest  string
	Principal      Principal
	IdempotencyKey string
	Reason         string
	ResumeNow      bool
}

// WorkerOptions configures an L3 multi-worker polling and execution loop.
type WorkerOptions struct {
	WorkerID          string
	MaxConcurrentRuns int
	LeaseTTL          time.Duration
	HeartbeatInterval time.Duration
	PollInterval      time.Duration
}

// OpenOptions configures a Runtime instance.
type OpenOptions struct {
	RepoRoot              string
	Environment           string
	Durability            string      // optional override: "L1", "L2", or "L3"
	WorkerID              string      // optional L3 worker identity
	Store                 store.Store // optional pre-opened Store (primarily for testing or custom pools)
	Registry              generated.Registry
	ContractSchemas       map[string][]byte // from wayfoundrygen.ContractSchemas
	PromptTemplates       map[string]string // from wayfoundrygen.PromptTemplates
	Manifest              *manifest.ApplicationManifest
	Config                *config.Resolved
	Clock                 Clock
	UUIDs                 canon.UUIDSource
	RandomSeed            uint64
	AcknowledgeL1DataLoss bool
	ReadOnly              bool
	FaultHook             FaultHook
	RetrySleepFn          func(context.Context, time.Duration) error
	MaxToolRetries        *int
}

// Runtime is the public Wayfoundry 0.1 execution handle.
type Runtime struct {
	eng   *engine.Engine
	store store.Store
}

// Open resolves configuration, opens L1 or L2 storage, verifies digests and bindings,
// and completes startup recovery before accepting work (WF-CONFIG-010, WF-RECOVERY-001).
func Open(opts OpenOptions) (*Runtime, error) {
	cfg := opts.Config
	if cfg == nil {
		var err error
		cfg, err = config.Load(config.LoadOptions{
			RepoRoot:     opts.RepoRoot,
			Environment:  opts.Environment,
			Durability:   opts.Durability,
			IsProduction: opts.Environment == "production",
		})
		if err != nil {
			return nil, err
		}
	}

	var st store.Store
	if opts.Store != nil {
		st = opts.Store
	} else {
		switch cfg.Durability {
		case "L1":
			st = store.NewMemoryStore()
		case "L3":
			if cfg.Storage == nil || cfg.Storage.Metadata.Kind != "postgres" {
				return nil, fmt.Errorf("WF-CONFIG-008: durability L3 requires storage.metadata.kind=postgres")
			}
			dsn, serr := providers.ResolveSecret(cfg.Storage.Metadata.DSNSecret)
			if serr != nil {
				return nil, fmt.Errorf("resolve postgres dsn_secret: %w", serr)
			}
			artRoot := ""
			if cfg.Storage.Artifacts.Kind == "filesystem" && cfg.Storage.Artifacts.Root != "" {
				artRoot = filepath.Join(opts.RepoRoot, filepath.FromSlash(cfg.Storage.Artifacts.Root))
			}
			var err error
			st, err = store.OpenPostgres(context.Background(), store.PostgresOptions{
				DSN:          dsn,
				Schema:       cfg.Storage.Metadata.Schema,
				ArtifactKind: cfg.Storage.Artifacts.Kind,
				ArtifactRoot: artRoot,
				WorkerID:     opts.WorkerID,
				MaxOpenConns: int32(cfg.Storage.Metadata.MaxOpenConns),
				ReadOnly:     opts.ReadOnly,
			})
			if err != nil {
				return nil, err
			}
		default:
			dbPath := filepath.Join(opts.RepoRoot, filepath.FromSlash(cfg.Storage.Metadata.Path))
			artRoot := filepath.Join(opts.RepoRoot, filepath.FromSlash(cfg.Storage.Artifacts.Root))
			var err error
			st, err = store.OpenSQLite(dbPath, artRoot, opts.ReadOnly)
			if err != nil {
				return nil, err
			}
		}
	}

	// Decode contract schemas if supplied
	schemaMaps := make(map[string]map[string]any, len(opts.ContractSchemas))
	for id, raw := range opts.ContractSchemas {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			_ = st.Close()
			return nil, fmt.Errorf("decode contract schema %s: %w", id, err)
		}
		schemaMaps[id] = m
	}

	// Parse prompt templates if supplied
	promptMap := make(map[string]*prompt.Template, len(opts.PromptTemplates))
	for nodeID, src := range opts.PromptTemplates {
		tmpl, err := prompt.Parse([]byte(src))
		if err != nil {
			_ = st.Close()
			return nil, fmt.Errorf("parse prompt template for %s: %w", nodeID, err)
		}
		promptMap[nodeID] = tmpl
	}

	eng, err := engine.New(engine.Options{
		Config:                cfg,
		Manifest:              opts.Manifest,
		Registry:              opts.Registry,
		Store:                 st,
		ContractSchemas:       schemaMaps,
		PromptTemplates:       promptMap,
		Clock:                 opts.Clock,
		UUIDs:                 opts.UUIDs,
		RandomSeed:            opts.RandomSeed,
		AcknowledgeL1DataLoss: opts.AcknowledgeL1DataLoss,
		SkipStartupRecovery:   opts.ReadOnly,
		FaultHook:             opts.FaultHook,
		RetrySleepFn:          opts.RetrySleepFn,
		MaxToolRetries:        opts.MaxToolRetries,
	})
	if err != nil {
		_ = st.Close()
		return nil, err
	}
	return &Runtime{eng: eng, store: st}, nil
}

// ValidateRunInput validates graph existence, strict JSON encoding, size ceiling, and input
// contract schema before opening any L2/L3 durable store so rejected inputs leave zero disk side effects.
func ValidateRunInput(reg generated.Registry, contractSchemas map[string][]byte, graphID string, inputJSON []byte) error {
	if len(reg.ManifestJSON) == 0 {
		return nil
	}
	m, err := manifest.ParseAndValidate(reg.ManifestJSON)
	if err != nil {
		return err
	}
	graphRec, ok := m.FindGraph(graphID)
	if !ok {
		return &PublicError{
			Failure:  cap.FailureData{Kind: "not_found", Code: "GRAPH_NOT_FOUND", Message: fmt.Sprintf("graph %q not found in manifest", graphID)},
			EntityID: graphID,
		}
	}
	_, canonInput, err := canon.DigestRawJSON(inputJSON)
	if err != nil {
		return &PublicError{
			Failure:  cap.FailureData{Kind: "validation", Code: "INVALID_INPUT_JSON", Message: err.Error()},
			EntityID: graphID,
		}
	}
	if int64(len(canonInput)) > config.MaxStateBytes {
		return &PublicError{
			Failure:  cap.FailureData{Kind: "validation", Code: "INPUT_TOO_LARGE", Message: "input exceeds size ceiling"},
			EntityID: graphID,
		}
	}
	if rawSch, ok := contractSchemas[graphRec.InputSchema]; ok && len(rawSch) > 0 {
		var schMap map[string]any
		if err := json.Unmarshal(rawSch, &schMap); err != nil {
			return fmt.Errorf("decode contract schema %s: %w", graphRec.InputSchema, err)
		}
		if err := schema.ValidateJSON(schMap, canonInput); err != nil {
			return &PublicError{
				Failure:  cap.FailureData{Kind: "validation", Code: "INPUT_CONTRACT_VIOLATION", Message: err.Error()},
				EntityID: graphID,
			}
		}
	}
	return nil
}

// StartRun validates and accepts a new workflow run (WF-API-001..003).
func (r *Runtime) StartRun(ctx context.Context, req StartRunRequest) (StartRunResponse, error) {
	resp, err := r.eng.StartRun(ctx, engine.StartRunRequest{
		GraphID:        req.GraphID,
		InputJSON:      req.InputJSON,
		Principal:      req.Principal,
		IdempotencyKey: req.IdempotencyKey,
		CorrelationID:  req.CorrelationID,
		Wait:           req.Wait,
	})
	return StartRunResponse{
		WorkflowID: resp.WorkflowID,
		RunID:      resp.RunID,
		Status:     resp.Status,
	}, err
}

// GetRun fetches the current persisted RunRecord (WF-API-001).
func (r *Runtime) GetRun(runID string) (RunRecord, error) {
	return r.eng.GetRun(runID)
}

// ListRuns returns all persisted RunRecords in the configured store.
func (r *Runtime) ListRuns() ([]RunRecord, error) {
	return r.eng.ListRuns()
}

// CancelRun durably cancels a run and any pending approvals (WF-API-001).
func (r *Runtime) CancelRun(runID string, principal Principal, idempotencyKey, reason string) (RunRecord, error) {
	return r.eng.CancelRun(runID, principal, idempotencyKey, reason)
}

// ListReadyApprovals returns pending approval records (WF-API-001).
func (r *Runtime) ListReadyApprovals(runID string) ([]ApprovalRecord, error) {
	return r.eng.ListReadyApprovals(runID)
}

// DecideApproval approves or rejects a pending approval with CAS and authorization checks (WF-API-001).
func (r *Runtime) DecideApproval(ctx context.Context, req DecideApprovalRequest) (ApprovalRecord, error) {
	return r.eng.DecideApproval(ctx, engine.DecideApprovalRequest{
		ApprovalID:     req.ApprovalID,
		Approve:        req.Approve,
		BindingDigest:  req.BindingDigest,
		Principal:      req.Principal,
		IdempotencyKey: req.IdempotencyKey,
		Reason:         req.Reason,
		ResumeNow:      req.ResumeNow,
	})
}

// ResumeRun resumes a suspended or approved run (WF-API-001).
func (r *Runtime) ResumeRun(ctx context.Context, runID string) (RunRecord, error) {
	return r.eng.ResumeRun(ctx, runID)
}

// InspectRun rebuilds a RunProjection from the canonical event stream (WF-API-001, WF-INSPECT-004).
func (r *Runtime) InspectRun(runID string) (*RunProjection, error) {
	return r.eng.InspectRun(runID)
}

// StreamEvents streams canonical events strictly after afterSeq (WF-API-001, WF-API-005).
func (r *Runtime) StreamEvents(runID string, afterSeq int64) ([]EventEnvelope, error) {
	return r.eng.StreamEvents(runID, afterSeq)
}

// RecoverAll manually triggers idempotent L2 recovery (useful for testing WF-FAULT-002).
func (r *Runtime) RecoverAll(ctx context.Context) error {
	return r.eng.RecoverAll(ctx)
}

// RunWorker runs an L3 distributed multi-worker polling and execution loop until ctx is cancelled.
func (r *Runtime) RunWorker(ctx context.Context, opts WorkerOptions) error {
	return r.eng.RunWorker(ctx, engine.WorkerOptions{
		WorkerID:          opts.WorkerID,
		MaxConcurrentRuns: opts.MaxConcurrentRuns,
		LeaseTTL:          opts.LeaseTTL,
		HeartbeatInterval: opts.HeartbeatInterval,
		PollInterval:      opts.PollInterval,
	})
}

// CapabilityStatement returns the build and durability capability statement (WF-CONFORMANCE-008).
func (r *Runtime) CapabilityStatement() CapabilityStatement {
	return r.eng.CapabilityStatement()
}

// Shutdown gracefully stops accepting work and closes storage (WF-PERSIST-043..044).
func (r *Runtime) Shutdown(ctx context.Context) error {
	return r.eng.Shutdown(ctx)
}

// FixedClock is an injectable test clock for deterministic L1/L2 testing (WF-PERSIST-007).
type FixedClock struct {
	Current time.Time
}

func (c *FixedClock) Now() time.Time { return c.Current }
func (c *FixedClock) Advance(d time.Duration) {
	c.Current = c.Current.Add(d)
}

// NewDeterministicUUIDs creates a reproducible UUIDv7 source for tests (WF-PERSIST-007).
func NewDeterministicUUIDs(base time.Time) canon.UUIDSource {
	return canon.NewDeterministicUUIDv7Source(base)
}
