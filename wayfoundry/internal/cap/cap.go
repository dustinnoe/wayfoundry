// Package cap provides sealed internal interfaces bridging public authoring packages
// (flow, tool, model, artifact, generated) with the internal execution engine without
// allowing application code to forge runtime capabilities or use reflection.
package cap

import (
	"context"
	"time"
)

// Seal is an unexported-to-users marker type used to close public interfaces.
type Seal struct{}

// FailureData is the transport-safe failure payload exchanged internally.
type FailureData struct {
	Kind      string            `json:"kind"`
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Retryable bool              `json:"retryable"`
	Details   map[string]string `json:"details,omitempty"`
	Cause     *FailureData      `json:"cause,omitempty"`
}

// ArtifactCreatedBy identifies the run/graph/node that created an artifact.
type ArtifactCreatedBy struct {
	RunID   string `json:"run_id"`
	GraphID string `json:"graph_id"`
	NodeID  string `json:"node_id"`
}

// ArtifactProvenance identifies operations and input artifacts that produced an artifact.
type ArtifactProvenance struct {
	OperationIDs     []string `json:"operation_ids"`
	InputArtifactIDs []string `json:"input_artifact_ids"`
}

// ArtifactRefData is the canonical wire representation of artifact.Ref.
type ArtifactRefData struct {
	SchemaVersion             string             `json:"schema_version"`
	ArtifactID                string             `json:"artifact_id"`
	Version                   int64              `json:"version"`
	MediaType                 string             `json:"media_type"`
	SizeBytes                 int64              `json:"size_bytes"`
	Digest                    string             `json:"digest"`
	LogicalRole               string             `json:"logical_role"`
	SensitivityClassification string             `json:"sensitivity_classification"`
	CreatedAt                 string             `json:"created_at"`
	CreatedBy                 ArtifactCreatedBy  `json:"created_by"`
	AccessScope               []string           `json:"access_scope"`
	Provenance                ArtifactProvenance `json:"provenance"`
	Metadata                  map[string]any     `json:"metadata,omitempty"`
}

// ArtifactRuntime is implemented by the runtime node context for artifact operations.
type ArtifactRuntime interface {
	CommitArtifactBytes(logicalRole, mediaType, sensitivity string, data []byte) (ArtifactRefData, *FailureData)
	ReadArtifactBytes(ref ArtifactRefData, maxBytes uint64) ([]byte, *FailureData)
}

// ToolOutcomeData is the runtime-normalized tool execution result.
type ToolOutcomeData struct {
	Status     string
	OutputJSON []byte
	Failure    *FailureData
	Artifacts  []ArtifactRefData
}

// ToolRuntime is implemented by the runtime node context for governed tool calls.
type ToolRuntime interface {
	InvokeTool(toolID string, inputJSON []byte) ToolOutcomeData
}

// ModelRuntime is implemented by the runtime node context for governed model calls.
type ModelRuntime interface {
	InvokeModel(profile string, viewJSON []byte, responseSchemaJSON []byte) ([]byte, *FailureData)
}

// ToolContextRuntime provides adapter lookup inside a tool Run handler.
type ToolContextRuntime interface {
	AdapterInstance() any
}

// NodeRuntime provides deterministic clock/randomness and cancellation inside a node.
type NodeRuntime interface {
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Now(key string) (time.Time, *FailureData)
	RandomUint64(key string, upperExclusive uint64) (uint64, *FailureData)
}

// CapabilityErr is the sealed runtime error returned by model, artifact, clock, or random calls.
type CapabilityErr struct {
	Fail FailureData
}

func (e *CapabilityErr) Error() string {
	return e.Fail.Code + ": " + e.Fail.Message
}

// SealedErrorKind classifies closed sentinel errors returned from handlers (WF-AUTHOR-013).
type SealedErrorKind string

const (
	SealedEmpty             SealedErrorKind = "empty"
	SealedFail              SealedErrorKind = "failed"
	SealedToolEmpty         SealedErrorKind = "tool_empty"
	SealedToolPartial       SealedErrorKind = "tool_partial"
	SealedToolFailed        SealedErrorKind = "tool_failed"
	SealedToolUnknown       SealedErrorKind = "tool_unknown"
	SealedCapabilityFailure SealedErrorKind = "capability_failure"
)

// SealedError preserves exact outcome semantics across handler returns.
type SealedError struct {
	Kind    SealedErrorKind
	Failure *FailureData
}

func (e *SealedError) Error() string {
	if e.Failure != nil {
		return e.Failure.Code + ": " + e.Failure.Message
	}
	return string(e.Kind)
}

// ToolInvocationRequest carries a tool handler execution into the engine.
type ToolInvocationRequest struct {
	Ctx         context.Context
	OperationID string
	Attempt     uint32
	Effects     []string
	Scopes      []string
	Idempotency string
	HasIdem     bool
	Adapter     any
	InputJSON   []byte
}

// GraphExecSpec is the runtime-executable representation of a compiled graph definition.
type GraphExecSpec struct {
	Category         string
	InitFn           func(ctx any, inputJSON []byte) ([]byte, error)
	AutoInitFn       func(inputJSON []byte) ([]byte, error)
	Nodes            map[string]NodeExecSpec
	ParallelGroups   map[string]ParallelExecSpec
	Collections      map[string]CollectionExecSpec
	Loops            map[string]LoopExecSpec
	UsesTools        []string
	UsesModels       []string
	ValidateInput    func([]byte) error
	ValidateState    func([]byte) error
	ValidateOutput   func([]byte) error
	InputSchemaJSON  []byte
	StateSchemaJSON  []byte
	OutputSchemaJSON []byte
}

// NodeExecSpec wraps a strongly-typed node handler with JSON boundary codecs.
type NodeExecSpec struct {
	SymbolName     string
	Kind           string // deterministic, model, subgraph, tool, artifact, router, join, approval, init, finish
	RunNode        func(ctx any, stateJSON []byte) ([]byte, error)
	RunRouter      func(ctx any, stateJSON []byte) (string, error)
	RunJoin        func(ctx any, baseJSON []byte, branches []BranchExecInput) ([]byte, error)
	RunFinish      func(ctx any, stateJSON []byte) ([]byte, error)
	RunApprove     func(ctx any, stateJSON []byte) (ApprovalExecRequest, error)
	ChildGraphID   string
	RunCallMapper  func(stateJSON []byte) ([]byte, error)
	RunCallReducer func(ctx any, stateJSON []byte, childOutJSON []byte) ([]byte, error)
	ReducerSymbol  string
}

// BranchExecInput passes settled parallel/collection branch outcomes to a Join handler.
type BranchExecInput struct {
	Ordinal   int
	Key       string
	Status    string
	StateJSON []byte
	HasState  bool
	Failure   *FailureData
}

// ApprovalExecRequest is the runtime representation of flow.ApprovalRequest[P].
type ApprovalExecRequest struct {
	Summary        string
	PreviewJSON    []byte
	ExpiresAfterMS uint64
}

// ParallelExecSpec describes a parallel region for the runtime.
type ParallelExecSpec struct {
	Name               string
	ForkSymbol         string
	BranchSymbols      []string
	JoinSymbol         string
	BranchOutcomes     []string
	IndependentEffects bool
}

// CollectionExecSpec describes a collection region for the runtime.
type CollectionExecSpec struct {
	Name               string
	SelectorSymbol     string
	KeySymbol          string
	ItemSymbol         string
	JoinSymbol         string
	MaxItems           uint32
	BranchOutcomes     []string
	IndependentEffects bool
	RunSelect          func(ctx any, stateJSON []byte) ([][]byte, error)
	RunKey             func(itemJSON []byte) (string, error)
	RunItem            func(ctx any, stateJSON []byte, itemJSON []byte, key string, index int) ([]byte, error)
}

// LoopExecSpec describes a bounded loop region.
type LoopExecSpec struct {
	Name         string
	HeaderSymbol string
	MaxVisits    uint32
}

// TargetExecSpec carries resolved external-system consistency, idempotency retention,
// and reconciliation bounds for a tool definition.
type TargetExecSpec struct {
	BaseTargetID           string
	Consistency            string // "" | "strong" | "eventual"
	SettleWindowMS         int64
	MaxReconcileAttempts   uint32
	IdempotencySupported   bool
	IdempotencyRetentionMS int64
	Reconcilable           bool
	Unverifiable           bool
	Overrides              []string
}

// ToolExecSpec is the runtime-executable representation of a tool definition.
type ToolExecSpec struct {
	Effects        []string
	ScopeTemplates []string
	RetryPolicy    string
	HasPreview     bool
	Target         *TargetExecSpec
	RunFn          func(ctx any, inputJSON []byte) ToolOutcomeData
	IdempotencyFn  func(inputJSON []byte) (string, error)
	PreviewFn      func(ctx any, inputJSON []byte) ([]byte, error)
	ReconcileFn    func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (status string, outcome *ToolOutcomeData, pendingReason string, fail *FailureData)
	ValidateInput  func([]byte) error
	ValidateOutput func([]byte) error
}
