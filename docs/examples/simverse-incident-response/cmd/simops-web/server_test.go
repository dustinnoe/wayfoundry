package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"example.com/simverse-incident-response/internal/simclient"
	"example.com/simverse-incident-response/internal/wayfoundrygen"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
)

func copyConfigForWebTest(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	repoRoot := filepath.Join("..", "..")
	srcConfig := filepath.Join(repoRoot, "config")
	dstConfig := filepath.Join(tmp, "config")
	err := filepath.WalkDir(srcConfig, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcConfig, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstConfig, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy config: %v", err)
	}
	return tmp
}

func newTestWebServer(t *testing.T, opts ...func(*runtime.OpenOptions)) (*webServer, http.Handler) {
	t.Helper()
	tmp := copyConfigForWebTest(t)
	hub := newEventHub()
	srv := newServer(serverConfig{
		RepoDir:     tmp,
		Environment: "development",
		LLMLabel:    "mock / test",
		MockLLM:     true,
		Hub:         hub,
	})
	wrapped := &observingProvider{
		inner:    deterministicDemoProvider{},
		llmLabel: "mock / test",
		onTrace:  srv.recordLLMTrace,
	}
	reg, err := wayfoundrygen.Registry(wayfoundrygen.Adapters{}, wayfoundrygen.Providers{
		AnalystLlm: wrapped,
	})
	if err != nil {
		t.Fatalf("build registry: %v", err)
	}
	openOpts := runtime.OpenOptions{
		RepoRoot:        tmp,
		Environment:     "development",
		Durability:      "L2",
		Registry:        reg,
		ContractSchemas: wayfoundrygen.ContractSchemas,
		PromptTemplates: wayfoundrygen.PromptTemplates,
	}
	for _, fn := range opts {
		fn(&openOpts)
	}
	rt, err := runtime.Open(openOpts)
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	t.Cleanup(func() { _ = rt.Shutdown(context.Background()) })
	t.Cleanup(srv.Close) // LIFO: stop background tailers before closing SQLite runtime!
	srv.attachRuntime(rt)
	return srv, srv.routes()
}

func TestWebServer_EmbeddedAssetsAndInfo(t *testing.T) {
	_, handler := newTestWebServer(t)

	for _, check := range []struct {
		path    string
		snippet string
	}{
		{"/", "WayFoundry"},
		{"/styles.css", "--bg:"},
		{"/app.js", "EventSource"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, check.path, nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d", check.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), check.snippet) {
			t.Fatalf("GET %s: expected body to contain %q", check.path, check.snippet)
		}
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/info", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/info: expected 200, got %d", rec.Code)
	}
	var info map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatalf("decode /api/info: %v", err)
	}
	if int(info["graphs"].(float64)) != 5 || int(info["tools"].(float64)) != 13 {
		t.Fatalf("unexpected manifest counts in /api/info: %+v", info)
	}
}

func TestWebServer_GraphNodeIDsMatchManifest(t *testing.T) {
	var manifest struct {
		Graphs []struct {
			Nodes []struct {
				NodeID string `json:"node_id"`
			} `json:"nodes"`
		} `json:"graphs"`
	}
	if err := json.Unmarshal(wayfoundrygen.ManifestJSON, &manifest); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	manifestNodes := map[string]bool{}
	for _, g := range manifest.Graphs {
		for _, n := range g.Nodes {
			if idx := strings.LastIndex(n.NodeID, "#"); idx >= 0 {
				manifestNodes[n.NodeID[idx+1:]] = true
			}
		}
	}

	appJSBytes, err := fs.ReadFile(embeddedWebFS, "web/app.js")
	if err != nil {
		t.Fatalf("read embedded app.js: %v", err)
	}
	src := string(appJSBytes)
	start := strings.Index(src, "const NODES = {")
	if start < 0 {
		t.Fatalf("NODES block not found in app.js")
	}
	end := strings.Index(src[start:], "\n  };")
	if end < 0 {
		t.Fatalf("end of NODES block not found in app.js")
	}
	block := src[start : start+end]

	lineRe := regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9_]+):\s*\{(.*)$`)
	aliasRe := regexp.MustCompile(`aliasNode:\s*"([^"]+)"`)
	matches := lineRe.FindAllStringSubmatch(block, -1)
	if len(matches) == 0 {
		t.Fatalf("no node entries parsed from NODES block in app.js")
	}
	for _, m := range matches {
		nodeKey := m[1]
		body := m[2]
		if am := aliasRe.FindStringSubmatch(body); len(am) == 2 {
			nodeKey = am[1]
		}
		if !manifestNodes[nodeKey] {
			t.Errorf("app.js NODES entry %q (resolved=%q) does not exist in compiled manifest", m[1], nodeKey)
		}
	}
}

func TestWebServer_FindPreferredBaselineSnapshot(t *testing.T) {
	cases := []struct {
		name      string
		snapshots []string
		wantSnap  string
		wantFound bool
	}{
		{
			name:      "prefers default over dirty simops-web-baseline",
			snapshots: []string{"simops-web-baseline", "baseline", "default"},
			wantSnap:  "default",
			wantFound: true,
		},
		{
			name:      "falls back to baseline when default absent",
			snapshots: []string{"simops-web-baseline", "baseline"},
			wantSnap:  "baseline",
			wantFound: true,
		},
		{
			name:      "uses existing simops-web-baseline when others absent",
			snapshots: []string{"simops-web-baseline"},
			wantSnap:  "simops-web-baseline",
			wantFound: true,
		},
		{
			name:      "reports not found when no baseline snapshots exist",
			snapshots: []string{"other"},
			wantSnap:  "simops-web-baseline",
			wantFound: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/_admin/snapshot" {
					http.NotFound(w, r)
					return
				}
				items := make([]simclient.SnapshotInfo, 0, len(tc.snapshots))
				for _, s := range tc.snapshots {
					items = append(items, simclient.SnapshotInfo{Name: s})
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"snapshots": items})
			}))
			defer ts.Close()

			cli := simclient.New(simclient.Config{AdminBaseURL: ts.URL}).Silent()
			gotSnap, gotFound := findPreferredBaselineSnapshot(context.Background(), cli)
			if gotSnap != tc.wantSnap || gotFound != tc.wantFound {
				t.Fatalf("findPreferredBaselineSnapshot() = (%q, %v), want (%q, %v)", gotSnap, gotFound, tc.wantSnap, tc.wantFound)
			}
		})
	}
}

func TestWebServer_LiveRunApprovalAndSelfApprovalDenied(t *testing.T) {
	cli := simclient.Default().Silent()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if h, err := cli.AdminHealth(ctx); err != nil || h.Status != "ok" {
		t.Skipf("live Simverse not reachable: err=%v", err)
	}
	if err := cli.AdminSnapshot(ctx, "wf-web-test"); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	t.Cleanup(func() {
		c, cancelCleanup := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancelCleanup()
		_ = cli.AdminClearFaults(c)
		_ = cli.AdminRollback(c, "wf-web-test")
	})

	srv, handler := newTestWebServer(t)
	simclient.SetTraceSink(srv.recordWireTrace)
	t.Cleanup(func() { simclient.SetTraceSink(nil) })

	// 1. Check live Simverse state endpoint.
	recSim := httptest.NewRecorder()
	handler.ServeHTTP(recSim, httptest.NewRequest(http.MethodGet, "/api/simverse/state", nil))
	if recSim.Code != http.StatusOK {
		t.Fatalf("GET /api/simverse/state: %d", recSim.Code)
	}
	var simState map[string]any
	_ = json.Unmarshal(recSim.Body.Bytes(), &simState)
	if simState["reachable"] != true {
		t.Fatalf("expected simverse reachable=true, got %+v", simState)
	}

	// 2. Start SEC-102 run via HTTP API.
	startReq := httptest.NewRequest(http.MethodPost, "/api/runs", bytes.NewBufferString(`{"scenario":"sec-102"}`))
	recStart := httptest.NewRecorder()
	handler.ServeHTTP(recStart, startReq)
	if recStart.Code != http.StatusAccepted {
		t.Fatalf("POST /api/runs: expected 202, got %d (%s)", recStart.Code, recStart.Body.String())
	}
	var startResp struct {
		RunID string `json:"run_id"`
	}
	_ = json.Unmarshal(recStart.Body.Bytes(), &startResp)

	// Wait until run pauses at workflow approval gate.
	var pending []map[string]any
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		recGet := httptest.NewRecorder()
		handler.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/api/runs/"+startResp.RunID, nil))
		var detail struct {
			Run              struct{ Status string `json:"status"` } `json:"run"`
			PendingApprovals []map[string]any                        `json:"pending_approvals"`
			Traces           []consoleTrace                          `json:"traces"`
		}
		_ = json.Unmarshal(recGet.Body.Bytes(), &detail)
		if detail.Run.Status == "waiting_approval" && len(detail.PendingApprovals) == 1 {
			pending = detail.PendingApprovals
			if len(detail.Traces) == 0 {
				t.Fatalf("expected live wire/LLM traces to be captured")
			}
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(pending) != 1 {
		t.Fatalf("timed out waiting for workflow approval gate")
	}

	// 3. Approve workflow gate as bob-ic (approver) -> reaches Collection (2 token destroy approvals).
	wfID := pending[0]["approval_id"].(string)
	wfDigest := pending[0]["binding_digest"].(string)
	decBody, _ := json.Marshal(map[string]any{
		"approve":         true,
		"binding_digest":  wfDigest,
		"principal_id":    "bob-ic",
		"principal_class": "approver",
		"reason":          "web test approve workflow gate",
		"wait":            true,
	})
	recDec := httptest.NewRecorder()
	handler.ServeHTTP(recDec, httptest.NewRequest(http.MethodPost, "/api/approvals/"+wfID+"/decide", bytes.NewReader(decBody)))
	if recDec.Code != http.StatusOK {
		t.Fatalf("approve workflow gate failed: %d %s", recDec.Code, recDec.Body.String())
	}
	var decResp struct {
		PendingApprovals []map[string]any `json:"pending_approvals"`
	}
	_ = json.Unmarshal(recDec.Body.Bytes(), &decResp)
	if len(decResp.PendingApprovals) != 2 {
		t.Fatalf("expected 2 concurrent pending token approvals, got %d", len(decResp.PendingApprovals))
	}

	// 4. Demo fail-closed self_approval=false: operator alice-soc attempting to approve destroy tool MUST get 403!
	tokID := decResp.PendingApprovals[0]["approval_id"].(string)
	tokDigest := decResp.PendingApprovals[0]["binding_digest"].(string)
	selfBody, _ := json.Marshal(map[string]any{
		"approve":         true,
		"binding_digest":  tokDigest,
		"principal_id":    "alice-soc",
		"principal_class": "operator",
		"reason":          "operator attempting self approval",
	})
	recSelf := httptest.NewRecorder()
	handler.ServeHTTP(recSelf, httptest.NewRequest(http.MethodPost, "/api/approvals/"+tokID+"/decide", bytes.NewReader(selfBody)))
	if recSelf.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for operator self-approval, got %d (%s)", recSelf.Code, recSelf.Body.String())
	}

	// 5. Verify per-twin fault API (including L4 SSH drop_packet outage on Cisco sw01) & clear!
	faultReq := httptest.NewRequest(http.MethodPost, "/api/simverse/faults", bytes.NewBufferString(`{"twin":"sw01","mode":"outage"}`))
	recFault := httptest.NewRecorder()
	handler.ServeHTTP(recFault, faultReq)
	if recFault.Code != http.StatusOK {
		t.Fatalf("POST /api/simverse/faults (sw01 outage): expected 200, got %d (%s)", recFault.Code, recFault.Body.String())
	}
	clearReq := httptest.NewRequest(http.MethodPost, "/api/simverse/faults", bytes.NewBufferString(`{"twin":"all","mode":"healthy"}`))
	recClear := httptest.NewRecorder()
	handler.ServeHTTP(recClear, clearReq)
	if recClear.Code != http.StatusOK {
		t.Fatalf("POST /api/simverse/faults (clear all): expected 200, got %d (%s)", recClear.Code, recClear.Body.String())
	}
}

func TestWebServer_GitHubOutageSuspendsAndResumesCleanly(t *testing.T) {
	cli := simclient.Default().Silent()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if h, err := cli.AdminHealth(ctx); err != nil || h.Status != "ok" {
		t.Skipf("live Simverse not reachable: err=%v", err)
	}
	if err := cli.AdminSnapshot(ctx, "wf-web-outage-test"); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	t.Cleanup(func() {
		c, cancelCleanup := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancelCleanup()
		_ = cli.AdminClearFaults(c)
		_ = cli.AdminRollback(c, "wf-web-outage-test")
	})

	maxRetries := 2
	_, handler := newTestWebServer(t, func(o *runtime.OpenOptions) {
		o.MaxToolRetries = &maxRetries
		o.RetrySleepFn = func(context.Context, time.Duration) error { return nil }
	})

	// 1. Put GitHub in Outage mode via API.
	outageReq := httptest.NewRequest(http.MethodPost, "/api/simverse/faults", bytes.NewBufferString(`{"twin":"github","mode":"outage"}`))
	recOutage := httptest.NewRecorder()
	handler.ServeHTTP(recOutage, outageReq)
	if recOutage.Code != http.StatusOK {
		t.Fatalf("set github outage: %d %s", recOutage.Code, recOutage.Body.String())
	}

	// 2. Start SEC-102 run -> inspect_git_hub exhausts retries -> run MUST suspend (non-terminal) with failure details.
	recStart := httptest.NewRecorder()
	handler.ServeHTTP(recStart, httptest.NewRequest(http.MethodPost, "/api/runs", bytes.NewBufferString(`{"scenario":"sec-102"}`)))
	if recStart.Code != http.StatusAccepted {
		t.Fatalf("POST /api/runs: %d %s", recStart.Code, recStart.Body.String())
	}
	var startResp struct {
		RunID string `json:"run_id"`
	}
	_ = json.Unmarshal(recStart.Body.Bytes(), &startResp)

	var gotSuspended bool
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		recGet := httptest.NewRecorder()
		handler.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/api/runs/"+startResp.RunID, nil))
		var detail struct {
			Run struct {
				Status        string `json:"status"`
				AttemptNumber int    `json:"attempt_number"`
				Failure       *struct {
					Code string `json:"code"`
				} `json:"failure"`
			} `json:"run"`
		}
		_ = json.Unmarshal(recGet.Body.Bytes(), &detail)
		if detail.Run.Status == "suspended" {
			if detail.Run.Failure == nil || detail.Run.Failure.Code == "" {
				t.Fatalf("expected failure details on suspended run, got %+v", detail.Run)
			}
			gotSuspended = true
			break
		}
		if detail.Run.Status == "failed" || detail.Run.Status == "outcome_unknown" {
			t.Fatalf("expected suspended on outage_policy=suspend, got terminal %q (failure=%+v)", detail.Run.Status, detail.Run.Failure)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !gotSuspended {
		t.Fatalf("timed out waiting for run %s to suspend on GitHub outage", startResp.RunID)
	}

	// 3. Restore GitHub to Healthy and click Resume (POST /api/runs/{id}/recover).
	recHeal := httptest.NewRecorder()
	handler.ServeHTTP(recHeal, httptest.NewRequest(http.MethodPost, "/api/simverse/faults", bytes.NewBufferString(`{"twin":"github","mode":"healthy"}`)))
	if recHeal.Code != http.StatusOK {
		t.Fatalf("heal github: %d", recHeal.Code)
	}

	recResume := httptest.NewRecorder()
	handler.ServeHTTP(recResume, httptest.NewRequest(http.MethodPost, "/api/runs/"+startResp.RunID+"/recover", nil))
	if recResume.Code != http.StatusAccepted {
		t.Fatalf("POST /api/runs/{id}/recover: expected 202, got %d (%s)", recResume.Code, recResume.Body.String())
	}

	// 4. Same run_id MUST advance on AttemptNumber==2 to waiting_approval on the workflow gate!
	var reachedApproval bool
	deadline = time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		recGet := httptest.NewRecorder()
		handler.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/api/runs/"+startResp.RunID, nil))
		var detail struct {
			Run struct {
				Status        string `json:"status"`
				AttemptNumber int    `json:"attempt_number"`
			} `json:"run"`
			PendingApprovals []map[string]any `json:"pending_approvals"`
		}
		_ = json.Unmarshal(recGet.Body.Bytes(), &detail)
		if detail.Run.Status == "waiting_approval" && len(detail.PendingApprovals) == 1 {
			if detail.Run.AttemptNumber != 2 {
				t.Fatalf("expected AttemptNumber=2 after outage resume, got %d", detail.Run.AttemptNumber)
			}
			reachedApproval = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !reachedApproval {
		t.Fatalf("timed out waiting for resumed run %s to reach waiting_approval", startResp.RunID)
	}
}
