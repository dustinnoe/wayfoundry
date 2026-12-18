package source

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestDemoSource(t *testing.T) {
	src := NewDemoSource()
	defer func() { _ = src.Close() }()

	info := src.Info()
	if info.Mode != "demo" {
		t.Fatalf("expected mode demo, got %q", info.Mode)
	}
	if info.ContractVersion != ContractVersion {
		t.Fatalf("expected contract %q, got %q", ContractVersion, info.ContractVersion)
	}
	if !info.HasFailure {
		t.Fatalf("expected embedded demo to include failure fixture")
	}
	if len(info.Runs) != 1 {
		t.Fatalf("expected 1 demo run, got %d", len(info.Runs))
	}

	for name, fn := range map[string]func() ([]byte, error){
		"manifest":       src.Manifest,
		"events":         func() ([]byte, error) { return src.Events("") },
		"run-projection": func() ([]byte, error) { return src.RunProjection("") },
		"approvals":      func() ([]byte, error) { return src.Approvals("") },
		"operations":     func() ([]byte, error) { return src.Operations("") },
		"tool-outcomes":  func() ([]byte, error) { return src.ToolOutcomes("") },
	} {
		data, err := fn()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !json.Valid(data) {
			t.Fatalf("%s: returned invalid JSON", name)
		}
	}

	failBytes, ok, err := src.Failure()
	if err != nil || !ok || !json.Valid(failBytes) {
		t.Fatalf("expected valid embedded failure.json, got ok=%v err=%v", ok, err)
	}
}

func TestBundleSourceValidAndOptionalFailure(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"manifest.json":       `{"schema_version":"0.1.0-alpha"}`,
		"events.json":         `[]`,
		"run-projection.json": `{"schema_version":"0.1.0-alpha","run_id":"r1","workflow_id":"w1","status":"succeeded","created_at":"2026-01-01T00:00:00Z","observed_through_sequence":1,"graph_instances":[]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	src, err := NewBundleSource(dir)
	if err != nil {
		t.Fatalf("NewBundleSource without failure.json: %v", err)
	}
	if src.Info().HasFailure {
		t.Fatalf("expected HasFailure=false when failure.json is absent")
	}
	if _, ok, err := src.Failure(); err != nil || ok {
		t.Fatalf("expected absent failure, got ok=%v err=%v", ok, err)
	}
	// Optional governance files default to empty JSON array for backward compatibility.
	for name, fn := range map[string]func(string) ([]byte, error){
		"approvals":     src.Approvals,
		"operations":    src.Operations,
		"tool-outcomes": src.ToolOutcomes,
	} {
		data, err := fn("")
		if err != nil || string(data) != "[]" {
			t.Fatalf("expected [] when %s absent, got %q err=%v", name, string(data), err)
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "failure.json"), []byte(`{"kind":"dependency"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	srcWithFailure, err := NewBundleSource(dir)
	if err != nil {
		t.Fatalf("NewBundleSource with failure.json: %v", err)
	}
	if !srcWithFailure.Info().HasFailure {
		t.Fatalf("expected HasFailure=true when failure.json exists")
	}
	if data, ok, err := srcWithFailure.Failure(); err != nil || !ok || !json.Valid(data) {
		t.Fatalf("expected valid failure.json, got ok=%v err=%v", ok, err)
	}
}

func TestBundleSourceErrors(t *testing.T) {
	if _, err := NewBundleSource(filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Fatalf("expected error for missing directory")
	}

	dir := t.TempDir()
	if _, err := NewBundleSource(dir); err == nil {
		t.Fatalf("expected error when required bundle files are missing")
	}

	for name, body := range map[string]string{
		"manifest.json":       `{not json`,
		"events.json":         `[]`,
		"run-projection.json": `{}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := NewBundleSource(dir); err == nil {
		t.Fatalf("expected error for invalid JSON in manifest.json")
	}
}

func createTestSQLiteApp(t *testing.T, rootDir, appID, runID, status string) string {
	t.Helper()
	genDir := filepath.Join(rootDir, "internal", "wayfoundrygen")
	varDir := filepath.Join(rootDir, "var", "wayfoundry")
	if err := os.MkdirAll(genDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(varDir, 0o755); err != nil {
		t.Fatal(err)
	}

	manifestJSON := `{"schema_version":"0.1.0-alpha","application_id":"` + appID + `","definition_digest":"sha256:abc"}`
	if err := os.WriteFile(filepath.Join(genDir, "manifest.gen.json"), []byte(manifestJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(varDir, "runtime.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ddl := `
CREATE TABLE store_meta (key TEXT PRIMARY KEY, value INTEGER NOT NULL);
CREATE TABLE runs (run_id TEXT PRIMARY KEY, workflow_id TEXT NOT NULL, status TEXT NOT NULL, created_at TEXT NOT NULL, owner_epoch INTEGER NOT NULL, last_sequence INTEGER NOT NULL, last_event_id TEXT NOT NULL, payload_json BLOB NOT NULL);
CREATE TABLE events (run_id TEXT NOT NULL, sequence INTEGER NOT NULL, event_id TEXT NOT NULL UNIQUE, type TEXT NOT NULL, payload_json BLOB NOT NULL, PRIMARY KEY (run_id, sequence));
CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, run_id TEXT NOT NULL, status TEXT NOT NULL, binding_digest TEXT NOT NULL, payload_json BLOB NOT NULL);
CREATE TABLE operations (operation_id TEXT PRIMARY KEY, run_id TEXT NOT NULL, status TEXT NOT NULL, payload_json BLOB NOT NULL);
CREATE TABLE tool_outcomes (outcome_id TEXT PRIMARY KEY, run_id TEXT NOT NULL, operation_id TEXT NOT NULL, payload_json BLOB NOT NULL);
CREATE TABLE artifacts (artifact_id TEXT NOT NULL, version INTEGER NOT NULL, run_id TEXT NOT NULL, digest TEXT NOT NULL, size_bytes INTEGER NOT NULL, private_locator TEXT NOT NULL, meta_json BLOB NOT NULL, PRIMARY KEY (artifact_id, version));
`
	if _, err := db.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO store_meta(key, value) VALUES('schema_version', 1)`); err != nil {
		t.Fatal(err)
	}

	runPayload := `{"workflow_id":"wf-1","run_id":"` + runID + `","graph_id":"` + appID + `/task/demo/v1","definition_digest":"sha256:abc","status":"` + status + `","attempt_number":1,"attempt_id":"att-1","created_at":"2026-01-01T00:00:00Z","started_at":"2026-01-01T00:00:01Z"}`
	if _, err := db.Exec(`INSERT INTO runs VALUES(?, 'wf-1', ?, '2026-01-01T00:00:00Z', 1, 2, 'ev-2', ?)`, runID, status, []byte(runPayload)); err != nil {
		t.Fatal(err)
	}
	ev1 := `{"schema_version":"0.1.0-alpha","event_id":"ev-1","run_id":"` + runID + `","sequence":1,"occurred_at":"2026-01-01T00:00:00Z","type":"run.created","subject":{"kind":"run","id":"` + runID + `"},"execution":{"attempt":1},"data":{"workflow_id":"wf-1","status":"queued","definition_digest":"sha256:abc"},"causation_event_id":null,"correlation_id":null,"redaction":{"classification":"internal","redacted_fields":[]}}`
	ev2 := `{"schema_version":"0.1.0-alpha","event_id":"ev-2","run_id":"` + runID + `","sequence":2,"occurred_at":"2026-01-01T00:00:01Z","type":"run.started","subject":{"kind":"run","id":"` + runID + `"},"execution":{"attempt":1},"data":{"attempt_id":"att-1","status":"running"},"causation_event_id":"ev-1","correlation_id":null,"redaction":{"classification":"internal","redacted_fields":[]}}`
	if _, err := db.Exec(`INSERT INTO events VALUES(?, 1, 'ev-1', 'run.created', ?)`, runID, []byte(ev1)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO events VALUES(?, 2, 'ev-2', 'run.started', ?)`, runID, []byte(ev2)); err != nil {
		t.Fatal(err)
	}
	apJSON := `{"approval_id":"ap-1","run_id":"` + runID + `","status":"pending","binding_digest":"sha256:bind1"}`
	if _, err := db.Exec(`INSERT INTO approvals VALUES('ap-1', ?, 'pending', 'sha256:bind1', ?)`, runID, []byte(apJSON)); err != nil {
		t.Fatal(err)
	}
	opJSON := `{"operation_id":"op-1","run_id":"` + runID + `","tool_id":"demo/tool/t/v1","status":"waiting_approval"}`
	if _, err := db.Exec(`INSERT INTO operations VALUES('op-1', ?, 'waiting_approval', ?)`, runID, []byte(opJSON)); err != nil {
		t.Fatal(err)
	}
	outJSON := `{"outcome_id":"out-1","operation_id":"op-1","run_id":"` + runID + `","status":"ok"}`
	if _, err := db.Exec(`INSERT INTO tool_outcomes VALUES('out-1', ?, 'op-1', ?)`, runID, []byte(outJSON)); err != nil {
		t.Fatal(err)
	}
	return dbPath
}

func TestOpenPathAndRuntimeSwitching(t *testing.T) {
	parent := t.TempDir()
	app1 := filepath.Join(parent, "app-alpha")
	app2 := filepath.Join(parent, "app-beta")
	db1 := createTestSQLiteApp(t, app1, "alpha", "run-alpha-1", "running")
	_ = createTestSQLiteApp(t, app2, "beta", "run-beta-1", "succeeded")

	// Open via app root, var/wayfoundry dir, and direct .db file.
	for _, candidate := range []string{app1, filepath.Join(app1, "var", "wayfoundry"), db1} {
		src, err := OpenPath(candidate, "")
		if err != nil {
			t.Fatalf("OpenPath(%q): %v", candidate, err)
		}
		info := src.Info()
		if info.Mode != "sqlite" || len(info.Runs) != 1 || info.Runs[0].RunID != "run-alpha-1" {
			t.Fatalf("unexpected info for %q: %+v", candidate, info)
		}
		projBytes, err := src.RunProjection("")
		if err != nil || !json.Valid(projBytes) {
			t.Fatalf("RunProjection(%q): err=%v", candidate, err)
		}
		for name, fn := range map[string]func(string) ([]byte, error){
			"approvals":     src.Approvals,
			"operations":    src.Operations,
			"tool-outcomes": src.ToolOutcomes,
		} {
			b, err := fn("")
			if err != nil || !json.Valid(b) {
				t.Fatalf("%s(%q): err=%v", name, candidate, err)
			}
			var arr []map[string]any
			if err := json.Unmarshal(b, &arr); err != nil || len(arr) != 1 {
				t.Fatalf("%s(%q): expected 1 item, got %s err=%v", name, candidate, string(b), err)
			}
		}
		if err := src.Close(); err != nil {
			t.Fatalf("Close(%q): %v", candidate, err)
		}
	}

	// BrowseDirectory detects both SQLite apps inside parent.
	browse, err := BrowseDirectory(parent)
	if err != nil {
		t.Fatalf("BrowseDirectory: %v", err)
	}
	if len(browse.Entries) != 2 {
		t.Fatalf("expected 2 subdirectories, got %d", len(browse.Entries))
	}
	for _, e := range browse.Entries {
		if e.Detected == nil || e.Detected.Kind != "sqlite" {
			t.Fatalf("expected sqlite detection for %q, got %+v", e.Name, e.Detected)
		}
	}

	// Manager runtime switching: demo -> app1 -> app2 -> demo.
	mgr := NewManager(NewDemoSource())
	defer func() { _ = mgr.Close() }()

	info1, err := mgr.SwitchToPath(app1, "")
	if err != nil || info1.Mode != "sqlite" || info1.ActiveRunID != "run-alpha-1" {
		t.Fatalf("switch to app1 failed: info=%+v err=%v", info1, err)
	}
	info2, err := mgr.SwitchToPath(app2, "")
	if err != nil || info2.Mode != "sqlite" || info2.ActiveRunID != "run-beta-1" {
		t.Fatalf("switch to app2 failed: info=%+v err=%v", info2, err)
	}
	if len(info2.RecentSources) != 2 {
		t.Fatalf("expected 2 recent sources, got %d", len(info2.RecentSources))
	}
	demoInfo, err := mgr.SwitchToDemo()
	if err != nil || demoInfo.Mode != "demo" {
		t.Fatalf("switch back to demo failed: info=%+v err=%v", demoInfo, err)
	}
}

func TestBundleSourceArchivesZipAndTarGz(t *testing.T) {
	files := map[string]string{
		"manifest.json":       `{"schema_version":"0.1.0-alpha"}`,
		"events.json":         `[]`,
		"run-projection.json": `{"schema_version":"0.1.0-alpha","run_id":"r-arch","workflow_id":"w1","status":"succeeded","created_at":"2026-01-01T00:00:00Z","observed_through_sequence":1,"graph_instances":[]}`,
		"approvals.json":      `[{"approval_id":"ap-arch","status":"approved"}]`,
		"operations.json":     `[{"operation_id":"op-arch","status":"succeeded"}]`,
		"tool-outcomes.json":  `[{"outcome_id":"out-arch","status":"ok"}]`,
	}

	dir := t.TempDir()
	zipPath := filepath.Join(dir, "export.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = zf.Close()

	tarPath := filepath.Join(dir, "export.tar.gz")
	tf, err := os.Create(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(tf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: "nested/" + name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	_ = tf.Close()

	for _, archivePath := range []string{zipPath, tarPath} {
		src, err := OpenPath(archivePath, "")
		if err != nil {
			t.Fatalf("OpenPath(%q): %v", archivePath, err)
		}
		if src.Info().Mode != "bundle" || len(src.Info().Runs) != 1 || src.Info().Runs[0].RunID != "r-arch" {
			t.Fatalf("unexpected info for %q: %+v", archivePath, src.Info())
		}
		if apps, err := src.Approvals(""); err != nil || string(apps) != files["approvals.json"] {
			t.Fatalf("approvals(%q): got %q err=%v", archivePath, string(apps), err)
		}
		if ops, err := src.Operations(""); err != nil || string(ops) != files["operations.json"] {
			t.Fatalf("operations(%q): got %q err=%v", archivePath, string(ops), err)
		}
		if outs, err := src.ToolOutcomes(""); err != nil || string(outs) != files["tool-outcomes.json"] {
			t.Fatalf("tool-outcomes(%q): got %q err=%v", archivePath, string(outs), err)
		}
		_ = src.Close()
	}
}

func TestBundleSourceFromArchiveBytesAndFiles(t *testing.T) {
	files := map[string]string{
		"manifest.json":       `{"schema_version":"0.1.0-alpha"}`,
		"events.json":         `[]`,
		"run-projection.json": `{"schema_version":"0.1.0-alpha","run_id":"r-upload","workflow_id":"w1","status":"succeeded","created_at":"2026-01-01T00:00:00Z","observed_through_sequence":1,"graph_instances":[]}`,
		"approvals.json":      `[{"approval_id":"ap-up","status":"approved"}]`,
		"operations.json":     `[{"operation_id":"op-up","status":"succeeded"}]`,
		"tool-outcomes.json":  `[{"outcome_id":"out-up","status":"ok"}]`,
		"failure.json":        `{"kind":"dependency"}`,
	}

	// Build zip bytes with __MACOSX junk and two-level nested bundle entries.
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	if w, err := zw.Create("__MACOSX/manifest.json"); err == nil {
		_, _ = w.Write([]byte("{not valid json"))
	}
	for name, body := range files {
		w, err := zw.Create("export/run-1/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	// Build tar.gz bytes.
	var tarBuf bytes.Buffer
	gz := gzip.NewWriter(&tarBuf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	_ = tw.Close()
	_ = gz.Close()

	// Test zip by extension, zip by magic-byte sniffing, and tar.gz by magic-byte sniffing.
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"downloaded.zip", zipBuf.Bytes()},
		{"bundle-no-ext", zipBuf.Bytes()},
		{"bundle-gzip-no-ext", tarBuf.Bytes()},
	} {
		src, err := NewBundleSourceFromArchiveBytes(tc.name, tc.data)
		if err != nil {
			t.Fatalf("NewBundleSourceFromArchiveBytes(%q): %v", tc.name, err)
		}
		info := src.Info()
		if info.Mode != "bundle" || info.Name != tc.name || info.Path != "" || info.ManifestPath != "" {
			t.Fatalf("unexpected in-memory bundle info for %q: %+v", tc.name, info)
		}
		if !info.HasFailure || len(info.Runs) != 1 || info.Runs[0].RunID != "r-upload" {
			t.Fatalf("unexpected runs/failure for %q: %+v", tc.name, info)
		}
	}

	// Test raw file map + Manager.SwitchToBundle (must not pollute path-based RecentSources).
	rawMap := make(map[string][]byte, len(files))
	for k, v := range files {
		rawMap[k] = []byte(v)
	}
	src, err := NewBundleSourceFromFiles("dropped-folder", rawMap)
	if err != nil {
		t.Fatalf("NewBundleSourceFromFiles: %v", err)
	}
	mgr := NewManager(NewDemoSource())
	defer func() { _ = mgr.Close() }()
	mgrInfo := mgr.SwitchToBundle(src)
	if mgrInfo.Mode != "bundle" || mgrInfo.Name != "dropped-folder" || mgrInfo.ActiveRunID != "r-upload" {
		t.Fatalf("unexpected manager info after SwitchToBundle: %+v", mgrInfo)
	}
	if len(mgrInfo.RecentSources) != 0 {
		t.Fatalf("expected in-memory uploaded bundle not to be recorded in path-based RecentSources, got %+v", mgrInfo.RecentSources)
	}

	// Error cases.
	if _, err := NewBundleSourceFromArchiveBytes("bad.txt", []byte("plain text")); err == nil {
		t.Fatalf("expected error for unsupported archive bytes")
	}
	if _, err := NewBundleSourceFromFiles("incomplete", map[string][]byte{"manifest.json": []byte(`{}`)}); err == nil {
		t.Fatalf("expected error when required files are missing")
	}
}
