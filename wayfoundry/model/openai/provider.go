// Package openai implements model.Provider against the OpenAI Chat Completions
// HTTP API (/chat/completions) with JSON Schema structured outputs.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/internal/providerhttp"
)

// DefaultBaseURL is the default OpenAI API base URL.
const DefaultBaseURL = "https://api.openai.com/v1"

// Options configures an OpenAI Provider instance.
type Options struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	Timeout    string
}

// Provider invokes OpenAI (or an OpenAI-compatible gateway) using structured JSON outputs.
type Provider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

var _ model.Provider = (*Provider)(nil)

// New constructs an OpenAI model.Provider from Options.
func New(opts Options) (*Provider, error) {
	if opts.APIKey == "" {
		return nil, errors.New("openai provider requires a non-empty API key")
	}
	client := opts.HTTPClient
	if client == nil {
		var err error
		client, err = providerhttp.NewClient(opts.Timeout)
		if err != nil {
			return nil, err
		}
	}
	return &Provider{
		baseURL: providerhttp.NormalizeBaseURL(opts.BaseURL, DefaultBaseURL),
		apiKey:  opts.APIKey,
		client:  client,
	}, nil
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type jsonSchemaSpec struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type responseFormat struct {
	Type       string          `json:"type"`
	JSONSchema *jsonSchemaSpec `json:"json_schema,omitempty"`
}

type chatRequest struct {
	Model               string          `json:"model"`
	Messages            []chatMessage   `json:"messages"`
	ResponseFormat      *responseFormat `json:"response_format,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
	TopP                *float64        `json:"top_p,omitempty"`
	MaxCompletionTokens *int64          `json:"max_completion_tokens,omitempty"`
	Seed                *int64          `json:"seed,omitempty"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Role    string  `json:"role"`
			Content *string `json:"content"`
			Refusal *string `json:"refusal"`
		} `json:"message"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     *int64 `json:"prompt_tokens"`
		CompletionTokens *int64 `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
}

// Invoke sends a structured chat completion request to OpenAI's /chat/completions endpoint.
func (p *Provider) Invoke(ctx context.Context, req model.Request) (model.Response, *model.ProviderError) {
	payload := chatRequest{
		Model: req.ProviderModel,
		Messages: []chatMessage{
			{Role: "user", Content: req.Prompt},
		},
		Temperature:         req.Parameters.Temperature,
		TopP:                req.Parameters.TopP,
		MaxCompletionTokens: req.Parameters.MaxOutputTokens,
		Seed:                req.Parameters.Seed,
	}

	if trimmed := bytes.TrimSpace(req.ResponseSchema); len(trimmed) > 0 {
		cleaned, err := providerhttp.StripSchemaMeta(trimmed)
		if err != nil {
			return model.Response{}, &model.ProviderError{
				Kind:        model.ErrInternal,
				SafeMessage: "failed to normalize openai response schema",
				Usage:       model.UnavailableUsage(),
			}
		}
		payload.ResponseFormat = &responseFormat{
			Type: "json_schema",
			JSONSchema: &jsonSchemaSpec{
				Name:   "wayfoundry_response",
				Strict: providerhttp.IsOpenAIStrictCompatible(cleaned),
				Schema: json.RawMessage(cleaned),
			},
		}
	} else {
		payload.ResponseFormat = &responseFormat{Type: "json_object"}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to encode openai request",
			Usage:       model.UnavailableUsage(),
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to construct openai HTTP request",
			Usage:       model.UnavailableUsage(),
		}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		return model.Response{}, providerhttp.MapTransportError(ctx, "openai", err, p.apiKey)
	}
	defer httpResp.Body.Close()

	reqID := httpResp.Header.Get("x-request-id")
	respBytes, err := providerhttp.ReadBoundedBody(httpResp.Body)
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrUnavailable,
			SafeMessage:       "failed reading openai response body",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             model.UnavailableUsage(),
		}
	}

	if httpResp.StatusCode >= 400 {
		detail := ""
		var parsedErr chatResponse
		if json.Unmarshal(respBytes, &parsedErr) == nil && parsedErr.Error != nil {
			detail = parsedErr.Error.Message
		}
		return model.Response{}, providerhttp.MapHTTPStatusErrorWithHeaders("openai", httpResp.StatusCode, httpResp.Header, detail, reqID, p.apiKey)
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "openai returned malformed JSON envelope",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             model.UnavailableUsage(),
		}
	}
	if reqID == "" {
		reqID = parsed.ID
	}
	usage := extractUsage(parsed)

	if parsed.Error != nil && parsed.Error.Message != "" {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       providerhttp.ScrubSecret("openai error: "+parsed.Error.Message, p.apiKey),
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}
	if len(parsed.Choices) == 0 {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "openai returned empty choices",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}

	choice := parsed.Choices[0]
	if choice.Message.Refusal != nil && *choice.Message.Refusal != "" {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrRefused,
			SafeMessage:       providerhttp.ScrubSecret("openai refused request: "+*choice.Message.Refusal, p.apiKey),
			Retryable:         false,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}
	if choice.Message.Content == nil {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "openai choice message content is null",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}

	content := bytes.TrimSpace([]byte(*choice.Message.Content))
	if !json.Valid(content) {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "openai message content is not valid JSON",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}

	return model.Response{
		StructuredJSON:    content,
		ProviderRequestID: reqID,
		Usage:             usage,
	}, nil
}

func extractUsage(r chatResponse) model.Usage {
	if r.Usage != nil && r.Usage.PromptTokens != nil && r.Usage.CompletionTokens != nil {
		return model.ProviderUsage(*r.Usage.PromptTokens, *r.Usage.CompletionTokens, 0)
	}
	return model.UnavailableUsage()
}
