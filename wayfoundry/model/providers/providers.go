// Package providers provides an extensible, config-driven factory for Wayfoundry
// model.Provider implementations (e.g. ollama, openai, anthropic, gemini).
package providers

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/anthropic"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/gemini"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/ollama"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/openai"
)

// Config holds transport and authentication settings resolved from
// config/application.yaml (and config/environments/<env>.yaml) model_providers.<key>.
type Config struct {
	Driver                  string
	Endpoint                string
	AllowInsecureConnection bool
	Credential              string
	Timeout                 string
}

// Constructor builds a model.Provider from resolved provider configuration.
type Constructor func(Config) (model.Provider, error)

func resolveAPIKey(credentialRef, fallbackEnvVar string) (string, error) {
	if strings.TrimSpace(credentialRef) != "" {
		return ResolveSecret(strings.TrimSpace(credentialRef))
	}
	if fallbackEnvVar != "" {
		if val, ok := os.LookupEnv(fallbackEnvVar); ok && val != "" {
			return val, nil
		}
		return "", fmt.Errorf("WF-CONFIG-004: missing credential: set model_providers.<key>.credential (secret://env/<VAR>) or environment variable %s", fallbackEnvVar)
	}
	return "", nil
}

var (
	mu      sync.RWMutex
	drivers = map[string]Constructor{
		"ollama": func(cfg Config) (model.Provider, error) {
			endpoint := strings.TrimSpace(cfg.Endpoint)
			if endpoint == "" {
				endpoint = strings.TrimSpace(os.Getenv("OLLAMA_HOST"))
			}
			return ollama.NewWithTimeout(endpoint, cfg.Timeout)
		},
		"openai": func(cfg Config) (model.Provider, error) {
			apiKey, err := resolveAPIKey(cfg.Credential, "OPENAI_API_KEY")
			if err != nil {
				return nil, fmt.Errorf("openai driver: %w", err)
			}
			return openai.New(openai.Options{
				BaseURL: cfg.Endpoint,
				APIKey:  apiKey,
				Timeout: cfg.Timeout,
			})
		},
		"anthropic": func(cfg Config) (model.Provider, error) {
			apiKey, err := resolveAPIKey(cfg.Credential, "ANTHROPIC_API_KEY")
			if err != nil {
				return nil, fmt.Errorf("anthropic driver: %w", err)
			}
			return anthropic.New(anthropic.Options{
				BaseURL: cfg.Endpoint,
				APIKey:  apiKey,
				Timeout: cfg.Timeout,
			})
		},
		"gemini": func(cfg Config) (model.Provider, error) {
			apiKey, err := resolveAPIKey(cfg.Credential, "GEMINI_API_KEY")
			if err != nil {
				return nil, fmt.Errorf("gemini driver: %w", err)
			}
			return gemini.New(gemini.Options{
				BaseURL: cfg.Endpoint,
				APIKey:  apiKey,
				Timeout: cfg.Timeout,
			})
		},
	}
)

// Register registers a named provider driver constructor (e.g. "openai", "anthropic").
func Register(driver string, ctor Constructor) {
	mu.Lock()
	defer mu.Unlock()
	drivers[driver] = ctor
}

// HasDriver reports whether a built-in or registered driver exists for the given name.
func HasDriver(driver string) bool {
	mu.RLock()
	defer mu.RUnlock()
	_, ok := drivers[driver]
	return ok
}

// ResolveDriver determines the driver name for a provider key and optional AdapterConfig.
func ResolveDriver(providerKey string, cfg Config) string {
	if strings.TrimSpace(cfg.Driver) != "" {
		return strings.TrimSpace(cfg.Driver)
	}
	return providerKey
}

// Build constructs a model.Provider for providerKey using cfg.Driver (or providerKey if empty).
func Build(providerKey string, cfg Config) (model.Provider, error) {
	driver := ResolveDriver(providerKey, cfg)
	mu.RLock()
	ctor, ok := drivers[driver]
	mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown model provider driver %q (for provider key %q)", driver, providerKey)
	}
	p, err := ctor(cfg)
	if err != nil {
		return nil, err
	}
	if tracePath := strings.TrimSpace(os.Getenv("WAYFOUNDRY_TRACE_FILE")); tracePath != "" {
		return &tracingProvider{
			inner:    p,
			driver:   driver,
			endpoint: cfg.Endpoint,
			filePath: tracePath,
		}, nil
	}
	return p, nil
}

// BuildFromRepo loads the resolved Wayfoundry application configuration for repoRoot/environment
// and constructs the model.Provider configured under model_providers.<providerKey>.
func BuildFromRepo(repoRoot, environment, providerKey string) (model.Provider, error) {
	resolved, err := config.Load(config.LoadOptions{
		RepoRoot:     repoRoot,
		Environment:  environment,
		IsProduction: environment == "production",
	})
	if err != nil {
		return nil, err
	}
	ad := resolved.Application.ModelProviders[providerKey]
	return Build(providerKey, Config{
		Driver:                  ad.Driver,
		Endpoint:                ad.Endpoint,
		AllowInsecureConnection: ad.AllowInsecureConnection,
		Credential:              ad.Credential,
		Timeout:                 ad.Timeout,
	})
}

// ResolveSecret resolves supported opaque secret:// references (such as secret://env/<VAR>).
func ResolveSecret(ref string) (string, error) {
	if ref == "" {
		return "", nil
	}
	if strings.HasPrefix(ref, "secret://env/") {
		varName := strings.TrimPrefix(ref, "secret://env/")
		if varName == "" {
			return "", fmt.Errorf("WF-CONFIG-004: empty environment variable name in secret reference %q", ref)
		}
		val, ok := os.LookupEnv(varName)
		if !ok || val == "" {
			return "", fmt.Errorf("WF-CONFIG-004: environment variable %q referenced by %q is unset", varName, ref)
		}
		return val, nil
	}
	return "", fmt.Errorf("WF-CONFIG-004: unsupported secret reference scheme %q (expected secret://env/<VAR>)", ref)
}
