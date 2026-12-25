package providers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildFromRepoOllamaConfig(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, "config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	appYAML := `schema_version: "0.1.0-alpha"
application_id: demo
runtime_spec_version: "0.1.0-alpha"
model_providers:
  local_llm:
    driver: ollama
    endpoint: http://localhost:11434
    allow_insecure_connection: true
    timeout: 2m
`
	if err := os.WriteFile(filepath.Join(cfgDir, "application.yaml"), []byte(appYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	p, err := BuildFromRepo(dir, "development", "local_llm")
	if err != nil {
		t.Fatalf("BuildFromRepo development failed: %v", err)
	}
	if p == nil {
		t.Fatalf("expected non-nil provider")
	}

	// Production MUST reject allow_insecure_connection: true
	if _, err := BuildFromRepo(dir, "production", "local_llm"); err == nil {
		t.Fatalf("expected production to reject allow_insecure_connection: true")
	}
}

func TestResolveSecretEnv(t *testing.T) {
	t.Setenv("WF_TEST_API_KEY", "sk-test-123")
	got, err := ResolveSecret("secret://env/WF_TEST_API_KEY")
	if err != nil || got != "sk-test-123" {
		t.Fatalf("ResolveSecret: got=%q err=%v", got, err)
	}
}

func TestResolveSecretRedactsPlaintext(t *testing.T) {
	const rawSecret = "sk-live-SUPERSECRET999"
	for _, bad := range []string{rawSecret, "secret://env/" + rawSecret, "secret://env/"} {
		if _, err := ResolveSecret(bad); err == nil {
			t.Fatalf("expected error for invalid secret ref %q", bad)
		} else if !strings.Contains(err.Error(), "WF-CONFIG-004") || strings.Contains(err.Error(), rawSecret) {
			t.Fatalf("expected redacted WF-CONFIG-004 error without raw secret for %q, got: %v", bad, err)
		}
	}
}

func TestBuiltInDriversRegisteredAndConfigurable(t *testing.T) {
	for _, drv := range []string{"ollama", "openai", "anthropic", "gemini"} {
		if !HasDriver(drv) {
			t.Fatalf("expected built-in driver %q to be registered", drv)
		}
	}

	dir := t.TempDir()
	cfgDir := filepath.Join(dir, "config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	appYAML := `schema_version: "0.1.0-alpha"
application_id: demo
runtime_spec_version: "0.1.0-alpha"
model_providers:
  openai_main:
    driver: openai
    credential: secret://env/WF_TEST_OPENAI_KEY
    timeout: 30s
  anthropic_main:
    driver: anthropic
    credential: secret://env/WF_TEST_ANTHROPIC_KEY
    timeout: 45s
  gemini_main:
    driver: gemini
    credential: secret://env/WF_TEST_GEMINI_KEY
    timeout: 30s
`
	if err := os.WriteFile(filepath.Join(cfgDir, "application.yaml"), []byte(appYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	// Missing env vars must fail closed.
	for _, key := range []string{"openai_main", "anthropic_main", "gemini_main"} {
		if _, err := BuildFromRepo(dir, "development", key); err == nil {
			t.Fatalf("expected BuildFromRepo(%q) to fail when secret env var is unset", key)
		}
	}

	t.Setenv("WF_TEST_OPENAI_KEY", "sk-openai-1")
	t.Setenv("WF_TEST_ANTHROPIC_KEY", "sk-anth-1")
	t.Setenv("WF_TEST_GEMINI_KEY", "AIza-gem-1")

	for _, key := range []string{"openai_main", "anthropic_main", "gemini_main"} {
		p, err := BuildFromRepo(dir, "development", key)
		if err != nil || p == nil {
			t.Fatalf("BuildFromRepo(%q) failed: p=%v err=%v", key, p, err)
		}
	}
}
