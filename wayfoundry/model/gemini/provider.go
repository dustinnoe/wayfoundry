// Package gemini implements model.Provider against the Google Gemini
// generateContent HTTP API (/models/{model}:generateContent) with JSON Schema
// structured outputs.
package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/internal/providerhttp"
)

// DefaultBaseURL is the default Gemini API v1beta base URL.
const DefaultBaseURL = "https://generativelanguage.googleapis.com/v1beta"

// Options configures a Gemini Provider instance.
type Options struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	Timeout    string
}

// Provider invokes the Gemini generateContent API using structured JSON outputs.
type Provider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

var _ model.Provider = (*Provider)(nil)

// New constructs a Gemini model.Provider from Options.
func New(opts Options) (*Provider, error) {
	if opts.APIKey == "" {
		return nil, errors.New("gemini provider requires a non-empty API key")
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

type part struct {
	Text string `json:"text"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type generationConfig struct {
	ResponseMimeType   string          `json:"responseMimeType"`
	ResponseJsonSchema json.RawMessage `json:"responseJsonSchema,omitempty"`
	Temperature        *float64        `json:"temperature,omitempty"`
	TopP               *float64        `json:"topP,omitempty"`
	MaxOutputTokens    *int64          `json:"maxOutputTokens,omitempty"`
	Seed               *int64          `json:"seed,omitempty"`
}

type generateRequest struct {
	Contents         []content        `json:"contents"`
	GenerationConfig generationConfig `json:"generationConfig"`
}

type generateResponse struct {
	ResponseID     string `json:"responseId"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	Candidates []struct {
		Content      *content `json:"content"`
		FinishReason string   `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata *struct {
		PromptTokenCount     *int64 `json:"promptTokenCount"`
		CandidatesTokenCount *int64 `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

// Invoke sends a structured generation request to Gemini's :generateContent endpoint.
func (p *Provider) Invoke(ctx context.Context, req model.Request) (model.Response, *model.ProviderError) {
	genCfg := generationConfig{
		ResponseMimeType: "application/json",
		Temperature:      req.Parameters.Temperature,
		TopP:             req.Parameters.TopP,
		MaxOutputTokens:  req.Parameters.MaxOutputTokens,
		Seed:             req.Parameters.Seed,
	}
	if trimmed := bytes.TrimSpace(req.ResponseSchema); len(trimmed) > 0 {
		cleaned, err := providerhttp.StripSchemaMeta(trimmed)
		if err != nil {
			return model.Response{}, &model.ProviderError{
				Kind:        model.ErrInternal,
				SafeMessage: "failed to normalize gemini response schema",
				Usage:       model.UnavailableUsage(),
			}
		}
		genCfg.ResponseJsonSchema = json.RawMessage(cleaned)
	}

	payload := generateRequest{
		Contents: []content{
			{
				Role:  "user",
				Parts: []part{{Text: req.Prompt}},
			},
		},
		GenerationConfig: genCfg,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to encode gemini request",
			Usage:       model.UnavailableUsage(),
		}
	}

	modelName := strings.TrimPrefix(strings.TrimSpace(req.ProviderModel), "models/")
	endpoint := fmt.Sprintf("%s/models/%s:generateContent", p.baseURL, url.PathEscape(modelName))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrInternal,
			SafeMessage: "failed to construct gemini HTTP request",
			Usage:       model.UnavailableUsage(),
		}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", p.apiKey)

	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		return model.Response{}, providerhttp.MapTransportError(ctx, "gemini", err, p.apiKey)
	}
	defer httpResp.Body.Close()

	reqID := httpResp.Header.Get("x-goog-request-id")
	if reqID == "" {
		reqID = httpResp.Header.Get("x-request-id")
	}

	respBytes, err := providerhttp.ReadBoundedBody(httpResp.Body)
	if err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrUnavailable,
			SafeMessage:       "failed reading gemini response body",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             model.UnavailableUsage(),
		}
	}

	if httpResp.StatusCode >= 400 {
		detail := ""
		var parsedErr generateResponse
		if json.Unmarshal(respBytes, &parsedErr) == nil && parsedErr.Error != nil {
			detail = parsedErr.Error.Message
		}
		return model.Response{}, providerhttp.MapHTTPStatusErrorWithHeaders("gemini", httpResp.StatusCode, httpResp.Header, detail, reqID, p.apiKey)
	}

	var parsed generateResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "gemini returned malformed JSON envelope",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             model.UnavailableUsage(),
		}
	}
	if reqID == "" {
		reqID = parsed.ResponseID
	}
	usage := extractUsage(parsed)

	if parsed.Error != nil && parsed.Error.Message != "" {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       providerhttp.ScrubSecret("gemini error: "+parsed.Error.Message, p.apiKey),
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}
	if parsed.PromptFeedback != nil && parsed.PromptFeedback.BlockReason != "" && parsed.PromptFeedback.BlockReason != "BLOCK_REASON_UNSPECIFIED" {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrRefused,
			SafeMessage:       "gemini blocked prompt: " + parsed.PromptFeedback.BlockReason,
			Retryable:         false,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}
	if len(parsed.Candidates) == 0 {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "gemini returned empty candidates",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}

	cand := parsed.Candidates[0]
	if isRefusalFinishReason(cand.FinishReason) {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrRefused,
			SafeMessage:       "gemini refused response: " + cand.FinishReason,
			Retryable:         false,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}
	if cand.Content == nil || len(cand.Content.Parts) == 0 {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "gemini candidate has no content parts",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}

	var combined strings.Builder
	for _, pt := range cand.Content.Parts {
		combined.WriteString(pt.Text)
	}
	rawJSON := bytes.TrimSpace([]byte(combined.String()))
	if !json.Valid(rawJSON) {
		return model.Response{}, &model.ProviderError{
			Kind:              model.ErrInvalidResponse,
			SafeMessage:       "gemini candidate content is not valid JSON",
			Retryable:         true,
			ProviderRequestID: reqID,
			Usage:             usage,
		}
	}

	return model.Response{
		StructuredJSON:    rawJSON,
		ProviderRequestID: reqID,
		Usage:             usage,
	}, nil
}

func isRefusalFinishReason(reason string) bool {
	switch reason {
	case "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "IMAGE_SAFETY":
		return true
	default:
		return false
	}
}

func extractUsage(r generateResponse) model.Usage {
	if r.UsageMetadata != nil && r.UsageMetadata.PromptTokenCount != nil && r.UsageMetadata.CandidatesTokenCount != nil {
		return model.ProviderUsage(*r.UsageMetadata.PromptTokenCount, *r.UsageMetadata.CandidatesTokenCount, 0)
	}
	return model.UnavailableUsage()
}
