package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/dustinnoe/wayfoundry/wayfoundry-ui/internal/source"
	"github.com/dustinnoe/wayfoundry/wayfoundry-ui/web"
)

func TestServerEndpointsDemoMode(t *testing.T) {
	h := New(source.NewDemoSource(), "0.1.0-test")

	for _, tc := range []struct {
		path        string
		contentType string
	}{
		{"/", "text/html"},
		{"/viewer.css", "text/css"},
		{"/viewer.js", "javascript"},
		{"/api/v1/health", "application/json"},
		{"/api/v1/info", "application/json"},
		{"/api/v1/runs", "application/json"},
		{"/api/v1/manifest", "application/json"},
		{"/api/v1/events", "application/json"},
		{"/api/v1/run-projection", "application/json"},
		{"/api/v1/approvals", "application/json"},
		{"/api/v1/operations", "application/json"},
		{"/api/v1/tool-outcomes", "application/json"},
		{"/api/v1/failure", "application/json"},
		{"/api/v1/fs/browse", "application/json"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d (%s)", tc.path, rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, tc.contentType) {
			t.Fatalf("GET %s: expected Content-Type containing %q, got %q", tc.path, tc.contentType, ct)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("GET %s: missing Content-Security-Policy header", tc.path)
		}
		if strings.HasPrefix(tc.path, "/api/v1/") && !json.Valid(rec.Body.Bytes()) {
			t.Fatalf("GET %s: body is not valid JSON", tc.path)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/info", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var info InfoResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatalf("decode info: %v", err)
	}
	if info.UIVersion != "0.1.0-test" || info.ContractVersion != source.ContractVersion || info.SourceMode != "demo" {
		t.Fatalf("unexpected info payload: %+v", info)
	}
}

func TestServerRejectsWriteMethods(t *testing.T) {
	h := New(source.NewDemoSource(), "0.1.0-test")
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		for _, ep := range []string{"/api/v1/manifest", "/api/v1/approvals", "/api/v1/operations", "/api/v1/tool-outcomes"} {
			req := httptest.NewRequest(method, ep, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s: expected 405, got %d", method, ep, rec.Code)
			}
		}
	}
}

func TestServerRuntimeSwitchBetweenSQLiteDatabases(t *testing.T) {
	dir1 := makeMinimalSQLiteApp(t, t.TempDir(), "app1", "run-one")
	dir2 := makeMinimalSQLiteApp(t, t.TempDir(), "app2", "run-two")

	mgr := source.NewManager(source.NewDemoSource())
	defer func() { _ = mgr.Close() }()
	h := NewWithManager(mgr, "0.1.0-test")

	// Switch to SQLite DB 1.
	body1, _ := json.Marshal(map[string]string{"mode": "directory", "path": dir1})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/source", bytes.NewReader(body1)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/source (dir1): expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var info InfoResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &info)
	if info.SourceMode != "sqlite" || info.ActiveRunID != "run-one" {
		t.Fatalf("unexpected info after dir1 switch: %+v", info)
	}

	// Switch to SQLite DB 2.
	body2, _ := json.Marshal(map[string]string{"mode": "directory", "path": dir2})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/source", bytes.NewReader(body2)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/source (dir2): expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &info)
	if info.SourceMode != "sqlite" || info.ActiveRunID != "run-two" || len(info.RecentSources) != 2 {
		t.Fatalf("unexpected info after dir2 switch: %+v", info)
	}

	// Switch back to demo.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/source", strings.NewReader(`{"mode":"demo"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/source (demo): expected 200, got %d", rec.Code)
	}
}

func makeMinimalSQLiteApp(t *testing.T, rootDir, appID, runID string) string {
	t.Helper()
	genDir := filepath.Join(rootDir, "internal", "wayfoundrygen")
	varDir := filepath.Join(rootDir, "var", "wayfoundry")
	_ = os.MkdirAll(genDir, 0o755)
	_ = os.MkdirAll(varDir, 0o755)
	_ = os.WriteFile(filepath.Join(genDir, "manifest.gen.json"), []byte(`{"schema_version":"0.1.0-draft","application_id":"`+appID+`","definition_digest":"sha256:123"}`), 0o644)

	db, err := sql.Open("sqlite", filepath.Join(varDir, "runtime.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
CREATE TABLE store_meta (key TEXT PRIMARY KEY, value INTEGER NOT NULL);
CREATE TABLE runs (run_id TEXT PRIMARY KEY, workflow_id TEXT NOT NULL, status TEXT NOT NULL, created_at TEXT NOT NULL, owner_epoch INTEGER NOT NULL, last_sequence INTEGER NOT NULL, last_event_id TEXT NOT NULL, payload_json BLOB NOT NULL);
CREATE TABLE events (run_id TEXT NOT NULL, sequence INTEGER NOT NULL, event_id TEXT NOT NULL UNIQUE, type TEXT NOT NULL, payload_json BLOB NOT NULL, PRIMARY KEY (run_id, sequence));
CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, run_id TEXT NOT NULL, status TEXT NOT NULL, binding_digest TEXT NOT NULL, payload_json BLOB NOT NULL);
CREATE TABLE tool_outcomes (outcome_id TEXT PRIMARY KEY, run_id TEXT NOT NULL, operation_id TEXT NOT NULL, payload_json BLOB NOT NULL);
CREATE TABLE artifacts (artifact_id TEXT NOT NULL, version INTEGER NOT NULL, run_id TEXT NOT NULL, digest TEXT NOT NULL, size_bytes INTEGER NOT NULL, private_locator TEXT NOT NULL, meta_json BLOB NOT NULL, PRIMARY KEY (artifact_id, version));
INSERT INTO store_meta VALUES('schema_version', 1);
`)
	if err != nil {
		t.Fatal(err)
	}
	runJSON := `{"workflow_id":"wf-1","run_id":"` + runID + `","definition_digest":"sha256:123","status":"running","attempt_number":1,"attempt_id":"att-1","created_at":"2026-01-01T00:00:00Z"}`
	if _, err := db.Exec(`INSERT INTO runs VALUES(?, 'wf-1', 'running', '2026-01-01T00:00:00Z', 1, 1, 'e1', ?)`, runID, []byte(runJSON)); err != nil {
		t.Fatal(err)
	}
	evJSON := `{"schema_version":"0.1.0-draft","event_id":"e1","run_id":"` + runID + `","sequence":1,"occurred_at":"2026-01-01T00:00:00Z","type":"run.created","subject":{"kind":"run","id":"` + runID + `"},"execution":{"attempt":1},"data":{"workflow_id":"wf-1","status":"queued","definition_digest":"sha256:123"},"causation_event_id":null,"correlation_id":null,"redaction":{"classification":"internal","redacted_fields":[]}}`
	if _, err := db.Exec(`INSERT INTO events VALUES(?, 1, 'e1', 'run.created', ?)`, runID, []byte(evJSON)); err != nil {
		t.Fatal(err)
	}
	return rootDir
}

func TestServerOptionalFailureNotFound(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"manifest.json":       `{"schema_version":"0.1.0-draft"}`,
		"events.json":         `[]`,
		"run-projection.json": `{"schema_version":"0.1.0-draft"}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src, err := source.NewBundleSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := New(src, "0.1.0-test")
	req := httptest.NewRequest(http.MethodGet, "/api/v1/failure", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when failure.json absent, got %d", rec.Code)
	}
}

func TestEmbeddedWebAssetsAreStrictlyOffline(t *testing.T) {
	remoteRef := regexp.MustCompile(`(?i)(?:src|href)\s*=\s*["']https?://|(?:fetch|import)\s*\(\s*["']https?://|url\(\s*["']?https?://`)
	entries, err := fs.ReadDir(web.Assets, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("expected embedded web assets")
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		bytes, err := fs.ReadFile(web.Assets, entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if remoteRef.Match(bytes) {
			t.Fatalf("embedded asset %s contains forbidden remote http(s):// runtime reference", entry.Name())
		}
	}
}
