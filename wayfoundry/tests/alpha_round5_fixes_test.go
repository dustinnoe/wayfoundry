package tests

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runCLISplit(t *testing.T, bin, dir string, extraEnv []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extraEnv...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			t.Fatalf("exec %v: %v", args, err)
		}
	}
	return outBuf.String(), errBuf.String(), code
}

func TestAlphaRound5_UnknownCommandWritesUsageToStderr(t *testing.T) {
	bin := buildTestCLI(t)
	dir := t.TempDir()

	stdout, stderr, code := runCLISplit(t, bin, dir, nil, "bogus")
	if code != 2 {
		t.Fatalf("expected exit 2 for unknown command, got %d (stdout=%q stderr=%q)", code, stdout, stderr)
	}
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("expected empty stdout for unknown command, got: %q", stdout)
	}
	if !strings.Contains(stderr, `unknown command "bogus"`) || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("expected unknown command + Usage on stderr, got: %q", stderr)
	}
}

func TestAlphaRound5_DoctorAndOverlayRedactPlaintextSecret(t *testing.T) {
	bin := buildTestCLI(t)
	work := t.TempDir()
	appDir := filepath.Join(work, "secret-doctor")

	if out, code := runCLI(t, bin, work, nil, "new", "secret_doctor", appDir); code != 0 {
		t.Fatalf("wayfoundry new failed (code=%d): %s", code, out)
	}

	const rawToken = "sk-live-SUPERSECRETVALUE999"
	const rawDSN = "postgres://admin:TopSecretPass123@db.internal:5432/wf"

	appCfgPath := filepath.Join(appDir, "config", "application.yaml")
	origCfgRaw, err := os.ReadFile(appCfgPath)
	if err != nil {
		t.Fatalf("read config/application.yaml: %v", err)
	}

	// 1. Plaintext model_providers credential in config/application.yaml must never leak via doctor stdout JSON or stderr.
	badAppCfg := string(origCfgRaw) + "\nmodel_providers:\n  openai:\n    driver: openai\n    credential: " + rawToken + "\n"
	if err := os.WriteFile(appCfgPath, []byte(badAppCfg), 0o644); err != nil {
		t.Fatalf("write bad config/application.yaml: %v", err)
	}
	stdout, stderr, code := runCLISplit(t, bin, appDir, nil, "doctor", "--repo", appDir)
	if code != 2 {
		t.Fatalf("expected doctor exit 2 on plaintext credential, got %d (stdout=%s stderr=%s)", code, stdout, stderr)
	}
	if strings.Contains(stdout, rawToken) || strings.Contains(stderr, rawToken) {
		t.Fatalf("SECURITY VIOLATION: raw secret leaked in doctor output (stdout=%s stderr=%s)", stdout, stderr)
	}
	if !strings.Contains(stdout, "WF-CONFIG-004") {
		t.Fatalf("expected WF-CONFIG-004 in doctor stdout JSON, got: %s", stdout)
	}

	// 2. Restore application.yaml and place plaintext L3 dsn_secret in config/environments/staging.yaml.
	if err := os.WriteFile(appCfgPath, origCfgRaw, 0o644); err != nil {
		t.Fatalf("restore config/application.yaml: %v", err)
	}
	envDir := filepath.Join(appDir, "config", "environments")
	if err := os.MkdirAll(envDir, 0o755); err != nil {
		t.Fatalf("mkdir config/environments: %v", err)
	}
	badEnvCfg := "durability: L3\nstorage:\n  metadata:\n    kind: postgres\n    dsn_secret: " + rawDSN + "\n  artifacts:\n    kind: local_dir\n    root: var/wayfoundry/artifacts\n"
	if err := os.WriteFile(filepath.Join(envDir, "staging.yaml"), []byte(badEnvCfg), 0o644); err != nil {
		t.Fatalf("write config/environments/staging.yaml: %v", err)
	}
	stdout, stderr, code = runCLISplit(t, bin, appDir, nil, "doctor", "--repo", appDir, "--environment", "staging")
	if code != 2 {
		t.Fatalf("expected doctor exit 2 on plaintext dsn_secret, got %d (stdout=%s stderr=%s)", code, stdout, stderr)
	}
	if strings.Contains(stdout, rawDSN) || strings.Contains(stderr, rawDSN) || strings.Contains(stdout, "TopSecretPass123") || strings.Contains(stderr, "TopSecretPass123") {
		t.Fatalf("SECURITY VIOLATION: raw DSN password leaked in doctor output (stdout=%s stderr=%s)", stdout, stderr)
	}
}
