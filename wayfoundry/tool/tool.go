// Package tool defines typed external boundary adapters, effect classes,
// resource scopes, structured outcomes, failures, and reconciliation APIs
// per WF-TOOL-001..013 and WF-AUTHOR-032..044, 069..071.
package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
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
	PreviewContextSeal(cap.Seal)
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
	status        string // "completed", "absent", "pending", "unknown"
	outcome       Outcome[O]
	pendingReason string
	failure       Failure
}

// Status returns the reconcile conclusion ("completed", "absent", "pending", or "unknown").
func (r ReconcileResult[O]) Status() string { return r.status }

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
// Only permitted for strongly consistent targets; forbidden from triggering write retries on
// eventually consistent targets.
func Absent[O any]() ReconcileResult[O] {
	return ReconcileResult[O]{status: "absent"}
}

// ReconcilePending reports that the external system is still settling or temporarily unable
// to confirm completion, instructing Wayfoundry to re-probe read-only reconciliation after
// deterministic backoff without re-running the mutating write.
func ReconcilePending[O any](safeReason string) ReconcileResult[O] {
	if safeReason == "" {
		safeReason = "external state still settling"
	}
	if len(safeReason) > 512 {
		safeReason = safeReason[:512]
	}
	return ReconcileResult[O]{status: "pending", pendingReason: safeReason}
}

// ReconcileUnknown reports that external evidence could not prove occurrence or absence.
func ReconcileUnknown[O any](failure Failure) ReconcileResult[O] {
	failure.Retryable = false
	return ReconcileResult[O]{status: "unknown", failure: failure}
}

// ReconcileHandler queries authoritative external state for an in-doubt operation.
type ReconcileHandler[I, O any] func(Context, ReconcileRequest[I]) ReconcileResult[O]

// Consistency classifies the read-after-write visibility guarantee of an external system.
type Consistency string

const (
	ConsistencyStrong   Consistency = "strong"
	ConsistencyEventual Consistency = "eventual"
)

// DefaultEventualMaxProbes is the default bounded reconcile probe limit for eventually consistent targets.
const DefaultEventualMaxProbes uint32 = 3

// EventualOption configures an EventualConsistency declaration.
type EventualOption interface {
	applyEventualOption(*eventualConfig)
}

type eventualConfig struct {
	maxProbes uint32
}

type eventualOptionFunc func(*eventualConfig)

func (f eventualOptionFunc) applyEventualOption(c *eventualConfig) { f(c) }

// MaxProbes bounds the number of read-only reconcile probes for an eventually consistent target.
func MaxProbes(n uint32) EventualOption {
	return eventualOptionFunc(func(c *eventualConfig) {
		c.maxProbes = n
	})
}

// IdempotencyOption configures idempotency key capabilities on a target or tool.
type IdempotencyOption interface {
	applyIdempotencyOption(*idempotencyConfig)
}

type idempotencyConfig struct {
	hasRetention bool
	retention    time.Duration
}

type idempotencyOptionFunc func(*idempotencyConfig)

func (f idempotencyOptionFunc) applyIdempotencyOption(c *idempotencyConfig) { f(c) }

// Retention declares how long the external system retains idempotency keys for deduplication.
func Retention(d time.Duration) IdempotencyOption {
	return idempotencyOptionFunc(func(c *idempotencyConfig) {
		c.hasRetention = true
		c.retention = d
	})
}

// TargetOption configures a tool's external target capabilities via tool.Target(...).
type TargetOption interface {
	applyTargetOption(*targetBuildConfig)
}

// TargetProfileOption configures a reusable external system profile via tool.DefineTarget(...).
// Every TargetProfileOption is also valid inside tool.Target(...) as an inline declaration or override.
type TargetProfileOption interface {
	TargetOption
	applyTargetProfileOption(*TargetProfile)
}

// TargetProfile is an immutable, reusable external-system capability profile
// conventionally declared in app/targets/<name>/target.go.
type TargetProfile struct {
	hasConsistency   bool
	consistency      Consistency
	settleWindow     time.Duration
	maxProbes        uint32
	hasIdemSupport   bool
	idemSupported    bool
	hasIdemRetention bool
	idemRetention    time.Duration
	unverifiable     bool
}

func (p TargetProfile) applyTargetOption(c *targetBuildConfig) {
	c.base = &p
}

// DefineTarget declares a reusable external-system capability profile.
func DefineTarget(options ...TargetProfileOption) TargetProfile {
	var p TargetProfile
	for _, opt := range options {
		if opt != nil {
			opt.applyTargetProfileOption(&p)
		}
	}
	return p
}

type targetBuildConfig struct {
	base             *TargetProfile
	hasConsistency   bool
	consistency      Consistency
	settleWindow     time.Duration
	maxProbes        uint32
	hasIdemSupport   bool
	idemSupported    bool
	hasIdemRetention bool
	idemRetention    time.Duration
	unverifiable     bool
	idempotencyFn    func(inputJSON []byte) (string, error)
	reconcileFn      func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (string, *cap.ToolOutcomeData, string, *cap.FailureData)
}

type targetProfileOpt struct {
	profileFn func(*TargetProfile)
	targetFn  func(*targetBuildConfig)
}

func (o targetProfileOpt) applyTargetProfileOption(p *TargetProfile) { o.profileFn(p) }
func (o targetProfileOpt) applyTargetOption(c *targetBuildConfig)    { o.targetFn(c) }

type targetOptFunc func(*targetBuildConfig)

func (f targetOptFunc) applyTargetOption(c *targetBuildConfig) { f(c) }

// StrongConsistency declares that read-after-write lookups on the target are authoritative
// and tool.Absent() reliably proves a write did not occur.
func StrongConsistency() TargetProfileOption {
	return targetProfileOpt{
		profileFn: func(p *TargetProfile) {
			p.hasConsistency = true
			p.consistency = ConsistencyStrong
			p.settleWindow = 0
			p.maxProbes = 0
		},
		targetFn: func(c *targetBuildConfig) {
			c.hasConsistency = true
			c.consistency = ConsistencyStrong
			c.settleWindow = 0
			c.maxProbes = 0
		},
	}
}

// EventualConsistency declares that read-after-write lookups may lag up to settleWindow.
// On eventually consistent targets, Wayfoundry re-probes read-only reconciliation on
// ReconcilePending and forbids Absent() from triggering automatic write retries.
func EventualConsistency(settleWindow time.Duration, options ...EventualOption) TargetProfileOption {
	var ec eventualConfig
	for _, opt := range options {
		if opt != nil {
			opt.applyEventualOption(&ec)
		}
	}
	probes := ec.maxProbes
	if probes == 0 {
		probes = DefaultEventualMaxProbes
	}
	return targetProfileOpt{
		profileFn: func(p *TargetProfile) {
			p.hasConsistency = true
			p.consistency = ConsistencyEventual
			p.settleWindow = settleWindow
			p.maxProbes = probes
		},
		targetFn: func(c *targetBuildConfig) {
			c.hasConsistency = true
			c.consistency = ConsistencyEventual
			c.settleWindow = settleWindow
			c.maxProbes = probes
		},
	}
}

// SupportsIdempotencyKeys declares that the target deduplicates mutating writes using an idempotency key.
func SupportsIdempotencyKeys(options ...IdempotencyOption) TargetProfileOption {
	var ic idempotencyConfig
	for _, opt := range options {
		if opt != nil {
			opt.applyIdempotencyOption(&ic)
		}
	}
	return targetProfileOpt{
		profileFn: func(p *TargetProfile) {
			p.hasIdemSupport = true
			p.idemSupported = true
			if ic.hasRetention {
				p.hasIdemRetention = true
				p.idemRetention = ic.retention
			}
		},
		targetFn: func(c *targetBuildConfig) {
			c.hasIdemSupport = true
			c.idemSupported = true
			if ic.hasRetention {
				c.hasIdemRetention = true
				c.idemRetention = ic.retention
			}
		},
	}
}

// NoIdempotencyKeys explicitly declares that the target (or overridden tool endpoint)
// does not support idempotency-key deduplication.
func NoIdempotencyKeys() TargetProfileOption {
	return targetProfileOpt{
		profileFn: func(p *TargetProfile) {
			p.hasIdemSupport = true
			p.idemSupported = false
			p.hasIdemRetention = false
			p.idemRetention = 0
		},
		targetFn: func(c *targetBuildConfig) {
			c.hasIdemSupport = true
			c.idemSupported = false
			c.hasIdemRetention = false
			c.idemRetention = 0
		},
	}
}

// Unverifiable declares that the target supports neither idempotency keys nor reliable
// read-only verification, forcing never_auto_retry.
func Unverifiable() TargetProfileOption {
	return targetProfileOpt{
		profileFn: func(p *TargetProfile) {
			p.unverifiable = true
		},
		targetFn: func(c *targetBuildConfig) {
			c.unverifiable = true
		},
	}
}

// IdempotencyKey binds a deterministic per-input idempotency key formula to a tool.Target(...) block.
func IdempotencyKey[I any](key func(I) string, options ...IdempotencyOption) TargetOption {
	var ic idempotencyConfig
	for _, opt := range options {
		if opt != nil {
			opt.applyIdempotencyOption(&ic)
		}
	}
	return targetOptFunc(func(c *targetBuildConfig) {
		c.idempotencyFn = func(inputJSON []byte) (string, error) {
			var in I
			if err := json.Unmarshal(inputJSON, &in); err != nil {
				return "", err
			}
			return key(in), nil
		}
		if ic.hasRetention {
			c.hasIdemRetention = true
			c.idemRetention = ic.retention
		}
	})
}

// VerifyWith binds a read-only reconciliation handler to a tool.Target(...) block.
func VerifyWith[I, O any](handler ReconcileHandler[I, O]) TargetOption {
	return targetOptFunc(func(c *targetBuildConfig) {
		c.reconcileFn = wrapReconcileHandler(handler)
	})
}

func wrapReconcileHandler[I, O any](handler ReconcileHandler[I, O]) func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (string, *cap.ToolOutcomeData, string, *cap.FailureData) {
	return func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (string, *cap.ToolOutcomeData, string, *cap.FailureData) {
		var in I
		if err := json.Unmarshal(inputJSON, &in); err != nil {
			fd := NewFailure("RECONCILE_INPUT_DECODE", FailureBug, "failed to decode reconcile input").ToData()
			return "unknown", nil, "", &fd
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
			return "completed", &od, "", nil
		case "absent":
			return "absent", nil, "", nil
		case "pending":
			return "pending", nil, res.pendingReason, nil
		default:
			fd := res.failure.ToData()
			return "unknown", nil, "", &fd
		}
	}
}

// Target declares the external system profile, per-tool overrides, and verification/idempotency
// bindings for a tool. Pass an optional base TargetProfile (e.g., stripe.Target) followed by
// tool-local overrides and bindings.
func Target(options ...TargetOption) Option {
	return optionFunc(func(c *toolBuildConfig) {
		tc := &targetBuildConfig{}
		for _, opt := range options {
			if opt != nil {
				opt.applyTargetOption(tc)
			}
		}
		c.target = tc
	})
}

// Option is a closed tool constructor option.
type Option interface {
	applyToolOption(*toolBuildConfig)
}

type toolBuildConfig struct {
	scopes        []string
	extraEffects  []Effect
	retryPolicy   RetryPolicy
	target        *targetBuildConfig
	idempotencyFn func(inputJSON []byte) (string, error)
	reconcileFn   func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (string, *cap.ToolOutcomeData, string, *cap.FailureData)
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
		c.reconcileFn = wrapReconcileHandler(handler)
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
	var targetSpec *cap.TargetExecSpec
	idemFn := cfg.idempotencyFn
	recFn := cfg.reconcileFn
	retryPolicy := cfg.retryPolicy

	if cfg.target != nil {
		tc := cfg.target
		resolved := &cap.TargetExecSpec{}
		if tc.base != nil {
			if tc.base.hasConsistency {
				resolved.Consistency = string(tc.base.consistency)
				resolved.SettleWindowMS = tc.base.settleWindow.Milliseconds()
				resolved.MaxReconcileAttempts = tc.base.maxProbes
			}
			if tc.base.hasIdemSupport {
				resolved.IdempotencySupported = tc.base.idemSupported
			}
			if tc.base.hasIdemRetention {
				resolved.IdempotencyRetentionMS = tc.base.idemRetention.Milliseconds()
			}
			resolved.Unverifiable = tc.base.unverifiable
		}
		if tc.hasConsistency {
			if tc.base != nil && tc.base.hasConsistency {
				resolved.Overrides = append(resolved.Overrides, "consistency")
			}
			resolved.Consistency = string(tc.consistency)
			resolved.SettleWindowMS = tc.settleWindow.Milliseconds()
			resolved.MaxReconcileAttempts = tc.maxProbes
		}
		if tc.hasIdemSupport {
			if tc.base != nil && tc.base.hasIdemSupport {
				resolved.Overrides = append(resolved.Overrides, "idempotency_keys")
			}
			resolved.IdempotencySupported = tc.idemSupported
			if !tc.idemSupported {
				resolved.IdempotencyRetentionMS = 0
			}
		}
		if tc.hasIdemRetention {
			if tc.base != nil && tc.base.hasIdemRetention {
				found := false
				for _, o := range resolved.Overrides {
					if o == "idempotency_keys" {
						found = true
						break
					}
				}
				if !found {
					resolved.Overrides = append(resolved.Overrides, "idempotency_keys")
				}
			}
			resolved.IdempotencyRetentionMS = tc.idemRetention.Milliseconds()
		}
		if tc.unverifiable {
			resolved.Unverifiable = true
			resolved.IdempotencySupported = false
			resolved.IdempotencyRetentionMS = 0
		}
		if tc.idempotencyFn != nil {
			idemFn = tc.idempotencyFn
			resolved.IdempotencySupported = true
		}
		if tc.reconcileFn != nil {
			recFn = tc.reconcileFn
			resolved.Reconcilable = true
		}
		targetSpec = resolved

		if base == EffectPure || base == EffectRead {
			retryPolicy = RetrySafe
		} else if resolved.Unverifiable {
			retryPolicy = RetryNeverAuto
		} else if idemFn != nil {
			retryPolicy = RetryIdempotencyKey
		} else if recFn != nil {
			retryPolicy = RetryReconcile
		} else {
			retryPolicy = RetryNeverAuto
		}
	}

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
		Target:         targetSpec,
		IdempotencyFn:  idemFn,
		PreviewFn:      cfg.previewFn,
		ReconcileFn:    recFn,
		RunFn: func(ctx any, inputJSON []byte) (out cap.ToolOutcomeData) {
			defer func() {
				if r := recover(); r != nil {
					msg := "tool handler panicked"
					if detail := formatToolPanic(r); detail != "" {
						msg = "tool handler panicked: " + detail
					}
					fd := NewFailure("TOOL_HANDLER_PANIC", FailureBug, msg).ToData()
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

func formatToolPanic(r any) string {
	raw, _ := canon.RedactString(fmt.Sprint(r))
	raw = strings.TrimSpace(raw)
	if len(raw) > 256 {
		raw = raw[:256] + "..."
	}
	var pcs [16]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		fr, more := frames.Next()
		file := filepath.ToSlash(fr.File)
		if fr.File != "" && !strings.Contains(file, "/runtime/") && !strings.Contains(file, "/wayfoundry/tool/") {
			if raw != "" {
				return fmt.Sprintf("%s (%s:%d)", raw, filepath.Base(fr.File), fr.Line)
			}
			return fmt.Sprintf("%s:%d", filepath.Base(fr.File), fr.Line)
		}
		if !more {
			break
		}
	}
	return raw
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
