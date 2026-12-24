package ollama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
)

func TestProviderInvokeStructured(t *testing.T) {
	var received map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model": "ripple-preview:latest",
			"message": {"role": "assistant", "content": "{\"answer\":\"42\"}"},
			"done": true,
			"prompt_eval_count": 12,
			"eval_count": 5
		}`))
	}))
	defer srv.Close()

	temp := 0.0
	maxTok := int64(64)
	p := New(srv.URL)
	resp, perr := p.Invoke(context.Background(), model.Request{
		ProviderModel:  "ripple-preview:latest",
		Prompt:         "What is the answer?",
		ResponseSchema: []byte(`{"type":"object","properties":{"answer":{"type":"string"}},"required":["answer"]}`),
		Parameters: model.Parameters{
			Temperature:     &temp,
			MaxOutputTokens: &maxTok,
		},
	})
	if perr != nil {
		t.Fatalf("Invoke failed: %v", perr)
	}
	if string(resp.StructuredJSON) != `{"answer":"42"}` {
		t.Fatalf("unexpected StructuredJSON: %s", string(resp.StructuredJSON))
	}
	if resp.Usage.Source != model.UsageProvider || resp.Usage.InputTokens == nil || *resp.Usage.InputTokens != 12 || resp.Usage.OutputTokens == nil || *resp.Usage.OutputTokens != 5 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if received["model"] != "ripple-preview:latest" || received["stream"] != false || received["think"] != false {
		t.Fatalf("unexpected request payload: %+v", received)
	}
}

func TestOllamaRetryAfterOn503(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "3")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"server busy"}`))
	}))
	defer srv.Close()

	p := New(srv.URL)
	_, perr := p.Invoke(context.Background(), model.Request{ProviderModel: "llama3", Prompt: "hi"})
	if perr == nil || perr.Kind != model.ErrUnavailable || !perr.Retryable || perr.RetryAfter != 3*time.Second {
		t.Fatalf("expected retryable ErrUnavailable with RetryAfter=3s, got %+v", perr)
	}
}
