// Package providerhttp contains shared HTTP, error-mapping, secret-scrubbing,
// and JSON-schema normalization helpers for built-in WayFoundry model.Provider drivers.
package providerhttp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
)

// MaxResponseBodyBytes bounds provider HTTP response reads (4 MiB).
const MaxResponseBodyBytes = 4 * 1024 * 1024

// MaxErrorMessageBytes truncates raw provider error strings before returning SafeMessage.
const MaxErrorMessageBytes = 512

// NewClient constructs an *http.Client honoring an optional WayFoundry duration string.
func NewClient(timeoutStr string) (*http.Client, error) {
	c := &http.Client{}
	if strings.TrimSpace(timeoutStr) != "" {
		ms, err := config.ParseDuration(strings.TrimSpace(timeoutStr))
		if err != nil {
			return nil, fmt.Errorf("invalid provider timeout %q: %w", timeoutStr, err)
		}
		c.Timeout = time.Duration(ms) * time.Millisecond
	}
	return c, nil
}

// NormalizeBaseURL trims whitespace and trailing slashes, falling back to defaultURL.
func NormalizeBaseURL(baseURL, defaultURL string) string {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if u == "" {
		return strings.TrimRight(defaultURL, "/")
	}
	if !strings.Contains(u, "://") {
		u = "https://" + u
	}
	return u
}

// ReadBoundedBody reads at most MaxResponseBodyBytes from r.
func ReadBoundedBody(r io.Reader) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, MaxResponseBodyBytes))
}

// ScrubSecret removes any accidental occurrence of secret from msg and truncates it.
func ScrubSecret(msg, secret string) string {
	if secret != "" {
		msg = strings.ReplaceAll(msg, secret, "[REDACTED]")
	}
	msg = strings.TrimSpace(msg)
	if len(msg) > MaxErrorMessageBytes {
		msg = msg[:MaxErrorMessageBytes] + "..."
	}
	return msg
}

// MapTransportError maps net/http client errors into structured model.ProviderError values.
func MapTransportError(ctx context.Context, providerName string, err error, secret string) *model.ProviderError {
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return &model.ProviderError{
			Kind:        model.ErrCancelled,
			SafeMessage: providerName + " request cancelled",
			Usage:       model.UnavailableUsage(),
		}
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &model.ProviderError{
			Kind:        model.ErrTimeout,
			SafeMessage: providerName + " request timed out",
			Retryable:   true,
			Usage:       model.UnavailableUsage(),
		}
	}
	return &model.ProviderError{
		Kind:        model.ErrUnavailable,
		SafeMessage: ScrubSecret(fmt.Sprintf("%s transport error: %v", providerName, err), secret),
		Retryable:   true,
		Usage:       model.UnavailableUsage(),
	}
}

// MapHTTPStatusError maps HTTP >=400 status codes into structured model.ProviderError values.
func MapHTTPStatusError(providerName string, statusCode int, detail, reqID, secret string) *model.ProviderError {
	kind := model.ErrUnavailable
	retryable := false

	switch {
	case statusCode == http.StatusTooManyRequests:
		kind = model.ErrRateLimited
		retryable = true
	case statusCode == http.StatusRequestTimeout || statusCode == http.StatusGatewayTimeout:
		kind = model.ErrTimeout
		retryable = true
	case statusCode >= 500:
		kind = model.ErrUnavailable
		retryable = true
	case statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden:
		kind = model.ErrRefused
		retryable = false
	default:
		kind = model.ErrInvalidResponse
		retryable = false
	}

	msg := fmt.Sprintf("%s HTTP %d", providerName, statusCode)
	if strings.TrimSpace(detail) != "" {
		msg = fmt.Sprintf("%s HTTP %d: %s", providerName, statusCode, detail)
	}
	return &model.ProviderError{
		Kind:              kind,
		SafeMessage:       ScrubSecret(msg, secret),
		Retryable:         retryable,
		ProviderRequestID: reqID,
		Usage:             model.UnavailableUsage(),
	}
}

// StripSchemaMeta removes top-level $schema and $id keywords that some provider APIs reject.
func StripSchemaMeta(raw []byte) ([]byte, error) {
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	delete(obj, "$schema")
	delete(obj, "$id")
	return json.Marshal(obj)
}

// IsOpenAIStrictCompatible reports whether every object node in schema has
// additionalProperties: false and lists all properties keys in required.
func IsOpenAIStrictCompatible(raw []byte) bool {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return false
	}
	return checkStrictNode(v)
}

func checkStrictNode(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return true
	}
	if t, _ := m["type"].(string); t == "object" {
		ap, hasAP := m["additionalProperties"].(bool)
		if !hasAP || ap {
			return false
		}
		if props, ok := m["properties"].(map[string]any); ok {
			reqSet := make(map[string]bool)
			if reqList, ok := m["required"].([]any); ok {
				for _, item := range reqList {
					if s, ok := item.(string); ok {
						reqSet[s] = true
					}
				}
			}
			for k, sub := range props {
				if !reqSet[k] {
					return false
				}
				if !checkStrictNode(sub) {
					return false
				}
			}
		}
	}
	if items, ok := m["items"]; ok {
		if !checkStrictNode(items) {
			return false
		}
	}
	for _, key := range []string{"$defs", "definitions"} {
		if defs, ok := m[key].(map[string]any); ok {
			for _, sub := range defs {
				if !checkStrictNode(sub) {
					return false
				}
			}
		}
	}
	for _, key := range []string{"anyOf", "oneOf", "allOf"} {
		if arr, ok := m[key].([]any); ok {
			for _, sub := range arr {
				if !checkStrictNode(sub) {
					return false
				}
			}
		}
	}
	return true
}
