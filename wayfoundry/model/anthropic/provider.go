// Package anthropic implements model.Provider against the Anthropic Messages
// HTTP API (/messages) using forced single-tool structured JSON outputs.
package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/internal/providerhttp"
)

const (
	// DefaultBaseURL is the default Anthropic API base URL.
	DefaultBaseURL = "https://api.anthropic.com/v1"
	// DefaultAPIVersion is the Anthropic-Version header sent with requests.
	DefaultAPIVersion = "2023-06-01"
	// DefaultMaxTokens is used when req.Parameters.MaxOutputTokens is unset (Anthropic requires max_tokens).
	DefaultMaxTokens int64 = 4096

	structuredToolName = "wayfoundry_response"
)

// Options configures an Anthropic Provider instance.
type Options struct {
	BaseURL    string
	APIKey     string
	APIVersion string
	HTTPClient *http.Client
	Timeout    string
}

// Provider invokes Anthropic's Messages API using structured JSON outputs.
type Provider struct {
	baseURL    string
	apiKey     string
	apiVersion string
	client     *http.Client
}

var _ model.Provider = (*Provider)(nil)

// New constructs an Anthropic model.Provider from Options.
func New(opts Options) (*Provider, error) {
	if opts.APIKey == "" {
		return nil, errors.New("anthropic provider requires a non-empty API key")
	}
	client := opts.HTTPClient
	if client == nil {
		var err error
		client, err = providerhttp.NewClient(opts.Timeout)
		if err != nil {
			return nil, err
		}
	}
	ver := opts.APIVersion
	if ver == "" {
		ver = DefaultAPIVersion
	}
	return &Provider{
		baseURL:    providerhttp.NormalizeBaseURL(opts.BaseURL, DefaultBaseURL),
		apiKey:     opts.APIKey,
		apiVersion: ver,
		client:     client,
	}, nil
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type toolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type toolChoice struct {
	Type string `json:"type"`
	Name string `json:"name,omitempty"`
}

type messagesRequest struct {
	Model       string           `json:"model"`
	MaxTokens   int64            `json:"max_tokens"`
	Messages    []message        `json:"messages"`
	Tools       []toolDefinition `json:"tools,omitempty"`
	ToolChoice  *toolChoice      `json:"tool_choice,omitempty"`
	Temperature *float64         `json:"temperature,omitempty"`
	TopP        *float64         `json:"top_p,omitempty"`
}

type contentBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type messagesResponse struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	StopReason string         `json:"stop_reason"`
	Content    []contentBlock `json:"content"`
	Usage      *struct {
		InputTokens  *int64 `json:"input_tokens"`
		OutputTokens *int64 `json:"output_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// Invoke sends a structured request to Anthropic's /messages endpoint.
func (p *Provider) Invoke(ctx context.Context, req model.Request) (model.Response, *model.ProviderError) {
	maxTokens := DefaultMaxTokens
	if req.Parameters.MaxOutputTokens != nil && *req.Parameters.MaxOutputTokens > 0 {
		maxTokens = *req.Parameters.MaxOutputTokens
	}

	payload := messagesRequest{
		Model:       req.ProviderModel,
		MaxTokens:   maxTokens,
		Messages:    []message{{Role: "user", Content: req.Prompt}},
		Temperature: req.Parameters.Temperature,
		TopP:        req.Parameters.TopP,
	}

	useForcedTool := false
	if trimmed := bytes.TrimSpace(req.ResponseSchema); len(trimmed) > 0 {
		cleaned, err := providerhttp.StripSchemaMeta(trimmed)
		if err != nil {
			return model.Response{}, &model.ProviderError{
				Kind:        model.ErrInternal,
				SafeMessage: "failed to normalize anthropic response schema",
				Usage:       model.UnavailableUsage(),
			}
		}
		payload.Tools = []toolDefinition{
			{
				Name:        structuredToolName,
				Description: "Return the structured JSON response conforming strictly to input_schema.",
				InputSchema: json.RawMessage(cleaned),
			},
		}
		payload.ToolChoice = &toolChoice{
			Type: "tool",
			Name: structuredToolName,
		}
		useForcedTool = true
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to encode anthropic request",
			Usage:       model.UnavailableUsage(),
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/messages", bytes.NewReader(bodyBytes))
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to construct anthropic HTTP request",
			Usage:       model.UnavailableUsage(),
		}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", p.apiVersion)

	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		return model.Response{}, providerhttp.MapTransportError(ctx, "anthropic", err, p.apiKey)
	}
	defer httpResp.Body.Close()

	reqID := httpResp.Header.Get("request-id")
	respBytes, err := providerhttp.ReadBoundedBody(httpResp.Body)
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrUnavailable,
			SafeMessage:       "failed reading anthropic response body",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             model.UnavailableUsage(),
		}
	}

	if httpResp.StatusCode >= 400 {
		detail := ""
		var parsedErr messagesResponse
		if json.Unmarshal(respBytes, &parsedErr) == nil && parsedErr.Error != nil {
			detail = parsedErr.Error.Message
		}
		// Anthropic returns 529 for overloaded API; MapHTTPStatusErrorWithHeaders maps >=500 to ErrUnavailable (Retryable: true) and parses Retry-After.
		return model.Response{}, providerhttp.MapHTTPStatusErrorWithHeaders("anthropic", httpResp.StatusCode, httpResp.Header, detail, reqID, p.apiKey)
	}

	var parsed messagesResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "anthropic returned malformed JSON envelope",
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
			SafeMessage:       providerhttp.ScrubSecret("anthropic error: "+parsed.Error.Message, p.apiKey),
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}
	if parsed.StopReason == "refusal" {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrRefused,
			SafeMessage:       "anthropic refused to complete the request",
			Retryable:         false,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}

	var content []byte
	if useForcedTool {
		for _, blk := range parsed.Content {
			if blk.Type == "tool_use" && blk.Name == structuredToolName {
				content = bytes.TrimSpace(blk.Input)
				break
			}
		}
		if len(content) == 0 {
			return model.Response{}, &model.ProviderError{
				Kind:              model.ErrInvalidResponse,
				SafeMessage:       "anthropic response did not include expected structured tool_use output",
				Retryable:         true,
				ProviderRequestID: reqID,
				Usage:             usage,
			}
		}
	} else {
		for _, blk := range parsed.Content {
			if blk.Type == "text" && len(bytes.TrimSpace([]byte(blk.Text))) > 0 {
				content = bytes.TrimSpace([]byte(blk.Text))
				break
			}
		}
	}

	if !json.Valid(content) {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "anthropic response content is not valid JSON",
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

func extractUsage(r messagesResponse) model.Usage {
	if r.Usage != nil && r.Usage.InputTokens != nil && r.Usage.OutputTokens != nil {
		return model.ProviderUsage(*r.Usage.InputTokens, *r.Usage.OutputTokens, 0)
	}
	return model.UnavailableUsage()
}
