package providers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildFromRepoOllamaConfig(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, "config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	appYAML := `schema_version: "0.1.0-draft"
application_id: demo
runtime_spec_version: "0.1.0-draft"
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
