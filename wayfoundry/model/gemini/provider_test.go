package gemini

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

func TestGeminiInvokeStructured(t *testing.T) {
	var received map[string]any
	var keyHeader, rawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models/gemini-2.5-flash:generateContent" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		keyHeader = r.Header.Get("x-goog-api-key")
		rawQuery = r.URL.RawQuery
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-goog-request-id", "req_gem_789")
		_, _ = w.Write([]byte(`{
			"responseId": "resp_1",
			"candidates": [{
				"finishReason": "STOP",
				"content": {"role": "model", "parts": [{"text": "{\"route\":\"escalate\"}"}]}
			}],
			"usageMetadata": {"promptTokenCount": 33, "candidatesTokenCount": 8}
		}`))
	}))
	defer srv.Close()

	temp := 0.2
	p, err := New(Options{BaseURL: srv.URL, APIKey: "AIzaSecretKey"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	resp, perr := p.Invoke(context.Background(), model.Request{
		ProviderModel:  "gemini-2.5-flash",
		Prompt:         "Route ticket",
		ResponseSchema: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"route":{"type":"string"}},"required":["route"]}`),
		Parameters:     model.Parameters{Temperature: &temp},
	})
	if perr != nil {
		t.Fatalf("Invoke failed: %v", perr)
	}
	if keyHeader != "AIzaSecretKey" || rawQuery != "" {
		t.Fatalf("expected API key only in x-goog-api-key header, got header=%q query=%q", keyHeader, rawQuery)
	}
	if resp.ProviderRequestID != "req_gem_789" {
		t.Fatalf("unexpected req id: %q", resp.ProviderRequestID)
	}
	if string(resp.StructuredJSON) != `{"route":"escalate"}` {
		t.Fatalf("unexpected StructuredJSON: %s", string(resp.StructuredJSON))
	}
	if resp.Usage.Source != model.UsageProvider || *resp.Usage.InputTokens != 33 || *resp.Usage.OutputTokens != 8 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	gc := received["generationConfig"].(map[string]any)
	if gc["responseMimeType"] != "application/json" {
		t.Fatalf("expected application/json responseMimeType, got %+v", gc)
	}
	rjs := gc["responseJsonSchema"].(map[string]any)
	if _, hasMeta := rjs["$schema"]; hasMeta {
		t.Fatalf("expected $schema stripped from responseJsonSchema")
	}
}

func TestGeminiSafetyBlockAndErrors(t *testing.T) {
	t.Run("safety_block", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"promptFeedback":{"blockReason":"SAFETY"}}`))
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: "AIza1"})
		_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "gemini-2.5-flash", Prompt: "blocked"})
		if perr == nil || perr.Kind != model.ErrRefused || perr.Retryable {
			t.Fatalf("expected non-retryable ErrRefused, got %+v", perr)
		}
	})

	t.Run("unauthorized_scrubs_key", func(t *testing.T) {
		secret := "AIzaSuperSecret999"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":401,"message":"invalid key ` + secret + `"}}`))
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: secret})
		_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "gemini-2.5-flash", Prompt: "hi"})
		if perr == nil || perr.Kind != model.ErrRefused || perr.Retryable {
			t.Fatalf("expected non-retryable ErrRefused, got %+v", perr)
		}
		if strings.Contains(perr.SafeMessage, secret) {
			t.Fatalf("secret leaked: %q", perr.SafeMessage)
		}
	})

	t.Run("rate_limited_retry_after", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "6")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"message":"quota exceeded"}}`))
		}))
		defer srv.Close()

		p, _ := New(Options{BaseURL: srv.URL, APIKey: "AIza1"})
		_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "gemini-2.5-flash", Prompt: "hi"})
		if perr == nil || perr.Kind != model.ErrRateLimited || !perr.Retryable || perr.RetryAfter != 6*time.Second {
			t.Fatalf("expected retryable ErrRateLimited with RetryAfter=6s, got %+v", perr)
		}
	})
}
