// Package tool defines typed external boundary adapters, effect classes,
// resource scopes, structured outcomes, failures, and reconciliation APIs
// per WF-TOOL-001..013 and WF-AUTHOR-032..044, 069..071.
package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
)

// Effect represents one of the five closed Wayfoundry effect classes (WF-TOOL-002).
type Effect string

const (
	EffectPure        Effect = "pure"
	EffectRead        Effect = "read"
	EffectWrite       Effect = "write"
	EffectCommunicate Effect = "communicate"
	EffectDestroy     Effect = "destroy"
)

// CanonicalEffectOrder defines the canonical serialization order (WF-TOOL-013).
var CanonicalEffectOrder = []Effect{
	EffectPure,
	EffectRead,
	EffectWrite,
	EffectCommunicate,
	EffectDestroy,
}

// RetryPolicy represents a closed tool retry policy (WF-TOOL-012).
type RetryPolicy string

const (
	RetrySafe           RetryPolicy = "safe_retry"
	RetryIdempotencyKey RetryPolicy = "idempotency_key"
	RetryReconcile      RetryPolicy = "reconcile"
	RetryNeverAuto      RetryPolicy = "never_auto_retry"
)

// OutcomeStatus is the closed set of tool outcome statuses (WF-TOOL-005).
type OutcomeStatus string

const (
	StatusOK      OutcomeStatus = "ok"
	StatusEmpty   OutcomeStatus = "empty"
	StatusPartial OutcomeStatus = "partial"
	StatusFailed  OutcomeStatus = "failed"
	StatusUnknown OutcomeStatus = "unknown"
)

// FailureKind is the closed set of 14 failure kinds (WF-ERROR-002).
type FailureKind string

const (
	FailureValidation             FailureKind = "validation"
	FailureAuthentication         FailureKind = "authentication"
	FailureAuthorization          FailureKind = "authorization"
	FailureApprovalRequired       FailureKind = "approval_required"
	FailureNotFound               FailureKind = "not_found"
	FailureConflict               FailureKind = "conflict"
	FailureRateLimited            FailureKind = "rate_limited"
	FailureTimeout                FailureKind = "timeout"
	FailureCancelled              FailureKind = "cancelled"
	FailureBudgetExhausted        FailureKind = "budget_exhausted"
	FailureDependency             FailureKind = "dependency"
	FailurePermanent              FailureKind = "permanent"
	FailureBug                    FailureKind = "bug"
	FailureIncompatibleDefinition FailureKind = "incompatible_definition"
)

// Valid reports whether k is one of the 14 closed FailureKind values.
func (k FailureKind) Valid() bool {
	switch k {
	case FailureValidation, FailureAuthentication, FailureAuthorization, FailureApprovalRequired,
		FailureNotFound, FailureConflict, FailureRateLimited, FailureTimeout, FailureCancelled,
		FailureBudgetExhausted, FailureDependency, FailurePermanent, FailureBug, FailureIncompatibleDefinition:
		return true
	default:
		return false
	}
}

// DefaultRetryable reports whether k is transient by default (WF-ERROR-005).
func (k FailureKind) DefaultRetryable() bool {
	switch k {
	case FailureRateLimited, FailureTimeout:
		return true
	default:
		return false
	}
}

// Failure is a transport-safe structured failure value (WF-ERROR-003, WF-AUTHOR-042).
type Failure struct {
	Kind      FailureKind       `json:"kind"`
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Retryable bool              `json:"retryable"`
	Details   map[string]string `json:"details,omitempty"`
	Cause     *Failure          `json:"cause,omitempty"`
}

// FailureOption configures optional fields on Failure.
type FailureOption func(*Failure)

// Retryable overrides the default retryability of a Failure.
func Retryable(value bool) FailureOption {
	return func(f *Failure) {
		f.Retryable = value
	}
}

// Detail attaches a bounded safe string detail to a Failure.
func Detail(key, safeValue string) FailureOption {
	return func(f *Failure) {
		if f.Details == nil {
			f.Details = make(map[string]string)
		}
		if len(f.Details) < 32 {
			if len(safeValue) > 512 {
				safeValue = safeValue[:512]
			}
			f.Details[key] = safeValue
		}
	}
}

// Because attaches a causal Failure (bounded to depth 16).
func Because(cause Failure) FailureOption {
	return func(f *Failure) {
		c := cause
		f.Cause = &c
	}
}

var failureCodeRe = regexp.MustCompile(`^[A-Z][A-Z0-9_]{2,63}$`)

// NewFailure creates a validated transport-safe Failure (WF-AUTHOR-042).
func NewFailure(code string, kind FailureKind, safeMessage string, options ...FailureOption) Failure {
	if !failureCodeRe.MatchString(code) {
		code = "INVALID_FAILURE_CODE"
	}
	if !kind.Valid() {
		kind = FailureBug
	}
	if safeMessage == "" {
		safeMessage = "unspecified failure"
	}
	if len(safeMessage) > 2048 {
		safeMessage = safeMessage[:2048]
	}
	f := Failure{
		Kind:      kind,
		Code:      code,
		Message:   safeMessage,
		Retryable: kind.DefaultRetryable(),
	}
	for _, opt := range options {
		if opt != nil {
			opt(&f)
		}
	}
	// Enforce acyclic cause depth <= 16.
	depth := 0
	for cur := f.Cause; cur != nil; cur = cur.Cause {
		depth++
		if depth >= 16 {
			cur.Cause = nil
			break
		}
	}
	return f
}

// ToData converts a Failure to internal wire FailureData.
func (f Failure) ToData() cap.FailureData {
	d := cap.FailureData{
		Kind:      string(f.Kind),
		Code:      f.Code,
		Message:   f.Message,
		Retryable: f.Retryable,
	}
	if len(f.Details) > 0 {
		d.Details = make(map[string]string, len(f.Details))
		for k, v := range f.Details {
			d.Details[k] = v
		}
	}
	if f.Cause != nil {
		cd := f.Cause.ToData()
		d.Cause = &cd
	}
	return d
}

// FailureFromData converts internal FailureData to a public Failure.
func FailureFromData(d cap.FailureData) Failure {
	f := Failure{
		Kind:      FailureKind(d.Kind),
		Code:      d.Code,
		Message:   d.Message,
		Retryable: d.Retryable,
	}
	if len(d.Details) > 0 {
		f.Details = make(map[string]string, len(d.Details))
		for k, v := range d.Details {
			f.Details[k] = v
		}
	}
	if d.Cause != nil {
		c := FailureFromData(*d.Cause)
		f.Cause = &c
	}
	return f
}

// Completion expresses whether an adapter call's external effect occurred (WF-AUTHOR-071).
type Completion string

const (
	CompletionNotPerformed Completion = "not_performed"
	CompletionUnknown      Completion = "outcome_unknown"
)

// AdapterError is the closed error type returned by external tool Adapter interfaces (WF-AUTHOR-070..071).
type AdapterError struct {
	completion Completion
	failure    Failure
}

// NewAdapterError creates a validated AdapterError.
func NewAdapterError(completion Completion, failure Failure) *AdapterError {
	if completion != CompletionUnknown {
		completion = CompletionNotPerformed
	}
	return &AdapterError{
		completion: completion,
		failure:    failure,
	}
}

// Completion returns CompletionNotPerformed or CompletionUnknown.
func (e *AdapterError) Completion() Completion {
	if e == nil {
		return CompletionNotPerformed
	}
	return e.completion
}

// Failure returns the structured failure.
func (e *AdapterError) Failure() Failure {
	if e == nil {
		return Failure{}
	}
	return e.failure
}

func (e *AdapterError) Error() string {
	if e == nil {
		return ""
	}
	return e.failure.Code + ": " + e.failure.Message
}

// Context is the closed runtime execution context passed to tool Run and Reconcile handlers.
type Context interface {
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Cancellation() context.Context
	OperationID() string
	Attempt() uint32
	Effects() []Effect
	Scopes() []string
	IdempotencyKey() (string, bool)
	ToolContextRuntime(cap.Seal) cap.ToolContextRuntime
}

// PreviewContext is the closed effect-free context passed to tool Preview handlers.
type PreviewContext interface {
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	OperationID() string
	Effects() []Effect
	Scopes() []string
	previewContextSeal(cap.Seal)
}

// Adapter acquires the wired external adapter interface A from tool.Context (WF-AUTHOR-069).
func Adapter[A any](ctx Context) A {
	if ctx == nil {
		panic("wayfoundry: tool.Adapter called with nil context")
	}
	rt := ctx.ToolContextRuntime(cap.Seal{})
	if rt == nil {
		panic("wayfoundry: tool.Adapter unavailable in this context")
	}
	inst := rt.AdapterInstance()
	if inst == nil {
		panic("wayfoundry: tool adapter not bound")
	}
	typed, ok := inst.(A)
	if !ok {
		panic(fmt.Sprintf("wayfoundry: bound adapter %T does not implement requested interface", inst))
	}
	return typed
}

// OutcomeOption attaches optional metadata such as artifacts to a tool Outcome.
type OutcomeOption func(*outcomeMeta)

type outcomeMeta struct {
	artifacts []artifact.Ref
}

// WithArtifacts attaches already committed artifact.Ref values to a tool.Outcome (WF-AUTHOR-067).
func WithArtifacts(refs ...artifact.Ref) OutcomeOption {
	return func(m *outcomeMeta) {
		m.artifacts = append(m.artifacts, refs...)
	}
}

// Outcome represents the validated closed outcome of a tool invocation (WF-AUTHOR-040..041).
type Outcome[O any] struct {
	status    OutcomeStatus
	output    O
	hasOutput bool
	failure   Failure
	hasFail   bool
	artifacts []artifact.Ref
}

// OK constructs an ok Outcome carrying output and no failure.
func OK[O any](output O, options ...OutcomeOption) Outcome[O] {
	var meta outcomeMeta
	for _, opt := range options {
		if opt != nil {
			opt(&meta)
		}
	}
	return Outcome[O]{
		status:    StatusOK,
		output:    output,
		hasOutput: true,
		artifacts: meta.artifacts,
	}
}

// Empty constructs an empty Outcome carrying neither output nor failure.
func Empty[O any](options ...OutcomeOption) Outcome[O] {
	var meta outcomeMeta
	for _, opt := range options {
		if opt != nil {
			opt(&meta)
		}
	}
	return Outcome[O]{
		status:    StatusEmpty,
		artifacts: meta.artifacts,
	}
}

// Partial constructs a partial Outcome carrying both usable output and failure.
func Partial[O any](output O, failure Failure, options ...OutcomeOption) Outcome[O] {
	var meta outcomeMeta
	for _, opt := range options {
		if opt != nil {
			opt(&meta)
		}
	}
	return Outcome[O]{
		status:    StatusPartial,
		output:    output,
		hasOutput: true,
		failure:   failure,
		hasFail:   true,
		artifacts: meta.artifacts,
	}
}

// Fail constructs a failed Outcome carrying a failure and no output.
func Fail[O any](failure Failure, options ...OutcomeOption) Outcome[O] {
	var meta outcomeMeta
	for _, opt := range options {
		if opt != nil {
			opt(&meta)
		}
	}
	return Outcome[O]{
		status:    StatusFailed,
		failure:   failure,
		hasFail:   true,
		artifacts: meta.artifacts,
	}
}

// Unknown constructs an unknown Outcome carrying a non-auto-retryable failure and no output.
func Unknown[O any](failure Failure, options ...OutcomeOption) Outcome[O] {
	var meta outcomeMeta
	for _, opt := range options {
		if opt != nil {
			opt(&meta)
		}
	}
	failure.Retryable = false
	return Outcome[O]{
		status:    StatusUnknown,
		failure:   failure,
		hasFail:   true,
		artifacts: meta.artifacts,
	}
}

// Status returns the closed OutcomeStatus.
func (o Outcome[O]) Status() OutcomeStatus { return o.status }

// Output returns the output value when present (ok or partial).
func (o Outcome[O]) Output() (O, bool) { return o.output, o.hasOutput }

// Failure returns the structured failure when present (partial, failed, or unknown).
func (o Outcome[O]) Failure() (Failure, bool) { return o.failure, o.hasFail }

// Artifacts returns a copy of any attached artifact references.
func (o Outcome[O]) Artifacts() []artifact.Ref {
	if len(o.artifacts) == 0 {
		return nil
	}
	out := make([]artifact.Ref, len(o.artifacts))
	copy(out, o.artifacts)
	return out
}

// Err returns nil only for StatusOK; otherwise it returns a sealed error
// preserving empty, partial, failed, or unknown semantics (WF-AUTHOR-013, WF-AUTHOR-041).
func (o Outcome[O]) Err() error {
	switch o.status {
	case StatusOK:
		return nil
	case StatusEmpty:
		return &cap.SealedError{Kind: cap.SealedToolEmpty}
	case StatusPartial:
		fd := o.failure.ToData()
		return &cap.SealedError{Kind: cap.SealedToolPartial, Failure: &fd}
	case StatusFailed:
		fd := o.failure.ToData()
		return &cap.SealedError{Kind: cap.SealedToolFailed, Failure: &fd}
	case StatusUnknown:
		fd := o.failure.ToData()
		fd.Retryable = false
		return &cap.SealedError{Kind: cap.SealedToolUnknown, Failure: &fd}
	default:
		fd := NewFailure("UNINITIALIZED_OUTCOME", FailureBug, "tool returned uninitialized outcome").ToData()
		return &cap.SealedError{Kind: cap.SealedToolFailed, Failure: &fd}
	}
}

// Handler is the typed tool execution function signature (WF-TOOL-003).
type Handler[I, O any] func(Context, I) Outcome[O]

// PreviewHandler produces a deterministic, redacted approval preview (WF-AUTHOR-037).
type PreviewHandler[I, P any] func(PreviewContext, I) (P, error)

// ReconcileRequest supplies stable operation evidence to a ReconcileHandler (WF-AUTHOR-043).
type ReconcileRequest[I any] struct {
	OperationID          string
	Input                I
	IdempotencyKeyDigest string
	Attempt              uint32
}

// ReconcileResult is the closed result returned by a ReconcileHandler.
type ReconcileResult[O any] struct {
	status  string // "completed", "absent", "unknown"
	outcome Outcome[O]
	failure Failure
}

// Reconciled reports authoritative evidence of a known non-unknown outcome (WF-AUTHOR-044).
func Reconciled[O any](outcome Outcome[O]) ReconcileResult[O] {
	if outcome.Status() == StatusUnknown {
		return ReconcileUnknown[O](NewFailure(
			"RECONCILE_INVALID_UNKNOWN",
			FailureBug,
			"Reconciled must not be called with an unknown outcome",
		))
	}
	return ReconcileResult[O]{status: "completed", outcome: outcome}
}

// Absent reports authoritative evidence that the external effect did not occur (WF-AUTHOR-044).
func Absent[O any]() ReconcileResult[O] {
	return ReconcileResult[O]{status: "absent"}
}

// ReconcileUnknown reports that external evidence could not prove occurrence or absence.
func ReconcileUnknown[O any](failure Failure) ReconcileResult[O] {
	failure.Retryable = false
	return ReconcileResult[O]{status: "unknown", failure: failure}
}

// ReconcileHandler queries authoritative external state for an in-doubt operation.
type ReconcileHandler[I, O any] func(Context, ReconcileRequest[I]) ReconcileResult[O]

// Option is a closed tool constructor option.
type Option interface {
	applyToolOption(*toolBuildConfig)
}

type toolBuildConfig struct {
	scopes        []string
	extraEffects  []Effect
	retryPolicy   RetryPolicy
	idempotencyFn func(inputJSON []byte) (string, error)
	reconcileFn   func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (string, *cap.ToolOutcomeData, *cap.FailureData)
	previewFn     func(ctx any, inputJSON []byte) ([]byte, error)
	hasPreview    bool
}

type optionFunc func(*toolBuildConfig)

func (f optionFunc) applyToolOption(c *toolBuildConfig) { f(c) }

// Scope declares a literal resource-scope template (WF-AUTHOR-035).
func Scope(template string) Option {
	return optionFunc(func(c *toolBuildConfig) {
		c.scopes = append(c.scopes, template)
	})
}

// Also declares additional non-pure effects on a tool (WF-AUTHOR-034).
func Also(effects ...Effect) Option {
	return optionFunc(func(c *toolBuildConfig) {
		c.extraEffects = append(c.extraEffects, effects...)
	})
}

// Idempotency declares deterministic idempotency-key derivation from validated input.
func Idempotency[I any](key func(I) string) Option {
	return optionFunc(func(c *toolBuildConfig) {
		c.retryPolicy = RetryIdempotencyKey
		c.idempotencyFn = func(inputJSON []byte) (string, error) {
			var in I
			if err := json.Unmarshal(inputJSON, &in); err != nil {
				return "", err
			}
			return key(in), nil
		}
	})
}

// Reconcile declares a read-only reconciliation handler for in-doubt operations.
func Reconcile[I, O any](handler ReconcileHandler[I, O]) Option {
	return optionFunc(func(c *toolBuildConfig) {
		c.retryPolicy = RetryReconcile
		c.reconcileFn = func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (string, *cap.ToolOutcomeData, *cap.FailureData) {
			var in I
			if err := json.Unmarshal(inputJSON, &in); err != nil {
				fd := NewFailure("RECONCILE_INPUT_DECODE", FailureBug, "failed to decode reconcile input").ToData()
				return "unknown", nil, &fd
			}
			tctx, _ := ctx.(Context)
			res := handler(tctx, ReconcileRequest[I]{
				OperationID:          opID,
				Input:                in,
				IdempotencyKeyDigest: idemDigest,
				Attempt:              attempt,
			})
			switch res.status {
			case "completed":
				od := encodeOutcome(res.outcome)
				return "completed", &od, nil
			case "absent":
				return "absent", nil, nil
			default:
				fd := res.failure.ToData()
				return "unknown", nil, &fd
			}
		}
	})
}

// NeverAutoRetry explicitly declares that in-doubt operations are never auto-retried.
func NeverAutoRetry() Option {
	return optionFunc(func(c *toolBuildConfig) {
		c.retryPolicy = RetryNeverAuto
	})
}

// Preview declares a deterministic, effect-free approval preview handler (WF-AUTHOR-037).
func Preview[I, P any](handler PreviewHandler[I, P]) Option {
	return optionFunc(func(c *toolBuildConfig) {
		c.hasPreview = true
		c.previewFn = func(ctx any, inputJSON []byte) ([]byte, error) {
			var in I
			if err := json.Unmarshal(inputJSON, &in); err != nil {
				return nil, err
			}
			pctx, _ := ctx.(PreviewContext)
			preview, err := handler(pctx, in)
			if err != nil {
				return nil, err
			}
			return json.Marshal(preview)
		}
	})
}

// Definition is an opaque compiled tool declaration.
type Definition[I, O any] struct {
	spec cap.ToolExecSpec
}

// ExecSpec exposes the internal runtime spec for generated.BindTool.
func (d Definition[I, O]) ExecSpec(cap.Seal) cap.ToolExecSpec {
	return d.spec
}

func buildTool[I, O any](base Effect, run Handler[I, O], options []Option) Definition[I, O] {
	cfg := &toolBuildConfig{}
	for _, opt := range options {
		if opt != nil {
			opt.applyToolOption(cfg)
		}
	}
	effectSet := make(map[Effect]bool)
	effectSet[base] = true
	if base == EffectDestroy {
		effectSet[EffectWrite] = true
	}
	for _, e := range cfg.extraEffects {
		effectSet[e] = true
		if e == EffectDestroy {
			effectSet[EffectWrite] = true
		}
	}
	var canonicalEffects []string
	for _, e := range CanonicalEffectOrder {
		if effectSet[e] {
			canonicalEffects = append(canonicalEffects, string(e))
		}
	}
	retryPolicy := cfg.retryPolicy
	if retryPolicy == "" {
		switch base {
		case EffectPure, EffectRead:
			retryPolicy = RetrySafe
		default:
			retryPolicy = RetryNeverAuto
		}
	}
	spec := cap.ToolExecSpec{
		Effects:        canonicalEffects,
		ScopeTemplates: cfg.scopes,
		RetryPolicy:    string(retryPolicy),
		HasPreview:     cfg.hasPreview,
		IdempotencyFn:  cfg.idempotencyFn,
		PreviewFn:      cfg.previewFn,
		ReconcileFn:    cfg.reconcileFn,
		RunFn: func(ctx any, inputJSON []byte) (out cap.ToolOutcomeData) {
			defer func() {
				if r := recover(); r != nil {
					fd := NewFailure("TOOL_HANDLER_PANIC", FailureBug, "tool handler panicked").ToData()
					out = cap.ToolOutcomeData{
						Status:  string(StatusFailed),
						Failure: &fd,
					}
				}
			}()
			var in I
			if err := json.Unmarshal(inputJSON, &in); err != nil {
				fd := NewFailure("TOOL_INPUT_DECODE", FailureValidation, "failed to decode tool input").ToData()
				return cap.ToolOutcomeData{Status: string(StatusFailed), Failure: &fd}
			}
			tctx, _ := ctx.(Context)
			res := run(tctx, in)
			return encodeOutcome(res)
		},
	}
	return Definition[I, O]{spec: spec}
}

func encodeOutcome[O any](res Outcome[O]) cap.ToolOutcomeData {
	out := cap.ToolOutcomeData{
		Status: string(res.status),
	}
	if res.hasOutput {
		b, err := json.Marshal(res.output)
		if err != nil {
			fd := NewFailure("TOOL_OUTPUT_ENCODE", FailureBug, "failed to encode tool output").ToData()
			return cap.ToolOutcomeData{Status: string(StatusFailed), Failure: &fd}
		}
		out.OutputJSON = b
	}
	if res.hasFail {
		fd := res.failure.ToData()
		out.Failure = &fd
	}
	if len(res.artifacts) > 0 {
		out.Artifacts = make([]cap.ArtifactRefData, len(res.artifacts))
		for i, a := range res.artifacts {
			out.Artifacts[i] = a.Data()
		}
	}
	return out
}

// Pure declares a pure tool with no external dependencies or effects (WF-TOOL-001).
func Pure[I, O any](run Handler[I, O], options ...Option) Definition[I, O] {
	return buildTool(EffectPure, run, options)
}

// Read declares a read-only external tool (WF-TOOL-001).
func Read[I, O any](run Handler[I, O], options ...Option) Definition[I, O] {
	return buildTool(EffectRead, run, options)
}

// Write declares a mutating external tool (WF-TOOL-001).
func Write[I, O any](run Handler[I, O], options ...Option) Definition[I, O] {
	return buildTool(EffectWrite, run, options)
}

// Communicate declares an externally communicating tool (WF-TOOL-001).
func Communicate[I, O any](run Handler[I, O], options ...Option) Definition[I, O] {
	return buildTool(EffectCommunicate, run, options)
}

// Destroy declares a destructive tool (implicitly includes write) (WF-TOOL-001..002).
func Destroy[I, O any](run Handler[I, O], options ...Option) Definition[I, O] {
	return buildTool(EffectDestroy, run, options)
}

// Reference is the closed interface satisfied by generated tool.Ref[I, O] bindings.
type Reference interface {
	ToolID() string
	toolRefSeal(cap.Seal)
}

// Ref is a typed generated reference to a declared tool (WF-AUTHOR-051).
type Ref[I, O any] struct {
	id string
}

// NewRef constructs a Ref; intended solely for internal generated package.
func NewRef[I, O any](_ cap.Seal, id string) Ref[I, O] {
	return Ref[I, O]{id: id}
}

// ToolID returns the canonical tool definition ID.
func (r Ref[I, O]) ToolID() string { return r.id }

func (Ref[I, O]) toolRefSeal(cap.Seal) {}

// Invoker is a closed runtime capability interface implemented by flow.NodeContext.
type Invoker interface {
	ToolRuntime(cap.Seal) cap.ToolRuntime
}

// Call invokes a declared tool through the governed runtime capability (WF-AUTHOR-038).
func Call[I, O any](ctx Invoker, ref Ref[I, O], input I) Outcome[O] {
	if ctx == nil {
		return Fail[O](NewFailure("TOOL_CONTEXT_NIL", FailureBug, "tool invoker context is nil"))
	}
	rt := ctx.ToolRuntime(cap.Seal{})
	if rt == nil {
		return Fail[O](NewFailure("TOOL_CAPABILITY_UNAVAILABLE", FailureAuthorization, "tool invocation is not permitted in this handler kind"))
	}
	rawIn, err := json.Marshal(input)
	if err != nil {
		return Fail[O](NewFailure("TOOL_INPUT_ENCODE", FailureValidation, "failed to encode tool input"))
	}
	res := rt.InvokeTool(ref.id, rawIn)
	var refs []artifact.Ref
	for _, a := range res.Artifacts {
		refs = append(refs, artifact.FromData(a))
	}
	var opts []OutcomeOption
	if len(refs) > 0 {
		opts = append(opts, WithArtifacts(refs...))
	}
	switch OutcomeStatus(res.Status) {
	case StatusOK:
		var out O
		if err := json.Unmarshal(res.OutputJSON, &out); err != nil {
			return Fail[O](NewFailure("TOOL_OUTPUT_DECODE", FailureValidation, "failed to decode tool output"))
		}
		return OK(out, opts...)
	case StatusEmpty:
		return Empty[O](opts...)
	case StatusPartial:
		var out O
		if err := json.Unmarshal(res.OutputJSON, &out); err != nil {
			return Fail[O](NewFailure("TOOL_OUTPUT_DECODE", FailureValidation, "failed to decode partial tool output"))
		}
		var fail Failure
		if res.Failure != nil {
			fail = FailureFromData(*res.Failure)
		}
		return Partial(out, fail, opts...)
	case StatusUnknown:
		var fail Failure
		if res.Failure != nil {
			fail = FailureFromData(*res.Failure)
		}
		return Unknown[O](fail, opts...)
	default:
		var fail Failure
		if res.Failure != nil {
			fail = FailureFromData(*res.Failure)
		} else {
			fail = NewFailure("TOOL_FAILED", FailureDependency, "tool invocation failed")
		}
		return Fail[O](fail, opts...)
	}
}
