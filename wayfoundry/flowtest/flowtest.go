// Package flowtest provides deterministic test doubles for unit-testing
// Wayfoundry graph handlers (nodes, init, routers, joins, collection items,
// and finish handlers) directly under standard `go test ./...`.
package flowtest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// RecordedToolCall captures one tool.Call invocation made against a NodeContext.
type RecordedToolCall struct {
	ToolID    string
	InputJSON []byte
}

// RecordedModelCall captures one model.Structured invocation made against a NodeContext.
type RecordedModelCall struct {
	Profile  string
	ViewJSON []byte
}

// Option configures a flowtest.NodeContext.
type Option func(*NodeContext)

// WithContext sets the underlying context.Context for Deadline/Done/Err.
func WithContext(ctx context.Context) Option {
	return func(n *NodeContext) {
		if ctx != nil {
			n.ctx = ctx
		}
	}
}

// WithFixedClock sets a deterministic UTC clock returned by ctx.Now(key).
func WithFixedClock(t time.Time) Option {
	return func(n *NodeContext) {
		n.clockNow = t.UTC()
		n.clockFn = nil
	}
}

// WithClockFunc provides a custom clock function for ctx.Now(key).
func WithClockFunc(fn func(key string) time.Time) Option {
	return func(n *NodeContext) {
		n.clockFn = fn
	}
}

// WithRandomSeed sets the deterministic seed used by ctx.RandomUint64(key, upper).
func WithRandomSeed(seed uint64) Option {
	return func(n *NodeContext) {
		if seed == 0 {
			seed = 1
		}
		n.rngState = seed
	}
}

// WithRunID sets the run_id stamped onto committed artifact references.
func WithRunID(runID string) Option {
	return func(n *NodeContext) {
		if runID != "" {
			n.runID = runID
		}
	}
}

// WithGraphID sets the graph_id stamped onto committed artifact references.
func WithGraphID(graphID string) Option {
	return func(n *NodeContext) {
		if graphID != "" {
			n.graphID = graphID
		}
	}
}

// WithNodeID sets the node_id stamped onto committed artifact references.
func WithNodeID(nodeID string) Option {
	return func(n *NodeContext) {
		if nodeID != "" {
			n.nodeID = nodeID
		}
	}
}

// WithToolStub registers a strongly-typed mock handler for tool.Call(ctx, ref, input).
func WithToolStub[I, O any](ref tool.Ref[I, O], fn func(in I) tool.Outcome[O]) Option {
	return func(n *NodeContext) {
		if fn == nil {
			return
		}
		n.toolStubs[ref.ToolID()] = func(inJSON []byte) cap.ToolOutcomeData {
			var in I
			if err := json.Unmarshal(inJSON, &in); err != nil {
				fd := tool.NewFailure("TEST_TOOL_INPUT_DECODE", tool.FailureValidation, err.Error()).ToData()
				return cap.ToolOutcomeData{Status: string(tool.StatusFailed), Failure: &fd}
			}
			out := fn(in)
			res := cap.ToolOutcomeData{Status: string(out.Status())}
			if v, ok := out.Output(); ok {
				raw, err := json.Marshal(v)
				if err != nil {
					fd := tool.NewFailure("TEST_TOOL_OUTPUT_ENCODE", tool.FailureBug, err.Error()).ToData()
					return cap.ToolOutcomeData{Status: string(tool.StatusFailed), Failure: &fd}
				}
				res.OutputJSON = raw
			}
			if f, ok := out.Failure(); ok {
				fd := f.ToData()
				res.Failure = &fd
			}
			for _, a := range out.Artifacts() {
				res.Artifacts = append(res.Artifacts, a.Data())
			}
			return res
		}
	}
}

// WithModelStub registers a strongly-typed mock handler for model.Structured[V, R](ctx, profile, view).
func WithModelStub[V, R any](profile string, fn func(view V) (R, error)) Option {
	return func(n *NodeContext) {
		if fn == nil || profile == "" {
			return
		}
		n.modelStubs[profile] = func(viewJSON []byte) ([]byte, *cap.FailureData) {
			var view V
			if err := json.Unmarshal(viewJSON, &view); err != nil {
				fd := tool.NewFailure("TEST_MODEL_VIEW_DECODE", tool.FailureValidation, err.Error()).ToData()
				return nil, &fd
			}
			resp, err := fn(view)
			if err != nil {
				var capErr *cap.CapabilityErr
				if errors.As(err, &capErr) {
					fd := capErr.Fail
					return nil, &fd
				}
				var se *cap.SealedError
				if errors.As(err, &se) && se.Failure != nil {
					fd := *se.Failure
					return nil, &fd
				}
				fd := tool.NewFailure("TEST_MODEL_FAILED", tool.FailureDependency, err.Error()).ToData()
				return nil, &fd
			}
			raw, err := json.Marshal(resp)
			if err != nil {
				fd := tool.NewFailure("TEST_MODEL_RESPONSE_ENCODE", tool.FailureBug, err.Error()).ToData()
				return nil, &fd
			}
			return raw, nil
		}
	}
}

type storedArtifact struct {
	ref  cap.ArtifactRefData
	data []byte
}

// NodeContext is an in-memory deterministic implementation of flow.NodeContext for unit tests.
type NodeContext struct {
	mu sync.Mutex

	ctx      context.Context
	clockNow time.Time
	clockFn  func(key string) time.Time
	rngState uint64
	runID    string
	graphID  string
	nodeID   string

	clockValues  map[string]time.Time
	clockKeys    []string
	randomValues map[string]uint64
	randomKeys   []string

	artifactSeq uint64
	artifacts   []storedArtifact
	artifactIdx map[string]storedArtifact

	toolStubs  map[string]func([]byte) cap.ToolOutcomeData
	modelStubs map[string]func([]byte) ([]byte, *cap.FailureData)
	toolCalls  []RecordedToolCall
	modelCalls []RecordedModelCall
}

// Ensure *NodeContext implements flow.NodeContext at compile time.
var _ flow.NodeContext = (*NodeContext)(nil)

// NewNodeContext creates a deterministic flow.NodeContext backed by an in-memory
// SHA-256-verified artifact store, fixed UTC clock (default 2026-01-01T00:00:00Z),
// and deterministic PRNG (default seed 1).
func NewNodeContext(opts ...Option) *NodeContext {
	n := &NodeContext{
		ctx:          context.Background(),
		clockNow:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		rngState:     1,
		runID:        "019c0000-0000-7000-8000-000000000001",
		graphID:      "test/task/unit/v1",
		nodeID:       "test/task/unit/v1#node",
		clockValues:  make(map[string]time.Time),
		randomValues: make(map[string]uint64),
		artifactIdx:  make(map[string]storedArtifact),
		toolStubs:    make(map[string]func([]byte) cap.ToolOutcomeData),
		modelStubs:   make(map[string]func([]byte) ([]byte, *cap.FailureData)),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(n)
		}
	}
	return n
}

// AdvanceClock moves the fixed clock forward by d.
func (n *NodeContext) AdvanceClock(d time.Duration) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.clockNow = n.clockNow.Add(d).UTC()
}

// Deadline delegates to the underlying context.Context.
func (n *NodeContext) Deadline() (time.Time, bool) { return n.ctx.Deadline() }

// Done delegates to the underlying context.Context.
func (n *NodeContext) Done() <-chan struct{} { return n.ctx.Done() }

// Err delegates to the underlying context.Context.
func (n *NodeContext) Err() error { return n.ctx.Err() }

// Now returns a deterministic UTC timestamp recorded by key (same key replays identical value).
func (n *NodeContext) Now(key string) (time.Time, error) {
	if key == "" {
		return time.Time{}, flow.NewCapabilityError(cap.Seal{}, tool.NewFailure("EMPTY_CLOCK_KEY", tool.FailureValidation, "clock key must be non-empty"))
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if existing, ok := n.clockValues[key]; ok {
		return existing, nil
	}
	var t time.Time
	if n.clockFn != nil {
		t = n.clockFn(key).UTC()
	} else {
		t = n.clockNow.UTC()
	}
	n.clockValues[key] = t
	n.clockKeys = append(n.clockKeys, key)
	return t, nil
}

// RandomUint64 returns a deterministic integer in [0, upperExclusive) recorded by key.
func (n *NodeContext) RandomUint64(key string, upperExclusive uint64) (uint64, error) {
	if key == "" {
		return 0, flow.NewCapabilityError(cap.Seal{}, tool.NewFailure("EMPTY_RANDOM_KEY", tool.FailureValidation, "random key must be non-empty"))
	}
	if upperExclusive == 0 {
		return 0, flow.NewCapabilityError(cap.Seal{}, tool.NewFailure("INVALID_RANDOM_BOUND", tool.FailureValidation, "upperExclusive must be positive"))
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if existing, ok := n.randomValues[key]; ok {
		return existing, nil
	}
	// SplitMix64 step for deterministic, well-distributed test outputs.
	n.rngState += 0x9e3779b97f4a7c15
	z := n.rngState
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z = z ^ (z >> 31)
	val := z % upperExclusive
	n.randomValues[key] = val
	n.randomKeys = append(n.randomKeys, key)
	return val, nil
}

// NodeContextSeal satisfies the sealed flow.NodeContext interface.
func (*NodeContext) NodeContextSeal(cap.Seal) {}

// ArtifactRuntime satisfies artifact.Invoker for artifact.CommitJSON/CommitBytes/ReadJSON/ReadBytes.
func (n *NodeContext) ArtifactRuntime(cap.Seal) cap.ArtifactRuntime { return n }

// ToolRuntime satisfies tool.Invoker for tool.Call.
func (n *NodeContext) ToolRuntime(cap.Seal) cap.ToolRuntime { return n }

// ModelRuntime satisfies model.Invoker for model.Structured.
func (n *NodeContext) ModelRuntime(cap.Seal) cap.ModelRuntime { return n }

// CommitArtifactBytes implements cap.ArtifactRuntime in-memory with SHA-256 digesting.
func (n *NodeContext) CommitArtifactBytes(logicalRole, mediaType, sensitivity string, data []byte) (cap.ArtifactRefData, *cap.FailureData) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.artifactSeq++
	artID := fmt.Sprintf("019c0000-0000-7000-8000-%012x", n.artifactSeq)
	cp := append([]byte(nil), data...)
	now := n.clockNow.UTC()
	if n.clockFn != nil {
		now = n.clockFn("artifact:" + artID).UTC()
	}
	ref := cap.ArtifactRefData{
		SchemaVersion:             wayfoundry.SpecVersion,
		ArtifactID:                artID,
		Version:                   1,
		MediaType:                 mediaType,
		SizeBytes:                 int64(len(cp)),
		Digest:                    canon.DigestBytes(cp),
		LogicalRole:               logicalRole,
		SensitivityClassification: sensitivity,
		CreatedAt:                 canon.FormatTimestamp(now),
		CreatedBy: cap.ArtifactCreatedBy{
			RunID:   n.runID,
			GraphID: n.graphID,
			NodeID:  n.nodeID,
		},
		AccessScope: []string{"run:" + n.runID},
		Provenance: cap.ArtifactProvenance{
			OperationIDs:     []string{},
			InputArtifactIDs: []string{},
		},
	}
	st := storedArtifact{ref: ref, data: cp}
	n.artifacts = append(n.artifacts, st)
	n.artifactIdx[artID] = st
	return ref, nil
}

// ReadArtifactBytes implements cap.ArtifactRuntime with SHA-256 and size verification.
func (n *NodeContext) ReadArtifactBytes(ref cap.ArtifactRefData, maxBytes uint64) ([]byte, *cap.FailureData) {
	n.mu.Lock()
	defer n.mu.Unlock()
	st, ok := n.artifactIdx[ref.ArtifactID]
	if !ok {
		fd := tool.NewFailure("ARTIFACT_NOT_FOUND", tool.FailureNotFound, fmt.Sprintf("artifact %q not found in flowtest store", ref.ArtifactID)).ToData()
		return nil, &fd
	}
	if uint64(len(st.data)) > maxBytes {
		fd := tool.NewFailure("ARTIFACT_TOO_LARGE", tool.FailureValidation, fmt.Sprintf("artifact size %d exceeds max_bytes %d", len(st.data), maxBytes)).ToData()
		return nil, &fd
	}
	actualDigest := canon.DigestBytes(st.data)
	if (ref.Digest != "" && actualDigest != ref.Digest) || actualDigest != st.ref.Digest || int64(len(st.data)) != st.ref.SizeBytes {
		fd := tool.NewFailure("ARTIFACT_DIGEST_MISMATCH", tool.FailurePermanent, "artifact failed SHA-256 verification").ToData()
		return nil, &fd
	}
	return append([]byte(nil), st.data...), nil
}

// InvokeTool implements cap.ToolRuntime using registered WithToolStub handlers.
func (n *NodeContext) InvokeTool(toolID string, inputJSON []byte) cap.ToolOutcomeData {
	n.mu.Lock()
	n.toolCalls = append(n.toolCalls, RecordedToolCall{
		ToolID:    toolID,
		InputJSON: append([]byte(nil), inputJSON...),
	})
	stub, ok := n.toolStubs[toolID]
	n.mu.Unlock()
	if !ok {
		fd := tool.NewFailure("TEST_TOOL_UNSTUBBED", tool.FailureBug, fmt.Sprintf("no flowtest.WithToolStub registered for tool %q", toolID)).ToData()
		return cap.ToolOutcomeData{Status: string(tool.StatusFailed), Failure: &fd}
	}
	return stub(inputJSON)
}

// InvokeModel implements cap.ModelRuntime using registered WithModelStub handlers.
func (n *NodeContext) InvokeModel(profile string, viewJSON []byte, _ []byte) ([]byte, *cap.FailureData) {
	n.mu.Lock()
	n.modelCalls = append(n.modelCalls, RecordedModelCall{
		Profile:  profile,
		ViewJSON: append([]byte(nil), viewJSON...),
	})
	stub, ok := n.modelStubs[profile]
	n.mu.Unlock()
	if !ok {
		fd := tool.NewFailure("TEST_MODEL_UNSTUBBED", tool.FailureBug, fmt.Sprintf("no flowtest.WithModelStub registered for profile %q", profile)).ToData()
		return nil, &fd
	}
	return stub(viewJSON)
}

// SeedArtifactJSON pre-commits a JSON artifact into the in-memory store for testing handlers that call artifact.ReadJSON.
func (n *NodeContext) SeedArtifactJSON(logicalRole string, sensitivity artifact.Sensitivity, value any) (artifact.Ref, error) {
	return artifact.CommitJSON(n, logicalRole, sensitivity, value)
}

// SeedArtifactBytes pre-commits raw bytes into the in-memory store for testing handlers that call artifact.ReadBytes.
func (n *NodeContext) SeedArtifactBytes(logicalRole, mediaType string, sensitivity artifact.Sensitivity, data []byte) (artifact.Ref, error) {
	return artifact.CommitBytes(n, logicalRole, mediaType, sensitivity, data)
}

// Artifacts returns all artifacts committed to this NodeContext in commit order.
func (n *NodeContext) Artifacts() []artifact.Ref {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]artifact.Ref, len(n.artifacts))
	for i, a := range n.artifacts {
		out[i] = artifact.FromData(a.ref)
	}
	return out
}

// ArtifactBytes returns a copy of the stored payload bytes for artifactID.
func (n *NodeContext) ArtifactBytes(artifactID string) ([]byte, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	st, ok := n.artifactIdx[artifactID]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), st.data...), true
}

// RecordedClockKeys returns the ordered keys passed to ctx.Now(key).
func (n *NodeContext) RecordedClockKeys() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.clockKeys...)
}

// RecordedRandomKeys returns the ordered keys passed to ctx.RandomUint64(key, upper).
func (n *NodeContext) RecordedRandomKeys() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.randomKeys...)
}

// ToolCalls returns a copy of all tool invocations recorded by this NodeContext.
func (n *NodeContext) ToolCalls() []RecordedToolCall {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]RecordedToolCall, len(n.toolCalls))
	copy(out, n.toolCalls)
	return out
}

// ModelCalls returns a copy of all model invocations recorded by this NodeContext.
func (n *NodeContext) ModelCalls() []RecordedModelCall {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]RecordedModelCall, len(n.modelCalls))
	copy(out, n.modelCalls)
	return out
}

type itemContext[I any] struct {
	*NodeContext
	item  I
	key   string
	index int
}

func (c *itemContext[I]) Item() I     { return c.item }
func (c *itemContext[I]) Key() string { return c.key }
func (c *itemContext[I]) Index() int  { return c.index }

// NewItemContext creates a deterministic flow.ItemContext[I] for unit-testing Collection item handlers.
func NewItemContext[I any](item I, key string, index int, opts ...Option) flow.ItemContext[I] {
	return &itemContext[I]{
		NodeContext: NewNodeContext(opts...),
		item:        item,
		key:         key,
		index:       index,
	}
}

// ToolOption configures a flowtest.ToolContext or flowtest.PreviewContext.
type ToolOption func(*ToolContext)

// WithAdapter injects a fake or stub external Adapter implementation for tool.Adapter[A](ctx).
func WithAdapter(adapter any) ToolOption {
	return func(t *ToolContext) {
		t.adapter = adapter
	}
}

// WithToolContext sets the underlying context.Context for cancellation/deadline propagation.
func WithToolContext(ctx context.Context) ToolOption {
	return func(t *ToolContext) {
		if ctx != nil {
			t.ctx = ctx
		}
	}
}

// WithToolDeadline sets an explicit deadline returned by ctx.Deadline().
func WithToolDeadline(deadline time.Time) ToolOption {
	return func(t *ToolContext) {
		t.deadline = deadline.UTC()
	}
}

// WithOperationID sets the operation ID returned by ctx.OperationID().
func WithOperationID(opID string) ToolOption {
	return func(t *ToolContext) {
		if opID != "" {
			t.opID = opID
		}
	}
}

// WithAttempt sets the 1-based execution attempt number returned by ctx.Attempt().
func WithAttempt(attempt uint32) ToolOption {
	return func(t *ToolContext) {
		if attempt > 0 {
			t.attempt = attempt
		}
	}
}

// WithIdempotencyKey sets the idempotency key returned by ctx.IdempotencyKey().
func WithIdempotencyKey(key string) ToolOption {
	return func(t *ToolContext) {
		t.idemKey = key
		t.hasIdem = key != ""
	}
}

// WithToolEffects sets the declared effects returned by ctx.Effects().
func WithToolEffects(effects ...tool.Effect) ToolOption {
	return func(t *ToolContext) {
		t.effects = append([]tool.Effect(nil), effects...)
	}
}

// WithToolScopes sets the resolved resource scopes returned by ctx.Scopes().
func WithToolScopes(scopes ...string) ToolOption {
	return func(t *ToolContext) {
		t.scopes = append([]string(nil), scopes...)
	}
}

// ToolContext is a deterministic test double implementing both tool.Context and tool.PreviewContext
// so adapter-backed tool Run, Reconcile, and Preview handlers can be unit-tested directly under `go test`.
type ToolContext struct {
	ctx      context.Context
	opID     string
	attempt  uint32
	effects  []tool.Effect
	scopes   []string
	idemKey  string
	hasIdem  bool
	adapter  any
	deadline time.Time
}

// NewToolContext constructs a deterministic tool.Context for unit-testing tool Run and Reconcile handlers.
func NewToolContext(opts ...ToolOption) *ToolContext {
	tc := &ToolContext{
		ctx:     context.Background(),
		opID:    "01900000-0000-7000-8000-000000000010",
		attempt: 1,
		effects: []tool.Effect{tool.EffectRead},
		scopes:  []string{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(tc)
		}
	}
	return tc
}

// NewPreviewContext constructs a deterministic tool.PreviewContext for unit-testing tool Preview handlers.
func NewPreviewContext(opts ...ToolOption) tool.PreviewContext {
	return NewToolContext(opts...)
}

func (t *ToolContext) Deadline() (time.Time, bool) {
	if !t.deadline.IsZero() {
		return t.deadline, true
	}
	return t.ctx.Deadline()
}
func (t *ToolContext) Done() <-chan struct{}                              { return t.ctx.Done() }
func (t *ToolContext) Err() error                                         { return t.ctx.Err() }
func (t *ToolContext) Cancellation() context.Context                      { return t.ctx }
func (t *ToolContext) OperationID() string                                { return t.opID }
func (t *ToolContext) Attempt() uint32                                    { return t.attempt }
func (t *ToolContext) Effects() []tool.Effect                             { return append([]tool.Effect(nil), t.effects...) }
func (t *ToolContext) Scopes() []string                                   { return append([]string(nil), t.scopes...) }
func (t *ToolContext) IdempotencyKey() (string, bool)                     { return t.idemKey, t.hasIdem }
func (t *ToolContext) ToolContextRuntime(cap.Seal) cap.ToolContextRuntime { return t }
func (t *ToolContext) AdapterInstance() any                               { return t.adapter }
func (t *ToolContext) PreviewContextSeal(cap.Seal)                        {}

var (
	_ tool.Context        = (*ToolContext)(nil)
	_ tool.PreviewContext = (*ToolContext)(nil)
)
