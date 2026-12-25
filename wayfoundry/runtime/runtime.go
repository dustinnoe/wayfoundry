// Package runtime exposes Wayfoundry 0.1's public execution, approval, recovery,
// inspection, and event-streaming interfaces per WF-API-001..007.
// It accepts and returns only versioned contract DTOs, stable IDs, statuses,
// failures, and credential-free artifact references.
package runtime

import (
	"bytes"
	"context"
	"encoding/base64"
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
// Request/response, options, clock, and run record types are declared directly in package runtime
// so `go doc github.com/dustinnoe/wayfoundry/wayfoundry/runtime.<Type>` renders all fields and methods.
type (
	Principal           = config.Principal
	ApprovalRecord      = store.ApprovalRecord
	EventEnvelope       = store.EventEnvelope
	RunProjection       = engine.RunProjection
	CapabilityStatement = engine.CapabilityStatement
	PublicError         = engine.PublicError
	FaultHook           = engine.FaultHook
)

// Clock provides the current UTC time for deterministic testing and runtime execution.
type Clock interface {
	Now() time.Time
}

// BudgetUsage tracks consumed finite run budgets (never reset on recovery per WF-RECOVERY-012).
type BudgetUsage struct {
	TransitionsUsed int64 `json:"transitions_used"`
	ModelCallsUsed  int64 `json:"model_calls_used"`
	ToolCallsUsed   int64 `json:"tool_calls_used"`
	RetriesUsed     int64 `json:"retries_used"`
	WallClockMSUsed int64 `json:"wall_clock_ms_used"`
}

// RunRecord is the persisted authoritative run metadata and pins (WF-GRAPH-009, WF-PERSIST-003).
type RunRecord struct {
	WorkflowID               string               `json:"workflow_id"`
	RunID                    string               `json:"run_id"`
	GraphID                  string               `json:"graph_id"`
	Environment              string               `json:"environment"`
	Durability               string               `json:"durability"`
	ApplicationID            string               `json:"application_id"`
	RuntimeSpecVersion       string               `json:"runtime_spec_version"`
	CoreSourceCommit         string               `json:"core_source_commit"`
	DefinitionDigest         string               `json:"definition_digest"`
	GraphDefinitionDigest    string               `json:"graph_definition_digest,omitempty"`
	ConfigurationDigest      string               `json:"configuration_digest"`
	GraphConfigurationDigest string               `json:"graph_configuration_digest,omitempty"`
	BuildID                  string               `json:"build_id,omitempty"`
	Status                   string               `json:"status"`
	Principal                Principal            `json:"principal"`
	IdempotencyKey           string               `json:"idempotency_key,omitempty"`
	CorrelationID            *string              `json:"correlation_id"`
	InputJSON                []byte               `json:"input_json"`
	OutputJSON               []byte               `json:"output_json,omitempty"`
	Failure                  *cap.FailureData     `json:"failure,omitempty"`
	Limits                   manifest.GraphLimits `json:"limits"`
	BudgetUsed               BudgetUsage          `json:"budget_used"`
	AttemptNumber            int64                `json:"attempt_number"`
	AttemptID                string               `json:"attempt_id"`
	OwnerEpoch               int64                `json:"owner_epoch"`
	LeaseOwner               string               `json:"lease_owner,omitempty"`
	LeaseExpiresAt           *string              `json:"lease_expires_at,omitempty"`
	LastSequence             int64                `json:"last_sequence"`
	LastEventID              string               `json:"last_event_id"`
	CreatedAt                string               `json:"created_at"`
	StartedAt                *string              `json:"started_at"`
	CompletedAt              *string              `json:"completed_at"`
	DeadlineAt               string               `json:"deadline_at"`
}

func encodeRunJSONBytes(b []byte) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if json.Valid(trimmed) {
		return json.RawMessage(trimmed), nil
	}
	enc, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(enc), nil
}

func decodeRunJSONBytes(raw json.RawMessage) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			if decoded, berr := base64.StdEncoding.DecodeString(s); berr == nil && len(decoded) > 0 && json.Valid(decoded) {
				return decoded, nil
			}
		}
	}
	return append([]byte(nil), trimmed...), nil
}

// MarshalJSON serializes InputJSON and OutputJSON as raw JSON values when valid JSON
// instead of base64-encoded byte slices.
func (r RunRecord) MarshalJSON() ([]byte, error) {
	type alias RunRecord
	inRaw, err := encodeRunJSONBytes(r.InputJSON)
	if err != nil {
		return nil, err
	}
	outRaw, err := encodeRunJSONBytes(r.OutputJSON)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		alias
		InputJSON  json.RawMessage `json:"input_json"`
		OutputJSON json.RawMessage `json:"output_json,omitempty"`
	}{
		alias:      alias(r),
		InputJSON:  inRaw,
		OutputJSON: outRaw,
	})
}

// UnmarshalJSON decodes both raw JSON values and legacy base64-encoded strings for InputJSON/OutputJSON.
func (r *RunRecord) UnmarshalJSON(data []byte) error {
	type alias RunRecord
	var aux struct {
		alias
		InputJSON  json.RawMessage `json:"input_json"`
		OutputJSON json.RawMessage `json:"output_json,omitempty"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*r = RunRecord(aux.alias)
	inBytes, err := decodeRunJSONBytes(aux.InputJSON)
	if err != nil {
		return err
	}
	outBytes, err := decodeRunJSONBytes(aux.OutputJSON)
	if err != nil {
		return err
	}
	r.InputJSON = inBytes
	r.OutputJSON = outBytes
	return nil
}

func toPublicRunRecord(s store.RunRecord) RunRecord {
	return RunRecord{
		WorkflowID:               s.WorkflowID,
		RunID:                    s.RunID,
		GraphID:                  s.GraphID,
		Environment:              s.Environment,
		Durability:               s.Durability,
		ApplicationID:            s.ApplicationID,
		RuntimeSpecVersion:       s.RuntimeSpecVersion,
		CoreSourceCommit:         s.CoreSourceCommit,
		DefinitionDigest:         s.DefinitionDigest,
		GraphDefinitionDigest:    s.GraphDefinitionDigest,
		ConfigurationDigest:      s.ConfigurationDigest,
		GraphConfigurationDigest: s.GraphConfigurationDigest,
		BuildID:                  s.BuildID,
		Status:                   s.Status,
		Principal:                s.Principal,
		IdempotencyKey:           s.IdempotencyKey,
		CorrelationID:            s.CorrelationID,
		InputJSON:                s.InputJSON,
		OutputJSON:               s.OutputJSON,
		Failure:                  s.Failure,
		Limits:                   s.Limits,
		BudgetUsed: BudgetUsage{
			TransitionsUsed: s.BudgetUsed.TransitionsUsed,
			ModelCallsUsed:  s.BudgetUsed.ModelCallsUsed,
			ToolCallsUsed:   s.BudgetUsed.ToolCallsUsed,
			RetriesUsed:     s.BudgetUsed.RetriesUsed,
			WallClockMSUsed: s.BudgetUsed.WallClockMSUsed,
		},
		AttemptNumber:  s.AttemptNumber,
		AttemptID:      s.AttemptID,
		OwnerEpoch:     s.OwnerEpoch,
		LeaseOwner:     s.LeaseOwner,
		LeaseExpiresAt: s.LeaseExpiresAt,
		LastSequence:   s.LastSequence,
		LastEventID:    s.LastEventID,
		CreatedAt:      s.CreatedAt,
		StartedAt:      s.StartedAt,
		CompletedAt:    s.CompletedAt,
		DeadlineAt:     s.DeadlineAt,
	}
}

// AdapterConfig holds resolved non-secret settings and credential reference for a
// configured adapter or model provider from config/application.yaml.
type AdapterConfig struct {
	Endpoint                string        `json:"endpoint,omitempty"`
	Driver                  string        `json:"driver,omitempty"`
	AllowInsecureConnection bool          `json:"allow_insecure_connection,omitempty"`
	CredentialRef           string        `json:"credential_ref,omitempty"`
	Timeout                 time.Duration `json:"timeout,omitempty"`
}

// ResolveCredential resolves CredentialRef (e.g. secret://env/MY_API_TOKEN) from the
// configured secret provider. Returns an empty string with nil error if no credential is configured.
func (a AdapterConfig) ResolveCredential() (string, error) {
	if a.CredentialRef == "" {
		return "", nil
	}
	return providers.ResolveSecret(a.CredentialRef)
}

// AppConfig exposes resolved non-secret application configuration for cmd/<app>/main.go
// adapter and model-provider wiring (WF-CONFIG-001..008).
type AppConfig struct {
	ApplicationID       string
	Environment         string
	Durability          string
	OutagePolicy        string
	ConfigurationDigest string
	adapters            map[string]AdapterConfig
	modelProviders      map[string]AdapterConfig
}

// Adapter returns the resolved configuration for an adapter key declared under
// config/application.yaml `adapters:` (and merged with any environment overlay).
func (c *AppConfig) Adapter(key string) (AdapterConfig, bool) {
	if c == nil {
		return AdapterConfig{}, false
	}
	v, ok := c.adapters[key]
	return v, ok
}

// ModelProvider returns the resolved configuration for a provider key declared under
// config/application.yaml `model_providers:` (and merged with any environment overlay).
func (c *AppConfig) ModelProvider(key string) (AdapterConfig, bool) {
	if c == nil {
		return AdapterConfig{}, false
	}
	v, ok := c.modelProviders[key]
	return v, ok
}

// LoadConfig loads, validates, and merges config/application.yaml with the target environment
// overlay so application entrypoints can wire external tool adapters without duplicating YAML parsing.
func LoadConfig(repoRoot, environment string) (*AppConfig, error) {
	cfg, err := config.Load(config.LoadOptions{
		RepoRoot:     repoRoot,
		Environment:  environment,
		IsProduction: environment == "production",
	})
	if err != nil {
		return nil, err
	}
	convertAdapter := func(in config.AdapterConfig) AdapterConfig {
		var dur time.Duration
		if in.Timeout != "" {
			if ms, perr := config.ParseDuration(in.Timeout); perr == nil {
				dur = time.Duration(ms) * time.Millisecond
			}
		}
		return AdapterConfig{
			Endpoint:                in.Endpoint,
			Driver:                  in.Driver,
			AllowInsecureConnection: in.AllowInsecureConnection,
			CredentialRef:           in.Credential,
			Timeout:                 dur,
		}
	}
	adapters := make(map[string]AdapterConfig, len(cfg.Application.Adapters))
	for k, v := range cfg.Application.Adapters {
		adapters[k] = convertAdapter(v)
	}
	modelProvs := make(map[string]AdapterConfig, len(cfg.Application.ModelProviders))
	for k, v := range cfg.Application.ModelProviders {
		modelProvs[k] = convertAdapter(v)
	}
	return &AppConfig{
		ApplicationID:       cfg.Application.ApplicationID,
		Environment:         cfg.Environment,
		Durability:          cfg.Durability,
		OutagePolicy:        cfg.OutagePolicy,
		ConfigurationDigest: cfg.ConfigurationDigest,
		adapters:            adapters,
		modelProviders:      modelProvs,
	}, nil
}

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
	HasRandomSeed         bool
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
		HasRandomSeed:         opts.HasRandomSeed || opts.RandomSeed != 0,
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
	rec, err := r.eng.GetRun(runID)
	if err != nil {
		return RunRecord{}, err
	}
	return toPublicRunRecord(rec), nil
}

// ListRuns returns all persisted RunRecords in the configured store.
func (r *Runtime) ListRuns() ([]RunRecord, error) {
	recs, err := r.eng.ListRuns()
	if err != nil {
		return nil, err
	}
	out := make([]RunRecord, len(recs))
	for i, rec := range recs {
		out[i] = toPublicRunRecord(rec)
	}
	return out, nil
}

// CancelRun durably cancels a run and any pending approvals (WF-API-001).
func (r *Runtime) CancelRun(runID string, principal Principal, idempotencyKey, reason string) (RunRecord, error) {
	rec, err := r.eng.CancelRun(runID, principal, idempotencyKey, reason)
	if err != nil {
		return RunRecord{}, err
	}
	return toPublicRunRecord(rec), nil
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
	rec, err := r.eng.ResumeRun(ctx, runID)
	if err != nil {
		return RunRecord{}, err
	}
	return toPublicRunRecord(rec), nil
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
