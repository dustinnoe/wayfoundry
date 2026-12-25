// Package store defines Wayfoundry 0.1 persistence records, event envelopes,
// checkpoints, approval records, and the unified L1/L2 Store interface
// per WF-PERSIST-001..051, WF-EVENT-001..023, and WF-MIGRATION-001..008.
package store

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
)

const CurrentStoreSchemaVersion = 1

var (
	ErrNotFound            = errors.New("store: record not found")
	ErrConflict            = errors.New("store: conflict")
	ErrStaleOwnerEpoch     = errors.New("store: stale owner epoch")
	ErrArtifactCorrupt     = errors.New("store: artifact digest or size mismatch")
	ErrStoreLocked         = errors.New("store: exclusive owner lock already held")
	ErrLeaseHeld           = errors.New("store: run lease is currently held by another active worker")
	ErrUnsupportedSchema   = errors.New("store: unsupported newer store schema version")
	ErrStoreNotInitialized = errors.New("store: L2 database not yet initialized (no runs recorded)")
)

// EventEnvelope matches docs/reference/schemas/event-envelope.schema.json (WF-EVENT-002..010).
type EventEnvelope struct {
	SchemaVersion    string         `json:"schema_version"`
	EventID          string         `json:"event_id"`
	RunID            string         `json:"run_id"`
	Sequence         int64          `json:"sequence"`
	OccurredAt       string         `json:"occurred_at"`
	Type             string         `json:"type"`
	Subject          EventSubject   `json:"subject"`
	Execution        EventExecution `json:"execution"`
	Data             map[string]any `json:"data"`
	CausationEventID *string        `json:"causation_event_id"`
	CorrelationID    *string        `json:"correlation_id"`
	Redaction        EventRedaction `json:"redaction"`
}

type EventSubject struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type EventExecution struct {
	GraphID         string `json:"graph_id,omitempty"`
	NodeID          string `json:"node_id,omitempty"`
	ToolID          string `json:"tool_id,omitempty"`
	GraphInstanceID string `json:"graph_instance_id,omitempty"`
	NodeAttemptID   string `json:"node_attempt_id,omitempty"`
	ModelCallID     string `json:"model_call_id,omitempty"`
	OperationID     string `json:"operation_id,omitempty"`
	Attempt         int64  `json:"attempt,omitempty"`
}

type EventRedaction struct {
	Classification string   `json:"classification"`
	RedactedFields []string `json:"redacted_fields"`
}

// BudgetUsage tracks consumed finite run budgets (never reset on recovery per WF-RECOVERY-012).
type BudgetUsage struct {
	TransitionsUsed int64 `json:"transitions_used"`
	ModelCallsUsed  int64 `json:"model_calls_used"`
	ToolCallsUsed   int64 `json:"tool_calls_used"`
	RetriesUsed     int64 `json:"retries_used"`
	WallClockMSUsed int64 `json:"wall_clock_ms_used"`
}

// RunRecord persists the authoritative run metadata and pins (WF-GRAPH-009, WF-PERSIST-003).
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
	Principal                config.Principal     `json:"principal"`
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

func encodeJSONBytesField(b []byte) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if json.Valid(trimmed) {
		return json.RawMessage(trimmed), nil
	}
	// Fallback to base64 JSON string for non-JSON byte payloads.
	enc, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(enc), nil
}

func decodeJSONBytesField(raw json.RawMessage) ([]byte, error) {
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
// instead of base64-encoded strings.
func (r RunRecord) MarshalJSON() ([]byte, error) {
	type alias RunRecord
	inRaw, err := encodeJSONBytesField(r.InputJSON)
	if err != nil {
		return nil, err
	}
	outRaw, err := encodeJSONBytesField(r.OutputJSON)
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

// UnmarshalJSON accepts both raw JSON values and legacy base64-encoded strings for InputJSON/OutputJSON.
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
	inBytes, err := decodeJSONBytesField(aux.InputJSON)
	if err != nil {
		return err
	}
	outBytes, err := decodeJSONBytesField(aux.OutputJSON)
	if err != nil {
		return err
	}
	r.InputJSON = inBytes
	r.OutputJSON = outBytes
	return nil
}

// Checkpoint matches docs/reference/schemas/checkpoint.schema.json (WF-PERSIST-031..036).
type Checkpoint struct {
	SchemaVersion            string               `json:"schema_version"`
	CheckpointID             string               `json:"checkpoint_id"`
	RunID                    string               `json:"run_id"`
	AttemptID                string               `json:"attempt_id"`
	AfterSequence            int64                `json:"after_sequence"`
	LastEventID              string               `json:"last_event_id"`
	CommittedAt              string               `json:"committed_at"`
	RunStatus                string               `json:"run_status"`
	DefinitionDigest         string               `json:"definition_digest"`
	GraphDefinitionDigest    string               `json:"graph_definition_digest,omitempty"`
	ConfigurationDigest      string               `json:"configuration_digest"`
	GraphConfigurationDigest string               `json:"graph_configuration_digest,omitempty"`
	BuildID                  string               `json:"build_id,omitempty"`
	DefinitionPins           []DefinitionPin      `json:"definition_pins"`
	Positions                []GraphPosition      `json:"positions"`
	GraphStates              []GraphStateEntry    `json:"graph_states"`
	Scheduler                SchedulerSnapshot    `json:"scheduler"`
	SnapshotDigest           string               `json:"snapshot_digest"`
	PendingApprovalIDs       []string             `json:"pending_approval_ids"`
	EffectJournal            []EffectJournalEntry `json:"effect_journal"`
	Budget                   BudgetUsage          `json:"budget"`
}

type DefinitionPin struct {
	ID     string `json:"id"`
	Digest string `json:"digest"`
}

type GraphPosition struct {
	GraphInstanceID       string   `json:"graph_instance_id"`
	GraphID               string   `json:"graph_id"`
	ParentGraphInstanceID *string  `json:"parent_graph_instance_id"`
	Status                string   `json:"status"`
	ActiveNodeIDs         []string `json:"active_node_ids"`
	CompletedNodeIDs      []string `json:"completed_node_ids"`
}

type GraphStateEntry struct {
	GraphInstanceID     string               `json:"graph_instance_id"`
	GraphID             string               `json:"graph_id"`
	StateContractID     string               `json:"state_contract_id"`
	StateContractDigest string               `json:"state_contract_digest"`
	Encoding            string               `json:"encoding"`
	Value               any                  `json:"value,omitempty"`
	ArtifactRef         *cap.ArtifactRefData `json:"artifact_ref,omitempty"`
	StateDigest         string               `json:"state_digest"`
	Revision            int64                `json:"revision,omitempty"`
}

type SchedulerSnapshot struct {
	RunDeadlineAt *string            `json:"run_deadline_at"`
	NodeAttempts  []NodeAttemptSnap  `json:"node_attempts"`
	ReadyWork     []ReadyWorkItem    `json:"ready_work"`
	LoopVisits    []LoopVisitCounter `json:"loop_visits"`
}

type ScheduleKey struct {
	GraphCallPath      []CallPathFrame  `json:"graph_call_path"`
	DeclarationOrdinal int64            `json:"declaration_ordinal"`
	IterationPath      []IterationFrame `json:"iteration_path"`
	NodeAttemptNumber  int64            `json:"node_attempt_number"`
}

type CallPathFrame struct {
	GraphID        string           `json:"graph_id"`
	CallNodeID     *string          `json:"call_node_id"`
	InvocationPath []IterationFrame `json:"invocation_path"`
}

type IterationFrame struct {
	Kind      string `json:"kind"` // "parallel" | "foreach" | "repeat"
	Ordinal   *int64 `json:"ordinal,omitempty"`
	Key       any    `json:"key,omitempty"`
	Index     *int64 `json:"index,omitempty"`
	Iteration *int64 `json:"iteration,omitempty"`
}

type StateSnapshot struct {
	StateContractID     string               `json:"state_contract_id"`
	StateContractDigest string               `json:"state_contract_digest"`
	Encoding            string               `json:"encoding"`
	Value               any                  `json:"value,omitempty"`
	ArtifactRef         *cap.ArtifactRefData `json:"artifact_ref,omitempty"`
	StateDigest         string               `json:"state_digest"`
	Revision            int64                `json:"revision,omitempty"`
}

type NodeAttemptSnap struct {
	NodeAttemptID    string           `json:"node_attempt_id"`
	GraphInstanceID  string           `json:"graph_instance_id"`
	GraphID          string           `json:"graph_id"`
	NodeID           string           `json:"node_id"`
	AttemptNumber    int64            `json:"attempt_number"`
	Status           string           `json:"status"`
	ScheduleKey      ScheduleKey      `json:"schedule_key"`
	AcceptedAt       string           `json:"accepted_at"`
	StartedAt        string           `json:"started_at,omitempty"`
	CompletedAt      string           `json:"completed_at,omitempty"`
	DeadlineAt       *string          `json:"deadline_at"`
	InputStateDigest string           `json:"input_state_digest"`
	ResultState      *StateSnapshot   `json:"result_state,omitempty"`
	Failure          *cap.FailureData `json:"failure,omitempty"`
	ChildResultID    string           `json:"child_result_id,omitempty"`
}

type ReadyWorkItem struct {
	NodeAttemptID   string      `json:"node_attempt_id"`
	GraphInstanceID string      `json:"graph_instance_id"`
	NodeID          string      `json:"node_id"`
	ScheduleKey     ScheduleKey `json:"schedule_key"`
	EligibleAt      string      `json:"eligible_at"`
}

type LoopVisitCounter struct {
	GraphInstanceID string `json:"graph_instance_id"`
	LoopID          string `json:"loop_id"`
	Visits          int64  `json:"visits"`
}

type EffectJournalEntry struct {
	OperationID string `json:"operation_id"`
	ToolID      string `json:"tool_id"`
	Status      string `json:"status"`
	Attempt     int64  `json:"attempt"`
}

// OperationRecord tracks one durable external tool operation (WF-EFFECT-001..018).
type OperationRecord struct {
	OperationID       string           `json:"operation_id"`
	RunID             string           `json:"run_id"`
	GraphInstanceID   string           `json:"graph_instance_id"`
	NodeAttemptID     string           `json:"node_attempt_id"`
	GraphID           string           `json:"graph_id"`
	NodeID            string           `json:"node_id"`
	ToolID            string           `json:"tool_id"`
	ArgumentsJSON     []byte           `json:"arguments_json"`
	ArgumentsDigest   string           `json:"arguments_digest"`
	Effects           []string         `json:"effects"`
	Scopes            []string         `json:"scopes"`
	RetryPolicy       string           `json:"retry_policy"`
	IdempotencyKey    string           `json:"idempotency_key,omitempty"`
	IdempotencyDigest string           `json:"idempotency_digest,omitempty"`
	Status            string           `json:"status"`
	Attempt           uint32           `json:"attempt"`
	FirstStartedAt    string           `json:"first_started_at,omitempty"`
	ReconcileAttempts uint32           `json:"reconcile_attempts,omitempty"`
	ApprovalID        *string          `json:"approval_id"`
	WaiverRuleID      string           `json:"waiver_rule_id,omitempty"`
	OutcomeID         string           `json:"outcome_id,omitempty"`
	OutcomeStatus     string           `json:"outcome_status,omitempty"`
	OutcomeOutputJSON []byte           `json:"outcome_output_json,omitempty"`
	Failure           *cap.FailureData `json:"failure,omitempty"`
}

// ApprovalRecord matches docs/reference/schemas/approval-record.schema.json (WF-APPROVAL-001..013).
type ApprovalRecord struct {
	SchemaVersion       string            `json:"schema_version"`
	ApprovalID          string            `json:"approval_id"`
	RunID               string            `json:"run_id"`
	RequestEventID      string            `json:"request_event_id"`
	RequestedAt         string            `json:"requested_at"`
	ExpiresAt           string            `json:"expires_at"`
	Environment         string            `json:"environment"`
	RequestingPrincipal config.Principal  `json:"requesting_principal"`
	RequestedBy         ApprovalRequester `json:"requested_by"`
	DefinitionDigest    string            `json:"definition_digest"`
	BuildID             string            `json:"build_id,omitempty"`
	ConfigurationDigest string            `json:"configuration_digest"`
	PolicyDigest        string            `json:"policy_digest"`
	MatchedRuleID       string            `json:"matched_rule_id"`
	Proposal            ApprovalProposal  `json:"proposal"`
	BindingDigest       string            `json:"binding_digest"`
	Status              string            `json:"status"`
	Decision            *ApprovalDecision `json:"decision,omitempty"`
	// Internal metadata for workflow approval vs tool approval resume
	NodeAttemptID  string `json:"-"`
	IsWorkflowGate bool   `json:"-"`
}

type ApprovalRequester struct {
	GraphID string `json:"graph_id"`
	NodeID  string `json:"node_id"`
}

type ApprovalProposal struct {
	OperationID          string   `json:"operation_id"`
	ToolID               string   `json:"tool_id"`
	ToolDefinitionDigest string   `json:"tool_definition_digest,omitempty"`
	Effects              []string `json:"effects"`
	ResourceScopes       []string `json:"resource_scopes"`
	Arguments            any      `json:"arguments"`
	ArgumentsDigest      string   `json:"arguments_digest"`
	Preview              any      `json:"preview"`
	PreviewDigest        string   `json:"preview_digest"`
	Summary              string   `json:"summary"`
}

type ApprovalDecision struct {
	Status              string            `json:"status"`
	DecidedAt           string            `json:"decided_at"`
	Source              string            `json:"source"` // "authenticated_principal" | "runtime"
	Principal           *config.Principal `json:"principal"`
	ResumeID            *string           `json:"resume_id"`
	Reason              string            `json:"reason"`
	BindingDigest       string            `json:"binding_digest"`
	PolicyDigest        *string           `json:"policy_digest"`
	AuthorizationRuleID *string           `json:"authorization_rule_id"`
}

// ToolOutcomeRecord matches docs/reference/schemas/tool-outcome.schema.json.
type ToolOutcomeRecord struct {
	SchemaVersion  string                `json:"schema_version"`
	OutcomeID      string                `json:"outcome_id"`
	OperationID    string                `json:"operation_id"`
	RunID          string                `json:"run_id"`
	ToolID         string                `json:"tool_id"`
	Status         string                `json:"status"`
	Effects        []string              `json:"effects"`
	ResourceScopes []string              `json:"resource_scopes"`
	ObservedAt     string                `json:"observed_at"`
	Output         any                   `json:"output,omitempty"`
	Failure        *cap.FailureData      `json:"failure,omitempty"`
	Retry          ToolOutcomeRetry      `json:"retry"`
	ArtifactRefs   []cap.ArtifactRefData `json:"artifact_refs,omitempty"`
}

type ToolOutcomeRetry struct {
	Policy                string `json:"policy"`
	Attempt               uint32 `json:"attempt"`
	MayRetryAutomatically bool   `json:"may_retry_automatically"`
}

// RecordedNodeValue stores a recorded clock or random value for deterministic replay (WF-STATE-004).
type RecordedNodeValue struct {
	RunID         string `json:"run_id"`
	NodeAttemptID string `json:"node_attempt_id"`
	Key           string `json:"key"`
	Kind          string `json:"kind"` // "clock" | "random"
	ValueJSON     []byte `json:"value_json"`
	ValueDigest   string `json:"value_digest"`
}

// Store is the unified transactional metadata + artifact storage interface for L1 and L2.
type Store interface {
	Profile() string
	OwnerEpoch() int64
	Close() error

	CheckIdempotency(scope, principalID, key, reqDigest string) (resultJSON []byte, found bool, err error)
	CreateRun(rec RunRecord, idempScope, idempKey, idempReqDigest string, idempResult []byte, events []EventEnvelope) error
	GetRun(runID string) (RunRecord, error)
	ListRuns() ([]RunRecord, error)
	ListNonTerminalRuns() ([]RunRecord, error)
	UpdateRunAndAppendEvents(run RunRecord, expectedEpoch int64, events []EventEnvelope, checkpoint *Checkpoint) error

	ListEvents(runID string, afterSeq int64) ([]EventEnvelope, error)
	GetLatestCheckpoint(runID string) (*Checkpoint, error)
	ListCheckpoints(runID string) ([]Checkpoint, error)

	UpsertOperation(op OperationRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error
	GetOperation(opID string) (OperationRecord, error)
	ListOperations(runID string) ([]OperationRecord, error)

	CreateApproval(rec ApprovalRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error
	GetApproval(approvalID string) (ApprovalRecord, error)
	ListApprovals(runID string, onlyPending bool) ([]ApprovalRecord, error)
	DecideApprovalCAS(approvalID, expectedBindingDigest string, decision ApprovalDecision, newStatus string,
		idempPrincipal, idempKey, idempReqDigest string, expectedEpoch int64, events []EventEnvelope, runUpdate *RunRecord, checkpoint *Checkpoint) (ApprovalRecord, error)

	RecordNodeValue(val RecordedNodeValue, expectedEpoch int64, event EventEnvelope) error
	GetNodeValue(runID, nodeAttemptID, key string) (RecordedNodeValue, bool, error)

	SaveToolOutcome(rec ToolOutcomeRecord) error
	ListToolOutcomes(runID string) ([]ToolOutcomeRecord, error)

	CommitArtifact(meta cap.ArtifactRefData, data []byte, expectedEpoch int64, event EventEnvelope) (cap.ArtifactRefData, error)
	ReadArtifact(artifactID string, version int64, expectedDigest string, maxBytes uint64) ([]byte, cap.ArtifactRefData, error)
	ListArtifacts(runID string) ([]cap.ArtifactRefData, error)
}
