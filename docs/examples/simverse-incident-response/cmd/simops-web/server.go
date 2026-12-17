package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"example.com/simverse-incident-response/internal/simclient"
	"example.com/simverse-incident-response/internal/wayfoundrygen"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	_ "modernc.org/sqlite"
)

//go:embed web
var embeddedWebFS embed.FS

const (
	baselineSnapshotName = "simops-web-baseline"
	orchestratorGraphID  = "simops/orchestrator/incident-response/v1"
)

type serverConfig struct {
	RepoDir     string
	Environment string
	LLMLabel    string
	MockLLM     bool
	StepDelay   time.Duration
	Hub         *eventHub
}

type consoleTrace struct {
	ID                int64             `json:"id"`
	RunID             string            `json:"run_id,omitempty"`
	Timestamp         string            `json:"timestamp"`
	Kind              string            `json:"kind"` // "http" | "ssh" | "llm"
	Twin              string            `json:"twin,omitempty"`
	Method            string            `json:"method,omitempty"`
	URL               string            `json:"url,omitempty"`
	Host              string            `json:"host,omitempty"`
	RequestHeaders    map[string]string `json:"request_headers,omitempty"`
	RequestBody       string            `json:"request_body,omitempty"`
	StatusCode        int               `json:"status_code,omitempty"`
	ResponseBody      string            `json:"response_body,omitempty"`
	Command           string            `json:"command,omitempty"`
	Output            string            `json:"output,omitempty"`
	Driver            string            `json:"driver,omitempty"`
	ProviderKey       string            `json:"provider_key,omitempty"`
	ProviderModel     string            `json:"provider_model,omitempty"`
	ModelCallID       string            `json:"model_call_id,omitempty"`
	Attempt           uint32            `json:"attempt,omitempty"`
	Prompt            string            `json:"prompt,omitempty"`
	ResponseJSON      string            `json:"response_json,omitempty"`
	InputTokens       *int64            `json:"input_tokens,omitempty"`
	OutputTokens      *int64            `json:"output_tokens,omitempty"`
	ProviderRequestID string            `json:"provider_request_id,omitempty"`
	DurationMS        int64             `json:"duration_ms"`
	Error             string            `json:"error,omitempty"`
}

type observingProvider struct {
	inner    model.Provider
	llmLabel string
	onTrace  func(consoleTrace)
}

func (o *observingProvider) Invoke(ctx context.Context, req model.Request) (model.Response, *model.ProviderError) {
	start := time.Now()
	resp, perr := o.inner.Invoke(ctx, req)
	dur := time.Since(start).Milliseconds()

	t := consoleTrace{
		Timestamp:         time.Now().UTC().Format(time.RFC3339Nano),
		Kind:              "llm",
		Driver:            o.llmLabel,
		ProviderKey:       req.ProviderKey,
		ProviderModel:     req.ProviderModel,
		ModelCallID:       req.ModelCallID,
		Attempt:           req.ProviderAttempt,
		Prompt:            req.Prompt,
		ResponseJSON:      string(resp.StructuredJSON),
		ProviderRequestID: resp.ProviderRequestID,
		InputTokens:       resp.Usage.InputTokens,
		OutputTokens:      resp.Usage.OutputTokens,
		DurationMS:        dur,
	}
	if perr != nil {
		t.Error = perr.Error()
		if t.ProviderRequestID == "" {
			t.ProviderRequestID = perr.ProviderRequestID
		}
	}
	if o.onTrace != nil {
		o.onTrace(t)
	}
	return resp, perr
}

type sseMessage struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

type eventHub struct {
	mu      sync.RWMutex
	clients map[chan sseMessage]struct{}
}

func newEventHub() *eventHub {
	return &eventHub{clients: map[chan sseMessage]struct{}{}}
}

func (h *eventHub) subscribe() chan sseMessage {
	ch := make(chan sseMessage, 128)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *eventHub) unsubscribe(ch chan sseMessage) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
	close(ch)
}

func (h *eventHub) broadcast(event string, data any) {
	msg := sseMessage{Event: event, Data: data}
	h.mu.RLock()
	for ch := range h.clients {
		select {
		case ch <- msg:
		default:
		}
	}
	h.mu.RUnlock()
}

type webServer struct {
	cfg      serverConfig
	rt       *runtime.Runtime
	manifest map[string]any

	stopOnce sync.Once
	stopCh   chan struct{}
	bgWG     sync.WaitGroup

	mu          sync.RWMutex
	activeRunID string
	stepDelay   time.Duration
	crashArmed  bool
	crashedRun  string
	traceSeq    int64
	tracesByRun map[string][]consoleTrace
	globalTrace []consoleTrace
	chaosJira   bool
}

func newServer(cfg serverConfig) *webServer {
	var m map[string]any
	_ = json.Unmarshal(wayfoundrygen.ManifestJSON, &m)
	return &webServer{
		cfg:         cfg,
		manifest:    m,
		stopCh:      make(chan struct{}),
		stepDelay:   cfg.StepDelay,
		tracesByRun: map[string][]consoleTrace{},
		globalTrace: []consoleTrace{},
	}
}

func (s *webServer) Close() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
	s.bgWG.Wait()
}

func (s *webServer) getStepDelay() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stepDelay
}

func (s *webServer) setCrashArmed(armed bool) {
	s.mu.Lock()
	s.crashArmed = armed
	if !armed {
		s.crashedRun = ""
	}
	s.mu.Unlock()
	if s.cfg.Hub != nil {
		s.cfg.Hub.broadcast("crash_state", map[string]any{"armed": armed, "crashed_run_id": ""})
	}
}

func (s *webServer) consumeArmedCrash() bool {
	s.mu.Lock()
	if !s.crashArmed {
		s.mu.Unlock()
		return false
	}
	s.crashArmed = false
	runID := s.activeRunID
	s.crashedRun = runID
	s.mu.Unlock()
	if s.cfg.Hub != nil {
		s.cfg.Hub.broadcast("crash_state", map[string]any{
			"armed":          false,
			"crashed_run_id": runID,
			"message":        "Simulated SIGKILL fired immediately after external device/API mutation committed (before L2 SQLite commit). Click Recover & Resume to run Reconcile.",
		})
	}
	return true
}

func (s *webServer) attachRuntime(rt *runtime.Runtime) {
	s.rt = rt
}

func (s *webServer) setActiveRun(runID string) {
	s.mu.Lock()
	s.activeRunID = runID
	s.mu.Unlock()
}

func (s *webServer) getActiveRun() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.activeRunID
}

func (s *webServer) recordWireTrace(e simclient.TraceEntry) {
	s.appendTrace(consoleTrace{
		Timestamp:      e.Timestamp,
		Kind:           e.Kind,
		Twin:           e.Twin,
		Method:         e.Method,
		URL:            e.URL,
		Host:           e.Host,
		RequestHeaders: e.RequestHeaders,
		RequestBody:    e.RequestBody,
		StatusCode:     e.StatusCode,
		ResponseBody:   e.ResponseBody,
		Command:        e.Command,
		Output:         e.Output,
		DurationMS:     e.DurationMS,
		Error:          e.Error,
	})
}

func (s *webServer) recordLLMTrace(t consoleTrace) {
	s.appendTrace(t)
}

func (s *webServer) appendTrace(t consoleTrace) {
	s.mu.Lock()
	s.traceSeq++
	t.ID = s.traceSeq
	if t.RunID == "" {
		t.RunID = s.activeRunID
	}
	if t.Timestamp == "" {
		t.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if t.RunID != "" {
		s.tracesByRun[t.RunID] = append(s.tracesByRun[t.RunID], t)
	}
	s.globalTrace = append(s.globalTrace, t)
	if len(s.globalTrace) > 400 {
		s.globalTrace = s.globalTrace[len(s.globalTrace)-400:]
	}
	s.mu.Unlock()
	if s.cfg.Hub != nil {
		s.cfg.Hub.broadcast("trace", t)
	}
}

func (s *webServer) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/info", s.handleInfo)
	mux.HandleFunc("GET /api/manifest", s.handleManifest)
	mux.HandleFunc("GET /api/stream", s.handleStream)

	mux.HandleFunc("GET /api/runs", s.handleListRuns)
	mux.HandleFunc("POST /api/runs", s.handleStartRun)
	mux.HandleFunc("GET /api/runs/{id}", s.handleGetRun)
	mux.HandleFunc("POST /api/runs/{id}/recover", s.handleRecoverRun)
	mux.HandleFunc("GET /api/runs/{id}/artifacts/{artifactID}", s.handleGetArtifact)
	mux.HandleFunc("POST /api/approvals/{id}/decide", s.handleDecideApproval)
	mux.HandleFunc("POST /api/crash/arm", s.handleArmCrash)

	mux.HandleFunc("GET /api/simverse/state", s.handleSimverseState)
	mux.HandleFunc("POST /api/simverse/reset", s.handleSimverseReset)
	mux.HandleFunc("POST /api/simverse/chaos", s.handleSimverseChaos)
	mux.HandleFunc("POST /api/simverse/faults", s.handleSimverseFault)

	subFS, err := fs.Sub(embeddedWebFS, "web")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(subFS))
	mux.Handle("/", fileServer)

	return mux
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func (s *webServer) handleInfo(w http.ResponseWriter, r *http.Request) {
	capStmt := s.rt.CapabilityStatement()
	simHealth := map[string]any{"reachable": false}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if h, err := simclient.Default().Silent().AdminHealth(ctx); err == nil && h.Status == "ok" {
		simHealth = map[string]any{
			"reachable":         true,
			"status":            h.Status,
			"tld":               h.TLD,
			"saas_twin_count":   h.SaaSTwinCount,
			"device_twin_count": h.DeviceTwinCount,
			"wireguard_enabled": h.WireGuardEnabled,
		}
	}

	s.mu.RLock()
	chaosActive := s.chaosJira
	activeRun := s.activeRunID
	crashArmed := s.crashArmed
	crashedRun := s.crashedRun
	s.mu.RUnlock()

	graphCount, toolCount, contractCount := 0, 0, 0
	if g, ok := s.manifest["graphs"].([]any); ok {
		graphCount = len(g)
	}
	if t, ok := s.manifest["tools"].([]any); ok {
		toolCount = len(t)
	}
	if c, ok := s.manifest["contracts"].([]any); ok {
		contractCount = len(c)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"application_id":       "simops",
		"environment":          s.cfg.Environment,
		"durability":           capStmt.DurabilityProfile,
		"definition_digest":    wayfoundrygen.DefinitionDigest,
		"configuration_digest": s.manifest["configuration_digest"],
		"profile_identity":     wayfoundrygen.ProfileIdentity,
		"llm_label":            s.cfg.LLMLabel,
		"mock_llm":             s.cfg.MockLLM,
		"graphs":               graphCount,
		"tools":                toolCount,
		"contracts":            contractCount,
		"active_run_id":        activeRun,
		"chaos_jira_429":       chaosActive,
		"crash_armed":          crashArmed,
		"crashed_run_id":       crashedRun,
		"simverse":             simHealth,
		"scenarios": []map[string]any{
			{
				"id":          "sec-102",
				"label":       "SEC-102 — Critical C2 + Leaked PATs (Full Containment)",
				"description": "Triggers 5-way investigation, LLM risk assessment, workflow gate, concurrent Collection & Parallel approvals, convergence loop, and Jira/Slack closure.",
				"input":       s.loadScenarioInput("input.json", defaultSEC102Input),
			},
			{
				"id":          "sec-101",
				"label":       "SEC-101 — Medium Hygiene Ticket (Monitor Only)",
				"description": "Triggers 5-way investigation, routes to monitor_only with zero containment approvals, transitions Jira to In Review, and leaves controls untouched.",
				"input":       s.loadScenarioInput("input-monitor.json", defaultSEC101Input),
			},
		},
	})
}

func (s *webServer) handleManifest(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(wayfoundrygen.ManifestJSON)
}

func (s *webServer) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := s.cfg.Hub.subscribe()
	defer s.cfg.Hub.unsubscribe(ch)

	_, _ = fmt.Fprintf(w, "event: connected\ndata: {\"ok\":true}\n\n")
	flusher.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			_, _ = fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		case msg, open := <-ch:
			if !open {
				return
			}
			b, err := json.Marshal(msg.Data)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", msg.Event, string(b))
			flusher.Flush()
		}
	}
}

type runListItem struct {
	RunID        string `json:"run_id"`
	WorkflowID   string `json:"workflow_id"`
	GraphID      string `json:"graph_id"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
	LastSequence int64  `json:"last_sequence"`
	JiraKey      string `json:"jira_key,omitempty"`
}

func (s *webServer) handleListRuns(w http.ResponseWriter, _ *http.Request) {
	items := s.querySQLiteRuns()
	writeJSON(w, http.StatusOK, map[string]any{
		"runs":          items,
		"active_run_id": s.getActiveRun(),
	})
}

func (s *webServer) querySQLiteRuns() []runListItem {
	dbPath := filepath.Join(s.cfg.RepoDir, "var", "wayfoundry", "runtime.db")
	if _, err := os.Stat(dbPath); err != nil {
		return []runListItem{}
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?mode=ro")
	if err != nil {
		return []runListItem{}
	}
	defer db.Close()
	_, _ = db.Exec(`PRAGMA busy_timeout = 3000;`)
	_, _ = db.Exec(`PRAGMA query_only = ON;`)

	rows, err := db.Query(`SELECT run_id, workflow_id, status, created_at, last_sequence, payload_json FROM runs ORDER BY created_at DESC LIMIT 25`)
	if err != nil {
		return []runListItem{}
	}
	defer rows.Close()

	out := []runListItem{}
	for rows.Next() {
		var it runListItem
		var payload []byte
		if err := rows.Scan(&it.RunID, &it.WorkflowID, &it.Status, &it.CreatedAt, &it.LastSequence, &payload); err != nil {
			continue
		}
		var meta struct {
			GraphID   string          `json:"graph_id"`
			InputJSON json.RawMessage `json:"input_json"`
		}
		if json.Unmarshal(payload, &meta) == nil {
			it.GraphID = meta.GraphID
			var in struct {
				JiraKey string `json:"jira_key"`
			}
			if json.Unmarshal(meta.InputJSON, &in) == nil {
				it.JiraKey = in.JiraKey
			}
		}
		out = append(out, it)
	}
	return out
}

type startRunBody struct {
	Scenario    string          `json:"scenario"`
	Input       json.RawMessage `json:"input"`
	PrincipalID string          `json:"principal_id"`
}

func (s *webServer) handleStartRun(w http.ResponseWriter, r *http.Request) {
	var body startRunBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON body: " + err.Error()})
		return
	}

	inputBytes := body.Input
	if len(inputBytes) == 0 || string(inputBytes) == "null" {
		switch strings.ToLower(strings.TrimSpace(body.Scenario)) {
		case "sec-101", "monitor":
			inputBytes = s.loadScenarioInputBytes("input-monitor.json", defaultSEC101Input)
		default:
			inputBytes = s.loadScenarioInputBytes("input.json", defaultSEC102Input)
		}
	}

	principalID := strings.TrimSpace(body.PrincipalID)
	if principalID == "" {
		principalID = "alice-soc"
	}

	// Start run asynchronously (Wait: false) so the browser sees live events & traces as they execute!
	resp, err := s.rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        orchestratorGraphID,
		InputJSON:      inputBytes,
		Principal:      makePrincipal(principalID, "operator"),
		IdempotencyKey: fmt.Sprintf("simops-web-start-%d", time.Now().UnixNano()),
		Wait:           false,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, publicErrJSON(err))
		return
	}

	s.setActiveRun(resp.RunID)
	s.cfg.Hub.broadcast("run_update", map[string]any{
		"run_id": resp.RunID,
		"status": resp.Status,
	})

	// Tail canonical events in the background until the run pauses or reaches a terminal status.
	s.bgWG.Add(1)
	go func() {
		defer s.bgWG.Done()
		s.tailRunProgress(resp.RunID, 0)
	}()

	writeJSON(w, http.StatusAccepted, resp)
}

func (s *webServer) tailRunProgress(runID string, afterSeq int64) {
	lastSeq := afterSeq
	lastStatus := ""
	stableTicks := 0
	seenProgress := false
	for i := 0; i < 2400; i++ {
		select {
		case <-s.stopCh:
			return
		default:
		}
		evs, err := s.rt.StreamEvents(runID, lastSeq)
		if err == nil && len(evs) > 0 {
			seenProgress = true
			for _, ev := range evs {
				s.cfg.Hub.broadcast("wf_event", ev)
				if ev.Sequence > lastSeq {
					lastSeq = ev.Sequence
				}
			}
			stableTicks = 0
		}
		rec, err := s.rt.GetRun(runID)
		if err == nil {
			if rec.Status == "running" || rec.Status == "queued" {
				seenProgress = true
			}
			if rec.Status != lastStatus || len(evs) > 0 {
				lastStatus = rec.Status
				pending, _ := s.rt.ListReadyApprovals(runID)
				s.cfg.Hub.broadcast("run_update", map[string]any{
					"run_id":            runID,
					"status":            rec.Status,
					"attempt_number":    rec.AttemptNumber,
					"last_sequence":     rec.LastSequence,
					"pending_approvals": pending,
					"failure":           rec.Failure,
				})
			}
			isPausedOrTerminal := rec.Status == "waiting_approval" ||
				rec.Status == "suspended" ||
				rec.Status == "succeeded" ||
				rec.Status == "failed" ||
				rec.Status == "cancelled" ||
				rec.Status == "outcome_unknown" ||
				rec.Status == "partially_completed"
			if isPausedOrTerminal && (seenProgress || i >= 12) {
				stableTicks++
				if stableTicks >= 4 {
					s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"run_id": runID, "status": rec.Status})
					return
				}
			}
		}
		select {
		case <-s.stopCh:
			return
		case <-time.After(60 * time.Millisecond):
		}
	}
}

func (s *webServer) handleGetRun(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("id")
	if runID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing run id"})
		return
	}
	rec, err := s.rt.GetRun(runID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, publicErrJSON(err))
		return
	}
	proj, _ := s.rt.InspectRun(runID)
	events, _ := s.rt.StreamEvents(runID, 0)
	pending, _ := s.rt.ListReadyApprovals(runID)

	s.mu.RLock()
	traces := append([]consoleTrace(nil), s.tracesByRun[runID]...)
	s.mu.RUnlock()

	var inputObj any
	_ = json.Unmarshal(rec.InputJSON, &inputObj)
	var outputObj any
	if len(rec.OutputJSON) > 0 {
		_ = json.Unmarshal(rec.OutputJSON, &outputObj)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"run":               rec,
		"input":             inputObj,
		"output":            outputObj,
		"projection":        proj,
		"events":            events,
		"pending_approvals": pending,
		"traces":            traces,
	})
}

func (s *webServer) handleGetArtifact(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("id")
	artID := r.PathValue("artifactID")
	dbPath := filepath.Join(s.cfg.RepoDir, "var", "wayfoundry", "runtime.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?mode=ro")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer db.Close()
	_, _ = db.Exec(`PRAGMA query_only = ON;`)

	var locator string
	var metaJSON []byte
	err = db.QueryRow(`SELECT private_locator, meta_json FROM artifacts WHERE run_id = ? AND artifact_id = ? ORDER BY version DESC LIMIT 1`, runID, artID).Scan(&locator, &metaJSON)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "artifact not found"})
		return
	}
	contentPath := locator
	if !filepath.IsAbs(contentPath) {
		contentPath = filepath.Join(s.cfg.RepoDir, filepath.FromSlash(locator))
	}
	raw, err := os.ReadFile(contentPath)
	if err != nil {
		// Also try under var/wayfoundry/artifacts/ if locator is relative to artifact root.
		alt := filepath.Join(s.cfg.RepoDir, "var", "wayfoundry", "artifacts", filepath.FromSlash(locator))
		raw, err = os.ReadFile(alt)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "artifact file unreadable: " + err.Error()})
			return
		}
	}

	var metaObj any
	_ = json.Unmarshal(metaJSON, &metaObj)
	var dataObj any
	if err := json.Unmarshal(raw, &dataObj); err != nil {
		dataObj = string(raw)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"meta": metaObj,
		"data": dataObj,
	})
}

type decideApprovalBody struct {
	Approve        bool   `json:"approve"`
	BindingDigest  string `json:"binding_digest"`
	PrincipalID    string `json:"principal_id"`
	PrincipalClass string `json:"principal_class"`
	Reason         string `json:"reason"`
	Wait           bool   `json:"wait"`
}

func (s *webServer) handleDecideApproval(w http.ResponseWriter, r *http.Request) {
	approvalID := r.PathValue("id")
	var body decideApprovalBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON body: " + err.Error()})
		return
	}
	if strings.TrimSpace(body.PrincipalID) == "" {
		body.PrincipalID = "bob-ic"
	}
	if strings.TrimSpace(body.PrincipalClass) == "" {
		body.PrincipalClass = "approver"
	}
	if strings.TrimSpace(body.Reason) == "" {
		if body.Approve {
			body.Reason = "Approved via WayFoundry x Simverse Console"
		} else {
			body.Reason = "Denied via WayFoundry x Simverse Console"
		}
	}

	activeRun := s.getActiveRun()
	var prevSeq int64
	if activeRun != "" {
		if rec, err := s.rt.GetRun(activeRun); err == nil {
			prevSeq = rec.LastSequence
		}
	}

	// Validate policy/CAS synchronously; resume either synchronously (tests) or asynchronously (smooth live UI animation).
	ap, err := s.rt.DecideApproval(r.Context(), runtime.DecideApprovalRequest{
		ApprovalID:     approvalID,
		Approve:        body.Approve,
		BindingDigest:  body.BindingDigest,
		Principal:      makePrincipal(body.PrincipalID, body.PrincipalClass),
		IdempotencyKey: fmt.Sprintf("simops-web-decide-%s-%d", approvalID, time.Now().UnixNano()),
		Reason:         body.Reason,
		ResumeNow:      body.Wait,
	})
	if err != nil {
		status := http.StatusBadRequest
		var pubErr *runtime.PublicError
		if errors.As(err, &pubErr) {
			switch pubErr.Failure.Kind {
			case "authorization":
				status = http.StatusForbidden
			case "conflict":
				status = http.StatusConflict
			case "not_found":
				status = http.StatusNotFound
			}
		}
		writeJSON(w, status, publicErrJSON(err))
		return
	}

	s.setActiveRun(ap.RunID)
	if body.Wait {
		rec, _ := s.rt.GetRun(ap.RunID)
		pending, _ := s.rt.ListReadyApprovals(ap.RunID)
		if evs, err := s.rt.StreamEvents(ap.RunID, prevSeq); err == nil {
			for _, ev := range evs {
				s.cfg.Hub.broadcast("wf_event", ev)
			}
		}
		s.cfg.Hub.broadcast("run_update", map[string]any{
			"run_id":            ap.RunID,
			"status":            rec.Status,
			"last_sequence":     rec.LastSequence,
			"pending_approvals": pending,
			"failure":           rec.Failure,
		})
		s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"run_id": ap.RunID, "status": rec.Status})
		writeJSON(w, http.StatusOK, map[string]any{
			"approval":          ap,
			"run":               rec,
			"pending_approvals": pending,
		})
		return
	}

	// Emit the approval decision immediately, then resume asynchronously while streaming node transitions live!
	if evs, err := s.rt.StreamEvents(ap.RunID, prevSeq); err == nil {
		for _, ev := range evs {
			s.cfg.Hub.broadcast("wf_event", ev)
			if ev.Sequence > prevSeq {
				prevSeq = ev.Sequence
			}
		}
	}
	s.cfg.Hub.broadcast("run_update", map[string]any{
		"run_id":            ap.RunID,
		"status":            "running",
		"pending_approvals": []any{},
	})

	s.bgWG.Add(1)
	go func(runID string, startSeq int64) {
		defer s.bgWG.Done()
		s.bgWG.Add(1)
		go func() {
			defer s.bgWG.Done()
			s.tailRunProgress(runID, startSeq)
		}()
		_, _ = s.rt.ResumeRun(context.Background(), runID)
		rec, _ := s.rt.GetRun(runID)
		pending, _ := s.rt.ListReadyApprovals(runID)
		s.cfg.Hub.broadcast("run_update", map[string]any{
			"run_id":            runID,
			"status":            rec.Status,
			"attempt_number":    rec.AttemptNumber,
			"last_sequence":     rec.LastSequence,
			"pending_approvals": pending,
			"failure":           rec.Failure,
		})
		s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"run_id": runID, "status": rec.Status})
	}(ap.RunID, prevSeq)

	rec, _ := s.rt.GetRun(ap.RunID)
	writeJSON(w, http.StatusOK, map[string]any{
		"approval":          ap,
		"run":               rec,
		"pending_approvals": []any{},
	})
}

func (s *webServer) handleSimverseState(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	cli := simclient.Default().Silent()

	type twinState struct {
		Reachable  bool                      `json:"reachable"`
		Health     *simclient.AdminHealth    `json:"health,omitempty"`
		Faults     []simclient.FaultRule     `json:"faults"`
		GitHub     map[string]any            `json:"github"`
		Jira       map[string]any            `json:"jira"`
		Slack      map[string]any            `json:"slack"`
		Firewall   map[string]any            `json:"firewall"`
		Switch     map[string]any            `json:"switch"`
		FetchedAt  string                    `json:"fetched_at"`
		Error      string                    `json:"error,omitempty"`
	}

	state := twinState{
		Faults:    []simclient.FaultRule{},
		GitHub:    map[string]any{},
		Jira:      map[string]any{},
		Slack:     map[string]any{},
		Firewall:  map[string]any{},
		Switch:    map[string]any{},
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	}

	h, err := cli.AdminHealth(ctx)
	if err != nil || h.Status != "ok" {
		if err != nil {
			state.Error = err.Error()
		} else {
			state.Error = "simverse health status=" + h.Status
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	state.Reachable = true
	state.Health = &h

	var wg sync.WaitGroup
	var mu sync.Mutex

	// Faults
	wg.Add(1)
	go func() {
		defer wg.Done()
		if faults, err := cli.AdminListFaults(ctx); err == nil {
			mu.Lock()
			state.Faults = faults
			mu.Unlock()
		}
	}()

	// GitHub
	wg.Add(1)
	go func() {
		defer wg.Done()
		repos, rErr := cli.ListGitHubRepos(ctx)
		tokens, tErr := cli.ListGitHubTokens(ctx)
		sort.Slice(tokens, func(i, j int) bool { return tokens[i].ID < tokens[j].ID })
		mu.Lock()
		state.GitHub["repos"] = repos
		state.GitHub["tokens"] = tokens
		if rErr != nil {
			state.GitHub["error"] = rErr.Error()
		} else if tErr != nil {
			state.GitHub["error"] = tErr.Error()
		}
		mu.Unlock()
	}()

	// Jira (SEC-102 + SEC-101)
	wg.Add(1)
	go func() {
		defer wg.Done()
		issues := []simclient.JiraIssue{}
		var errs []string
		for _, key := range []string{"SEC-102", "SEC-101"} {
			if iss, err := cli.GetJiraIssue(ctx, key); err == nil {
				issues = append(issues, iss)
			} else {
				errs = append(errs, key+": "+err.Error())
			}
		}
		mu.Lock()
		state.Jira["issues"] = issues
		if len(errs) > 0 {
			state.Jira["error"] = strings.Join(errs, "; ")
		}
		mu.Unlock()
	}()

	// Slack
	wg.Add(1)
	go func() {
		defer wg.Done()
		users, uErr := cli.ListSlackUsers(ctx)
		msgs, mErr := cli.ListSlackHistory(ctx, "#secops")
		mu.Lock()
		state.Slack["users"] = users
		state.Slack["messages"] = msgs
		if uErr != nil {
			state.Slack["error"] = uErr.Error()
		} else if mErr != nil {
			state.Slack["error"] = mErr.Error()
		}
		mu.Unlock()
	}()

	// Palo Alto fw01
	wg.Add(1)
	go func() {
		defer wg.Done()
		rules, err := cli.ListFirewallRules(ctx)
		mu.Lock()
		state.Firewall["device_id"] = "fw01"
		state.Firewall["rules"] = rules
		if err != nil {
			state.Firewall["error"] = err.Error()
		}
		mu.Unlock()
	}()

	// Cisco sw01
	wg.Add(1)
	go func() {
		defer wg.Done()
		ifaces, err := cli.ListSwitchInterfaces(ctx)
		mu.Lock()
		state.Switch["device_id"] = "sw01"
		state.Switch["interfaces"] = ifaces
		if err != nil {
			state.Switch["error"] = err.Error()
		}
		mu.Unlock()
	}()

	wg.Wait()
	writeJSON(w, http.StatusOK, state)
}

// findPreferredBaselineSnapshot picks the cleanest available baseline snapshot
// without clobbering Simverse's original seeded "default" snapshot on restarts.
func findPreferredBaselineSnapshot(ctx context.Context, cli *simclient.Client) (string, bool) {
	snaps, err := cli.AdminListSnapshots(ctx)
	if err != nil {
		return baselineSnapshotName, false
	}
	available := make(map[string]bool, len(snaps))
	for _, s := range snaps {
		available[s.Name] = true
	}
	for _, candidate := range []string{"default", "baseline", baselineSnapshotName} {
		if available[candidate] {
			return candidate, true
		}
	}
	return baselineSnapshotName, false
}

func (s *webServer) handleSimverseReset(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	cli := simclient.Default().Silent()
	_ = cli.AdminClearFaults(ctx)
	snap, _ := findPreferredBaselineSnapshot(ctx, cli)
	if err := cli.AdminRollback(ctx, snap); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "simverse rollback failed: " + err.Error()})
		return
	}
	s.mu.Lock()
	s.chaosJira = false
	s.mu.Unlock()
	s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"reset": true, "snapshot": snap})
	writeJSON(w, http.StatusOK, map[string]any{"status": "reset", "snapshot": snap})
}

type chaosBody struct {
	Enabled bool `json:"enabled"`
}

func (s *webServer) handleSimverseChaos(w http.ResponseWriter, r *http.Request) {
	var body chaosBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	cli := simclient.Default().Silent()
	if err := cli.AdminClearFaults(ctx); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	if body.Enabled {
		if err := cli.AdminAddFault(ctx, simclient.FaultRule{
			Twin:        "jira",
			PathPrefix:  "/rest/api/3/issue/",
			HTTPStatus:  429,
			HTTPBody:    `{"errorMessages":["Rate limited by Simverse live chaos fault"]}`,
			Probability: 0.45,
		}); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
	}
	s.mu.Lock()
	s.chaosJira = body.Enabled
	s.mu.Unlock()
	s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"chaos_jira_429": body.Enabled})
	writeJSON(w, http.StatusOK, map[string]any{"chaos_jira_429": body.Enabled})
}

type twinFaultBody struct {
	Twin string `json:"twin"` // "github" | "jira" | "slack" | "fw01" | "sw01" | "all"
	Mode string `json:"mode"` // "healthy" | "flaky" | "slow" | "outage"
}

func (s *webServer) handleSimverseFault(w http.ResponseWriter, r *http.Request) {
	var body twinFaultBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	twin := strings.ToLower(strings.TrimSpace(body.Twin))
	mode := strings.ToLower(strings.TrimSpace(body.Mode))
	if twin == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "twin is required"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	cli := simclient.Default().Silent()

	if twin == "all" && mode == "healthy" {
		if err := cli.AdminClearFaults(ctx); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"faults_cleared": true})
		writeJSON(w, http.StatusOK, map[string]any{"status": "cleared", "faults": []simclient.FaultRule{}})
		return
	}

	// Clear existing fault for this twin before applying new state.
	_ = cli.AdminDeleteFault(ctx, twin)

	var applied *simclient.FaultRule
	switch mode {
	case "", "healthy":
		// Already cleared.
	case "outage":
		rule := simclient.FaultRule{
			Twin:        twin,
			DropPacket:  true,
			Probability: 1.0,
		}
		if err := cli.AdminAddFault(ctx, rule); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		applied = &rule
	case "slow":
		rule := simclient.FaultRule{
			Twin:        twin,
			LatencyMS:   2500,
			JitterMS:    400,
			Probability: 1.0,
		}
		if err := cli.AdminAddFault(ctx, rule); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		applied = &rule
	case "flaky":
		rule := simclient.FaultRule{
			Twin:        twin,
			Probability: 0.6,
		}
		if twin == "sw01" {
			// Cisco IOS switch is L4 SSH — use packet drop probability.
			rule.DropPacket = true
		} else if twin == "jira" {
			rule.HTTPStatus = 429
			rule.HTTPBody = `{"errorMessages":["Rate limited by Simverse flaky fault"]}`
		} else {
			rule.HTTPStatus = 503
			rule.HTTPBody = `{"error":"Service temporarily unavailable (Simverse flaky fault)"}`
		}
		if err := cli.AdminAddFault(ctx, rule); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		applied = &rule
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unsupported mode: " + mode})
		return
	}

	faults, _ := cli.AdminListFaults(ctx)
	s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"twin": twin, "mode": mode, "faults": faults})
	writeJSON(w, http.StatusOK, map[string]any{
		"twin":   twin,
		"mode":   mode,
		"rule":   applied,
		"faults": faults,
	})
}

func (s *webServer) handleArmCrash(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Armed bool `json:"armed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.setCrashArmed(body.Armed)
	writeJSON(w, http.StatusOK, map[string]any{"armed": body.Armed})
}

func (s *webServer) handleRecoverRun(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("id")
	if runID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing run id"})
		return
	}
	var prevSeq int64
	var prevStatus string
	if rec, err := s.rt.GetRun(runID); err == nil {
		prevSeq = rec.LastSequence
		prevStatus = rec.Status
	}

	s.mu.Lock()
	wasCrashed := s.crashedRun == runID
	s.crashedRun = ""
	s.crashArmed = false
	s.mu.Unlock()
	s.cfg.Hub.broadcast("crash_state", map[string]any{"armed": false, "crashed_run_id": ""})

	// Clear stale failure banner immediately while resuming.
	s.cfg.Hub.broadcast("run_update", map[string]any{
		"run_id":            runID,
		"status":            "running",
		"pending_approvals": []any{},
		"failure":           nil,
	})

	// For a simulated crash (or running/recovering run), run startup RecoverAll + ResumeRun.
	// For a clean outage-suspended run (status == "suspended" and not crashed), call ResumeRun
	// directly so the audit log records a clean suspended -> queued -> running attempt transition.
	needsCrashRecovery := wasCrashed || (prevStatus != "suspended")
	s.bgWG.Add(1)
	go func() {
		defer s.bgWG.Done()
		s.bgWG.Add(1)
		go func() {
			defer s.bgWG.Done()
			s.tailRunProgress(runID, prevSeq)
		}()
		if needsCrashRecovery {
			_ = s.rt.RecoverAll(context.Background())
		}
		_, _ = s.rt.ResumeRun(context.Background(), runID)
		rec, _ := s.rt.GetRun(runID)
		pending, _ := s.rt.ListReadyApprovals(runID)
		s.cfg.Hub.broadcast("run_update", map[string]any{
			"run_id":            runID,
			"status":            rec.Status,
			"attempt_number":    rec.AttemptNumber,
			"last_sequence":     rec.LastSequence,
			"pending_approvals": pending,
			"failure":           rec.Failure,
		})
		s.cfg.Hub.broadcast("simverse_refresh", map[string]any{"run_id": runID, "status": rec.Status})
	}()

	mode := "resuming"
	if needsCrashRecovery {
		mode = "recovering"
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"status": mode, "run_id": runID})
}

func makePrincipal(id, class string) runtime.Principal {
	authMethod := "oidc"
	if class == "operator" {
		authMethod = "mtls"
	}
	return runtime.Principal{
		PrincipalID:          id,
		PrincipalClass:       class,
		AuthenticationMethod: authMethod,
		Assurance:            "high",
	}
}

func publicErrJSON(err error) map[string]any {
	var pubErr *runtime.PublicError
	if errors.As(err, &pubErr) {
		return map[string]any{
			"error":   pubErr.Failure.Message,
			"code":    pubErr.Failure.Code,
			"kind":    pubErr.Failure.Kind,
			"details": pubErr.Failure.Details,
		}
	}
	return map[string]any{
		"error": err.Error(),
		"code":  "INTERNAL_ERROR",
		"kind":  "internal",
	}
}

const defaultSEC102Input = `{"jira_key":"SEC-102","org":"acme","slack_channel":"#secops","firewall_id":"fw01","switch_id":"sw01"}`
const defaultSEC101Input = `{"jira_key":"SEC-101","org":"acme","slack_channel":"#secops","firewall_id":"fw01","switch_id":"sw01"}`

func (s *webServer) loadScenarioInputBytes(filename, fallback string) []byte {
	if b, err := os.ReadFile(filepath.Join(s.cfg.RepoDir, filename)); err == nil && json.Valid(b) {
		return b
	}
	return []byte(fallback)
}

func (s *webServer) loadScenarioInput(filename, fallback string) any {
	var v any
	_ = json.Unmarshal(s.loadScenarioInputBytes(filename, fallback), &v)
	return v
}
