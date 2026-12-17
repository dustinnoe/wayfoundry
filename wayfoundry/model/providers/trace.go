package providers

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
)

var traceFileMu sync.Mutex

type llmTraceEntry struct {
	Timestamp         string `json:"timestamp"`
	Kind              string `json:"kind"`
	Driver            string `json:"driver"`
	Endpoint          string `json:"endpoint,omitempty"`
	ProviderKey       string `json:"provider_key"`
	ProviderModel     string `json:"provider_model"`
	ModelCallID       string `json:"model_call_id"`
	Attempt           uint32 `json:"attempt"`
	Prompt            string `json:"prompt"`
	ResponseJSON      string `json:"response_json,omitempty"`
	ProviderRequestID string `json:"provider_request_id,omitempty"`
	InputTokens       *int64 `json:"input_tokens,omitempty"`
	OutputTokens      *int64 `json:"output_tokens,omitempty"`
	DurationMS        int64  `json:"duration_ms"`
	Error             string `json:"error,omitempty"`
}

type tracingProvider struct {
	inner    model.Provider
	driver   string
	endpoint string
	filePath string
}

func (t *tracingProvider) Invoke(ctx context.Context, req model.Request) (model.Response, *model.ProviderError) {
	start := time.Now()
	resp, perr := t.inner.Invoke(ctx, req)
	durMS := time.Since(start).Milliseconds()

	entry := llmTraceEntry{
		Timestamp:         time.Now().UTC().Format(time.RFC3339Nano),
		Kind:              "llm",
		Driver:            t.driver,
		Endpoint:          t.endpoint,
		ProviderKey:       req.ProviderKey,
		ProviderModel:     req.ProviderModel,
		ModelCallID:       req.ModelCallID,
		Attempt:           req.ProviderAttempt,
		Prompt:            req.Prompt,
		ResponseJSON:      string(resp.StructuredJSON),
		ProviderRequestID: resp.ProviderRequestID,
		InputTokens:       resp.Usage.InputTokens,
		OutputTokens:      resp.Usage.OutputTokens,
		DurationMS:        durMS,
	}
	if perr != nil {
		entry.Error = perr.Error()
		if entry.ProviderRequestID == "" {
			entry.ProviderRequestID = perr.ProviderRequestID
		}
	}
	appendTraceLine(t.filePath, entry)
	return resp, perr
}

func appendTraceLine(path string, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	b = append(b, '\n')
	traceFileMu.Lock()
	defer traceFileMu.Unlock()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(b)
}
