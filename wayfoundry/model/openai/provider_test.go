package openai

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

func TestOpenAIInvokeStructuredStrict(t *testing.T) {
	var received map[string]any
	var authHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		authHeader = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-request-id", "req_openai_123")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-1",
			"choices": [{"finish_reason": "stop", "message": {"role": "assistant", "content": "{\"severity\":\"high\"}"}}],
			"usage": {"prompt_tokens": 25, "completion_tokens": 9}
		}`))
	}))
	defer srv.Close()

	temp := 0.1
	maxTok := int64(128)
	seed := int64(42)
	p, err := New(Options{BaseURL: srv.URL, APIKey: "sk-secret-key"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	resp, perr := p.Invoke(context.Background(), model.Request{
		ProviderModel:  "gpt-4o-mini",
		Prompt:         "Classify issue",
		ResponseSchema: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,"properties":{"severity":{"type":"string"}},"required":["severity"]}`),
		Parameters: model.Parameters{
			Temperature:     &temp,
			MaxOutputTokens: &maxTok,
			Seed:            &seed,
		},
	})
	if perr != nil {
		t.Fatalf("Invoke failed: %v", perr)
	}
	if authHeader != "Bearer sk-secret-key" {
		t.Fatalf("unexpected auth header: %q", authHeader)
	}
	if resp.ProviderRequestID != "req_openai_123" {
		t.Fatalf("unexpected req id: %q", resp.ProviderRequestID)
	}
	if string(resp.StructuredJSON) != `{"severity":"high"}` {
		t.Fatalf("unexpected StructuredJSON: %s", string(resp.StructuredJSON))
	}
	if resp.Usage.Source != model.UsageProvider || *resp.Usage.InputTokens != 25 || *resp.Usage.OutputTokens != 9 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	rf := received["response_format"].(map[string]any)
	js := rf["json_schema"].(map[string]any)
	if rf["type"] != "json_schema" || js["strict"] != true {
		t.Fatalf("expected strict json_schema response_format, got %+v", rf)
	}
	sch := js["schema"].(map[string]any)
	if _, hasMeta := sch["$schema"]; hasMeta {
		t.Fatalf("expected $schema to be stripped")
	}
}

func TestOpenAIErrorAndRefusalHandling(t *testing.T) {
	t.Run("rate_limited_and_scrubs_secret", func(t *testing.T) {
		secret := "sk-super-secret-xyz"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("x-request-id", "req_429")
			w.Header().Set("Retry-After", "4")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"rate limit exceeded for ` + secret + `"}}`))
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: secret})
		_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "gpt-4o", Prompt: "hi"})
		if perr == nil || perr.Kind != model.ErrRateLimited || !perr.Retryable {
			t.Fatalf("expected retryable ErrRateLimited, got %+v", perr)
		}
		if perr.RetryAfter != 4*time.Second {
			t.Fatalf("expected RetryAfter=4s, got %v", perr.RetryAfter)
		}
		if strings.Contains(perr.SafeMessage, secret) {
			t.Fatalf("secret leaked in SafeMessage: %q", perr.SafeMessage)
		}
	})

	t.Run("refusal", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"id":"c1","choices":[{"message":{"role":"assistant","content":null,"refusal":"policy violation"}}]}`))
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: "sk-1"})
		_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "gpt-4o", Prompt: "hi"})
		if perr == nil || perr.Kind != model.ErrRefused || perr.Retryable {
			t.Fatalf("expected non-retryable ErrRefused, got %+v", perr)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: "sk-1"})
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
		defer cancel()
		_, perr := p.Invoke(ctx, model.Request{ProviderModel: "gpt-4o", Prompt: "hi"})
		if perr == nil || perr.Kind != model.ErrTimeout || !perr.Retryable {
			t.Fatalf("expected retryable ErrTimeout, got %+v", perr)
		}
	})
}
