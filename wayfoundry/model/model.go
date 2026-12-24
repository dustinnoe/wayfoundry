// Package model defines structured model invocation and the provider-neutral
// runtime/provider boundary per WF-MODEL-001..010 and WF-AUTHOR-052..057.
package model

import (
	"context"
	"encoding/json"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
)

// Invoker is a closed runtime capability interface implemented by flow.NodeContext.
type Invoker interface {
	ModelRuntime(cap.Seal) cap.ModelRuntime
}

// UsageSource identifies how model token/cost usage was obtained.
type UsageSource string

const (
	UsageProvider    UsageSource = "provider"
	UsageEstimated   UsageSource = "estimated"
	UsageUnavailable UsageSource = "unavailable"
)

// Usage records token and cost metrics for one provider attempt.
type Usage struct {
	Source         UsageSource `json:"source"`
	InputTokens    *int64      `json:"input_tokens"`
	OutputTokens   *int64      `json:"output_tokens"`
	CostMicrounits *int64      `json:"cost_microunits"`
}

// ProviderUsage constructs provider-reported Usage metrics.
func ProviderUsage(inputTokens, outputTokens, costMicrounits int64) Usage {
	return Usage{
		Source:         UsageProvider,
		InputTokens:    &inputTokens,
		OutputTokens:   &outputTokens,
		CostMicrounits: &costMicrounits,
	}
}

// EstimatedUsage constructs estimated Usage metrics.
func EstimatedUsage(inputTokens, outputTokens, costMicrounits int64) Usage {
	return Usage{
		Source:         UsageEstimated,
		InputTokens:    &inputTokens,
		OutputTokens:   &outputTokens,
		CostMicrounits: &costMicrounits,
	}
}

// UnavailableUsage constructs Usage when metrics are unavailable.
func UnavailableUsage() Usage {
	return Usage{Source: UsageUnavailable}
}

// Parameters holds the closed resolved parameter set for a model request.
type Parameters struct {
	Temperature     *float64 `json:"temperature,omitempty"`
	TopP            *float64 `json:"top_p,omitempty"`
	MaxOutputTokens *int64   `json:"max_output_tokens,omitempty"`
	Seed            *int64   `json:"seed,omitempty"`
}

// Request is the read-only request handed to a wired model.Provider (WF-AUTHOR-056).
type Request struct {
	ModelCallID          string
	ProviderAttempt      uint32
	ProviderKey          string
	ProviderModel        string
	Prompt               string
	ResponseSchema       []byte
	ResponseSchemaDigest string
	Parameters           Parameters
	Deadline             time.Time
}

// Response is returned by a wired model.Provider on success.
type Response struct {
	StructuredJSON    []byte
	ProviderRequestID string
	Usage             Usage
}

// ProviderErrorKind is the closed set of provider error classifications.
type ProviderErrorKind string

const (
	ErrCancelled       ProviderErrorKind = "cancelled"
	ErrTimeout         ProviderErrorKind = "timeout"
	ErrRateLimited     ProviderErrorKind = "rate_limited"
	ErrUnavailable     ProviderErrorKind = "unavailable"
	ErrRefused         ProviderErrorKind = "refused"
	ErrInvalidResponse ProviderErrorKind = "invalid_response"
	ErrInternal        ProviderErrorKind = "internal"
)

// ProviderError represents a structured failure returned by a model.Provider.
type ProviderError struct {
	Kind              ProviderErrorKind
	SafeMessage       string
	Retryable         bool
	RetryAfter        time.Duration
	ProviderRequestID string
	Usage             Usage
}

func (e *ProviderError) Error() string {
	if e == nil {
		return ""
	}
	return string(e.Kind) + ": " + e.SafeMessage
}

// Provider is the provider-neutral interface wired via wayfoundrygen.Providers.
type Provider interface {
	Invoke(context.Context, Request) (Response, *ProviderError)
}

// Structured invokes a declared model profile with bounded prompt view V and returns validated O (WF-AUTHOR-052..057).
func Structured[V, O any](ctx Invoker, profile string, view V) (O, error) {
	var zero O
	if ctx == nil {
		return zero, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "bug",
			Code:      "MODEL_CONTEXT_NIL",
			Message:   "model invoker context is nil",
			Retryable: false,
		}}
	}
	rt := ctx.ModelRuntime(cap.Seal{})
	if rt == nil {
		return zero, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "authorization",
			Code:      "MODEL_CAPABILITY_UNAVAILABLE",
			Message:   "model invocation is not permitted in this handler kind",
			Retryable: false,
		}}
	}
	viewJSON, err := json.Marshal(view)
	if err != nil {
		return zero, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "MODEL_VIEW_ENCODE_FAILED",
			Message:   "failed to encode model prompt view",
			Retryable: false,
		}}
	}
	respJSON, fail := rt.InvokeModel(profile, viewJSON, nil)
	if fail != nil {
		return zero, &cap.CapabilityErr{Fail: *fail}
	}
	var out O
	if err := json.Unmarshal(respJSON, &out); err != nil {
		return zero, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "MODEL_RESPONSE_DECODE_FAILED",
			Message:   "failed to decode structured model response",
			Retryable: false,
		}}
	}
	return out, nil
}
