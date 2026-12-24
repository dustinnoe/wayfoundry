package anthropic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
)

func TestAnthropicInvokeStructuredToolUse(t *testing.T) {
	var received map[string]any
	var apiKeyHeader, versionHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/messages" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		apiKeyHeader = r.Header.Get("x-api-key")
		versionHeader = r.Header.Get("anthropic-version")
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("request-id", "req_anth_456")
		_, _ = w.Write([]byte(`{
			"id": "msg_1",
			"type": "message",
			"stop_reason": "tool_use",
			"content": [
				{"type": "tool_use", "name": "wayfoundry_response", "input": {"summary": "approved", "score": 9}}
			],
			"usage": {"input_tokens": 41, "output_tokens": 17}
		}`))
	}))
	defer srv.Close()

	maxTok := int64(256)
	p, err := New(Options{BaseURL: srv.URL, APIKey: "sk-ant-secret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	resp, perr := p.Invoke(context.Background(), model.Request{
		ProviderModel:  "claude-sonnet-4-5",
		Prompt:         "Summarize",
		ResponseSchema: []byte(`{"type":"object","properties":{"summary":{"type":"string"},"score":{"type":"integer"}},"required":["summary","score"]}`),
		Parameters:     model.Parameters{MaxOutputTokens: &maxTok},
	})
	if perr != nil {
		t.Fatalf("Invoke failed: %v", perr)
	}
	if apiKeyHeader != "sk-ant-secret" || versionHeader != DefaultAPIVersion {
		t.Fatalf("unexpected headers: key=%q ver=%q", apiKeyHeader, versionHeader)
	}
	if resp.ProviderRequestID != "req_anth_456" {
		t.Fatalf("unexpected req id: %q", resp.ProviderRequestID)
	}
	if string(resp.StructuredJSON) != `{"summary": "approved", "score": 9}` {
		t.Fatalf("unexpected StructuredJSON: %s", string(resp.StructuredJSON))
	}
	if resp.Usage.Source != model.UsageProvider || *resp.Usage.InputTokens != 41 || *resp.Usage.OutputTokens != 17 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	tc := received["tool_choice"].(map[string]any)
	if tc["type"] != "tool" || tc["name"] != structuredToolName {
		t.Fatalf("expected forced tool_choice, got %+v", tc)
	}
}

func TestAnthropicRefusalAndOverload(t *testing.T) {
	t.Run("refusal", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"id":"msg_ref","stop_reason":"refusal","content":[]}`))
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: "sk-ant-1"})
		_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "claude-sonnet-4-5", Prompt: "bad"})
		if perr == nil || perr.Kind != model.ErrRefused || perr.Retryable {
			t.Fatalf("expected non-retryable ErrRefused, got %+v", perr)
		}
	})

	t.Run("overloaded_529_scrubs_key", func(t *testing.T) {
		secret := "sk-ant-sensitive-999"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "9")
			w.WriteHeader(529)
			_, _ = w.Write([]byte(`{"error":{"type":"overloaded_error","message":"overloaded ` + secret + `"}}`))
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: secret})
		_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "claude-sonnet-4-5", Prompt: "hi"})
		if perr == nil || perr.Kind != model.ErrUnavailable || !perr.Retryable {
			t.Fatalf("expected retryable ErrUnavailable, got %+v", perr)
		}
		if perr.RetryAfter != 9*time.Second {
			t.Fatalf("expected RetryAfter=9s, got %v", perr.RetryAfter)
		}
		if strings.Contains(perr.SafeMessage, secret) {
			t.Fatalf("secret leaked: %q", perr.SafeMessage)
		}
	})
}
