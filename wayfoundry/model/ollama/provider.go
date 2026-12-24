// Package ollama implements model.Provider against an Ollama HTTP API server
// (/api/chat) using JSON Schema structured outputs.
package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/internal/providerhttp"
)

// DefaultBaseURL is the default local Ollama server address.
const DefaultBaseURL = "http://127.0.0.1:11434"

// Provider invokes an Ollama server using structured JSON outputs.
type Provider struct {
	baseURL string
	client  *http.Client
}

var _ model.Provider = (*Provider)(nil)

// New creates an Ollama model.Provider targeting baseURL (defaults to DefaultBaseURL if empty).
func New(baseURL string) *Provider {
	p, _ := NewWithTimeout(baseURL, "")
	return p
}

// NewWithTimeout creates an Ollama model.Provider targeting baseURL with an optional WayFoundry duration timeout.
func NewWithTimeout(baseURL, timeoutStr string) (*Provider, error) {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if u == "" {
		u = DefaultBaseURL
	}
	if !strings.Contains(u, "://") {
		u = "http://" + u
	}
	client, err := providerhttp.NewClient(timeoutStr)
	if err != nil {
		return nil, err
	}
	return &Provider{
		baseURL: u,
		client:  client,
	}, nil
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatOptions struct {
	Temperature *float64 `json:"temperature,omitempty"`
	TopP        *float64 `json:"top_p,omitempty"`
	NumPredict  *int64   `json:"num_predict,omitempty"`
	Seed        *int64   `json:"seed,omitempty"`
}

type chatRequest struct {
	Model    string          `json:"model"`
	Messages []chatMessage   `json:"messages"`
	Stream   bool            `json:"stream"`
	Think    bool            `json:"think"`
	Format   json.RawMessage `json:"format,omitempty"`
	Options  *chatOptions    `json:"options,omitempty"`
}

type chatResponse struct {
	Model           string      `json:"model"`
	Message         chatMessage `json:"message"`
	Done            bool        `json:"done"`
	Error           string      `json:"error,omitempty"`
	PromptEvalCount *int64      `json:"prompt_eval_count,omitempty"`
	EvalCount       *int64      `json:"eval_count,omitempty"`
}

// Invoke sends a structured chat completion request to Ollama's /api/chat endpoint.
func (p *Provider) Invoke(ctx context.Context, req model.Request) (model.Response, *model.ProviderError) {
	payload := chatRequest{
		Model: req.ProviderModel,
		Messages: []chatMessage{
			{Role: "user", Content: req.Prompt},
		},
		Stream: false,
		Think:  false,
	}
	if len(bytes.TrimSpace(req.ResponseSchema)) > 0 {
		payload.Format = json.RawMessage(req.ResponseSchema)
	}
	if req.Parameters.Temperature != nil || req.Parameters.TopP != nil || req.Parameters.MaxOutputTokens != nil || req.Parameters.Seed != nil {
		payload.Options = &chatOptions{
			Temperature: req.Parameters.Temperature,
			TopP:        req.Parameters.TopP,
			NumPredict:  req.Parameters.MaxOutputTokens,
			Seed:        req.Parameters.Seed,
		}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to encode ollama request",
			Usage:       model.UnavailableUsage(),
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/chat", bytes.NewReader(bodyBytes))
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to construct ollama HTTP request",
			Usage:       model.UnavailableUsage(),
		}
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		return model.Response{}, mapTransportError(ctx, err)
	}
	defer httpResp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(httpResp.Body, 4*1024*1024))
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrUnavailable,
			SafeMessage: "failed reading ollama response body",
			Retryable:   true,
			Usage:       model.UnavailableUsage(),
		}
	}

	if httpResp.StatusCode >= 400 {
		kind := model.ErrUnavailable
		retryable := httpResp.StatusCode >= 500 || httpResp.StatusCode == http.StatusTooManyRequests
		if httpResp.StatusCode == http.StatusTooManyRequests {
			kind = model.ErrRateLimited
		} else if httpResp.StatusCode < 500 {
			kind = model.ErrInvalidResponse
		}
		var errBody struct {
			Error string `json:"error"`
		}
		msg := fmt.Sprintf("ollama HTTP %d", httpResp.StatusCode)
		if json.Unmarshal(respBytes, &errBody) == nil && errBody.Error != "" {
			msg = fmt.Sprintf("ollama HTTP %d: %s", httpResp.StatusCode, errBody.Error)
		}
		var retryAfter time.Duration
		if retryable {
			retryAfter = providerhttp.ParseRetryAfterHeaders(httpResp.Header, time.Now().UTC())
		}
		return model.Response{}, &model.ProviderError{
			Kind:        kind,
			SafeMessage: msg,
			Retryable:   retryable,
			RetryAfter:  retryAfter,
			Usage:       model.UnavailableUsage(),
		}
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInvalidResponse,
			SafeMessage: "ollama returned malformed JSON envelope",
			Retryable:   true,
			Usage:       model.UnavailableUsage(),
		}
	}
	if parsed.Error != "" {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInvalidResponse,
			SafeMessage: "ollama error: " + parsed.Error,
			Usage:       model.UnavailableUsage(),
		}
	}

	content := bytes.TrimSpace([]byte(parsed.Message.Content))
	if !json.Valid(content) {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInvalidResponse,
			SafeMessage: "ollama message content is not valid JSON",
			Retryable:   true,
			Usage:       usageFromResponse(parsed),
		}
	}

	return model.Response{
		StructuredJSON: content,
		Usage:          usageFromResponse(parsed),
	}, nil
}

func usageFromResponse(r chatResponse) model.Usage {
	if r.PromptEvalCount != nil && r.EvalCount != nil {
		return model.ProviderUsage(*r.PromptEvalCount, *r.EvalCount, 0)
	}
	return model.UnavailableUsage()
}

func mapTransportError(ctx context.Context, err error) *model.ProviderError {
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return &model.ProviderError{
			Kind:        model.ErrCancelled,
			SafeMessage: "ollama request cancelled",
			Usage:       model.UnavailableUsage(),
		}
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &model.ProviderError{
			Kind:        model.ErrTimeout,
			SafeMessage: "ollama request timed out",
			Retryable:   true,
			Usage:       model.UnavailableUsage(),
		}
	}
	return &model.ProviderError{
		Kind:        model.ErrUnavailable,
		SafeMessage: fmt.Sprintf("ollama transport error: %v", err),
		Retryable:   true,
		Usage:       model.UnavailableUsage(),
	}
}
