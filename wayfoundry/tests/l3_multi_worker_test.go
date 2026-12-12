package tests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func TestPhase3_3_L3ConfigValidation(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, "config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}

	validYAML := `schema_version: "0.1.0-draft"
application_id: dist_app
runtime_spec_version: "0.1.0-draft"
durability: L3
storage:
  metadata:
    kind: postgres
    dsn_secret: secret://env/WF_PG_DSN
    schema: wayfoundry
    max_open_conns: 12
    lease_ttl: 30s
    heartbeat_interval: 10s
    poll_interval: 250ms
  artifacts:
    kind: postgres
`
	if err := os.WriteFile(filepath.Join(cfgDir, "application.yaml"), []byte(validYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := config.Load(config.LoadOptions{RepoRoot: dir, Environment: "development"})
	if err != nil {
		t.Fatalf("expected valid L3 config, got err: %v", err)
	}
	if res.Durability != "L3" || res.Storage.Metadata.Kind != "postgres" || res.Storage.Artifacts.Kind != "postgres" {
		t.Fatalf("unexpected resolved L3 config: %+v", res.Storage)
	}
	ttl, hb, poll := res.Storage.Metadata.EffectiveLeaseTimings()
	if ttl != 30*time.Second || hb != 10*time.Second || poll != 250*time.Millisecond {
		t.Fatalf("unexpected lease timings: ttl=%v hb=%v poll=%v", ttl, hb, poll)
	}

	// Plaintext DSN must be rejected (WF-CONFIG-004).
	badDSN := `schema_version: "0.1.0-draft"
application_id: dist_app
runtime_spec_version: "0.1.0-draft"
durability: L3
storage:
  metadata:
    kind: postgres
    dsn_secret: postgres://user:pass@localhost:5432/db
  artifacts:
    kind: postgres
`
	_ = os.WriteFile(filepath.Join(cfgDir, "application.yaml"), []byte(badDSN), 0o644)
	if _, err := config.Load(config.LoadOptions{RepoRoot: dir, Environment: "development"}); err == nil {
		t.Fatalf("expected plaintext postgres DSN to be rejected")
	}

	// heartbeat_interval >= lease_ttl must be rejected.
	badHB := `schema_version: "0.1.0-draft"
application_id: dist_app
runtime_spec_version: "0.1.0-draft"
durability: L3
storage:
  metadata:
    kind: postgres
    dsn_secret: secret://env/WF_PG_DSN
    lease_ttl: 10s
    heartbeat_interval: 10s
  artifacts:
    kind: postgres
`
	_ = os.WriteFile(filepath.Join(cfgDir, "application.yaml"), []byte(badHB), 0o644)
	if _, err := config.Load(config.LoadOptions{RepoRoot: dir, Environment: "development"}); err == nil {
		t.Fatalf("expected heartbeat_interval >= lease_ttl to be rejected")
	}
}

type l3In struct {
	ID string `json:"id"`
}
type l3State struct {
	l3In
	Result string `json:"result"`
}
type l3Out struct {
	ID     string `json:"id"`
	Result string `json:"result"`
}

var l3ToolRef = generated.ToolReference[l3In, l3Out]("demo/tool/l3/apply/v1")

func l3WorkNode(ctx flow.NodeContext, st l3State) (l3State, error) {
	res := tool.Call(ctx, l3ToolRef, l3In{ID: st.ID})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.Result = out.Result
	return st, nil
}

func l3FinishNode(_ flow.NodeContext, st l3State) (l3Out, error) {
	return l3Out{ID: st.ID, Result: st.Result}, nil
}

func buildL3Fixture(
	t *testing.T,
	backend *store.MemoryLeaseBackend,
	workerID string,
	requireApproval bool,
	toolFn func(tool.Context, l3In) tool.Outcome[l3Out],
	faultHook runtime.FaultHook,
) (*runtime.Runtime, string) {
	t.Helper()
	const gid = "demo/task/l3-work/v1"
	const tid = "demo/tool/l3/apply/v1"

	tDef := tool.Write[l3In, l3Out](
		toolFn,
		tool.Scope("job:{id}"),
		tool.Idempotency(func(in l3In) string { return "job-" + in.ID }),
	)
	gRef := generated.GraphReference[l3In, l3Out](gid)
	gDef := flow.Task[l3In, l3State, l3Out](
		flow.Uses(l3ToolRef),
		flow.Edges(
			flow.StartAt(l3WorkNode),
			flow.Edge(l3WorkNode, flow.Finish(l3FinishNode)),
		),
	)
	reg, err := generated.NewRegistry(
		generated.BindTool(l3ToolRef, tDef, nil),
		generated.BindGraph(gRef, gDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L3", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#l3_work_node",
		TerminalNodes:  []string{gid + "#l3_finish_node"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "id", StateField: "id"}}},
		DeclaredTools:  []string{tid},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#l3_work_node", Kind: "tool"},
			{NodeID: gid + "#l3_finish_node", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: "e1", From: gid + "#l3_work_node", To: gid + "#l3_finish_node", On: "succeeded"},
		},
	}}, []manifest.ToolRecord{{
		ToolID:               tid,
		InputSchema:          "demo/contract/l3/in/v1",
		OutputSchema:         "demo/contract/l3/out/v1",
		Effects:              []string{"write"},
		ResourceScopes:       []string{"job:{id}"},
		RetryPolicy:          "idempotency_key",
		ToolDefinitionDigest: "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
	}})

	cfg := config.DefaultL1("demo")
	cfg.Durability = "L3"
	cfg.Environment = "development"
	cfg.Storage = &config.StorageConfig{
		Metadata: config.MetadataStorageConfig{
			Kind:              "postgres",
			DSNSecret:         "secret://env/WF_UNUSED_MEM_TEST",
			LeaseTTL:          "200ms",
			HeartbeatInterval: "50ms",
			PollInterval:      "10ms",
		},
		Artifacts: config.ArtifactsStorageConfig{Kind: "postgres"},
	}
	cfg.HasExplicitPolicies = true
	decision := "trusted_waiver"
	if requireApproval {
		decision = "required"
	}
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{
				{
					RuleID: "allow_op", PrincipalClass: "operator",
					Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"write"},
					Scopes: []string{"job:*"}, Environments: []string{"development"}, Actions: []string{"invoke"},
				},
				{
					RuleID: "allow_rev", PrincipalClass: "approver",
					Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"write"},
					Scopes: []string{"job:*"}, Environments: []string{"development"}, Actions: []string{"approve"},
				},
			},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{{
				RuleID:                  "job_rule",
				RequesterPrincipalClass: "operator",
				DeciderPrincipalClasses: []string{"approver"},
				Graph:                   gid,
				Tool:                    tid,
				Effects:                 []string{"write"},
				Scope:                   "job:*",
				Environment:             "development",
				Action:                  "invoke",
				Definition:              "current",
				Decision:                decision,
				Validity:                "1h",
			}},
		},
	}

	rt, err := runtime.Open(runtime.OpenOptions{
		Config:    cfg,
		Manifest:  m,
		Registry:  reg,
		Store:     backend.Handle(workerID),
		FaultHook: faultHook,
	})
	if err != nil {
		t.Fatalf("runtime.Open(%s): %v", workerID, err)
	}
	return rt, gid
}

func TestPhase3_3_L3MultiWorkerClaimingAndCapabilities(t *testing.T) {
	backend := store.NewMemoryLeaseBackend(nil)
	var mu sync.Mutex
	execCounts := make(map[string]int)

	toolFn := func(_ tool.Context, in l3In) tool.Outcome[l3Out] {
		mu.Lock()
		execCounts[in.ID]++
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		return tool.OK(l3Out{ID: in.ID, Result: "ok-" + in.ID})
	}

	apiRT, gid := buildL3Fixture(t, backend, "api-node", false, toolFn, nil)
	w1, _ := buildL3Fixture(t, backend, "worker-1", false, toolFn, nil)
	w2, _ := buildL3Fixture(t, backend, "worker-2", false, toolFn, nil)
	w3, _ := buildL3Fixture(t, backend, "worker-3", false, toolFn, nil)
	defer apiRT.Shutdown(context.Background())
	defer w1.Shutdown(context.Background())
	defer w2.Shutdown(context.Background())
	defer w3.Shutdown(context.Background())

	// Verify CapabilityStatement advertises L3 multi-worker scheduling.
	cs := apiRT.CapabilityStatement()
	if cs.DurabilityProfile != "L3" {
		t.Fatalf("expected DurabilityProfile=L3, got %s", cs.DurabilityProfile)
	}
	for _, capName := range []string{"L3_postgres_store", "L3_multi_worker_leases", "L3_owner_epoch_fencing"} {
		if !slices.Contains(cs.EnabledCapabilities, capName) {
			t.Fatalf("expected %s in EnabledCapabilities, got %v", capName, cs.EnabledCapabilities)
		}
	}
	if slices.Contains(cs.Unsupported, "distributed_multi_active_scheduling") {
		t.Fatalf("distributed_multi_active_scheduling must not be in Unsupported on L3")
	}

	// Enqueue 12 runs without Wait (must stay queued until workers claim them).
	const totalRuns = 12
	runIDs := make([]string, totalRuns)
	for i := 0; i < totalRuns; i++ {
		id := fmt.Sprintf("job-%02d", i)
		resp, err := apiRT.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(fmt.Sprintf(`{"id":%q}`, id)),
			Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
			Wait:      false,
		})
		if err != nil {
			t.Fatalf("StartRun %d: %v", i, err)
		}
		if resp.Status != "queued" {
			t.Fatalf("expected queued status on L3 async StartRun, got %s", resp.Status)
		}
		runIDs[i] = resp.RunID
	}

	workerCtx, cancelWorkers := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for idx, w := range []*runtime.Runtime{w1, w2, w3} {
		wg.Add(1)
		go func(rt *runtime.Runtime, id string) {
			defer wg.Done()
			_ = rt.RunWorker(workerCtx, runtime.WorkerOptions{
				WorkerID:          id,
				MaxConcurrentRuns: 2,
				LeaseTTL:          2 * time.Second,
				HeartbeatInterval: 200 * time.Millisecond,
				PollInterval:      10 * time.Millisecond,
			})
		}(w, fmt.Sprintf("worker-%d", idx+1))
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		allDone := true
		for _, rid := range runIDs {
			rec, err := apiRT.GetRun(rid)
			if err != nil || rec.Status != "succeeded" {
				allDone = false
				break
			}
		}
		if allDone {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for L3 workers to complete all %d runs", totalRuns)
		}
		time.Sleep(15 * time.Millisecond)
	}
	cancelWorkers()
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	for i := 0; i < totalRuns; i++ {
		id := fmt.Sprintf("job-%02d", i)
		if execCounts[id] != 1 {
			t.Fatalf("expected job %s executed exactly once across 3 workers, got %d", id, execCounts[id])
		}
	}
}

func TestPhase3_3_L3CrashLeaseExpiryTakeoverAndRecovery(t *testing.T) {
	var clkMu sync.Mutex
	cur := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time {
		clkMu.Lock()
		defer clkMu.Unlock()
		return cur
	}
	advance := func(d time.Duration) {
		clkMu.Lock()
		cur = cur.Add(d)
		clkMu.Unlock()
	}

	backend := store.NewMemoryLeaseBackend(nowFn)
	var toolAttempts atomic.Int64
	remoteApplied := make(map[string]string)
	var remoteMu sync.Mutex

	// Simulated idempotent remote API keyed by tctx.IdempotencyKey().
	toolFn := func(tctx tool.Context, in l3In) tool.Outcome[l3Out] {
		toolAttempts.Add(1)
		idemKey, _ := tctx.IdempotencyKey()
		remoteMu.Lock()
		defer remoteMu.Unlock()
		if prev, ok := remoteApplied[idemKey]; ok {
			return tool.OK(l3Out{ID: in.ID, Result: prev})
		}
		val := "applied-" + in.ID
		remoteApplied[idemKey] = val
		return tool.OK(l3Out{ID: in.ID, Result: val})
	}

	// Worker A crashes right after external adapter succeeds before local commit (leaving run "running" with an active lease).
	crashAfterAdapter := func(boundary string) error {
		if boundary == "after_adapter_before_commit" {
			return errors.New("simulated hard worker crash")
		}
		return nil
	}

	wA, gid := buildL3Fixture(t, backend, "worker-A", false, toolFn, crashAfterAdapter)
	wB, _ := buildL3Fixture(t, backend, "worker-B", false, toolFn, nil)
	defer wA.Shutdown(context.Background())
	defer wB.Shutdown(context.Background())

	resp, err := wA.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"id":"crash-1"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      true,
	})
	if err == nil {
		t.Fatalf("expected Worker A to fail with injected crash error")
	}
	// Simulate hard crash where Worker A could not cleanly release its lease:
	// re-stamp run as still running with Worker A's expired lease so Worker B must perform expired-lease takeover!
	stA := backend.Handle("worker-A")
	crashedRun, _ := stA.GetRun(resp.RunID)
	if crashedRun.Status != "running" {
		t.Fatalf("expected run to remain running after mid-effect crash, got %s", crashedRun.Status)
	}

	// Advance virtual clock past lease TTL so Worker B can claim the orphaned running run and recover it.
	advance(2 * time.Minute)

	workerCtx, cancelB := context.WithCancel(context.Background())
	doneB := make(chan struct{})
	go func() {
		defer close(doneB)
		_ = wB.RunWorker(workerCtx, runtime.WorkerOptions{
			WorkerID:          "worker-B",
			MaxConcurrentRuns: 1,
			LeaseTTL:          30 * time.Second,
			HeartbeatInterval: 10 * time.Second,
			PollInterval:      10 * time.Millisecond,
		})
	}()

	deadline := time.Now().Add(3 * time.Second)
	for {
		rec, _ := wB.GetRun(resp.RunID)
		if rec.Status == "succeeded" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Worker B failed to recover and finish crashed run; status=%s fail=%+v", rec.Status, rec.Failure)
		}
		time.Sleep(15 * time.Millisecond)
	}
	cancelB()
	<-doneB

	finalRec, _ := wB.GetRun(resp.RunID)
	var out l3Out
	_ = json.Unmarshal(finalRec.OutputJSON, &out)
	if out.Result != "applied-crash-1" {
		t.Fatalf("unexpected recovered output: %+v", out)
	}
	remoteMu.Lock()
	if len(remoteApplied) != 1 {
		t.Fatalf("expected exactly 1 remote idempotent state entry, got %d", len(remoteApplied))
	}
	remoteMu.Unlock()
}

func TestPhase3_3_L3CrossWorkerApprovalFlow(t *testing.T) {
	backend := store.NewMemoryLeaseBackend(nil)
	var calls atomic.Int64
	toolFn := func(_ tool.Context, in l3In) tool.Outcome[l3Out] {
		calls.Add(1)
		return tool.OK(l3Out{ID: in.ID, Result: "approved-" + in.ID})
	}

	wA, gid := buildL3Fixture(t, backend, "worker-A", true, toolFn, nil)
	apiB, _ := buildL3Fixture(t, backend, "api-B", true, toolFn, nil)
	wC, _ := buildL3Fixture(t, backend, "worker-C", true, toolFn, nil)
	defer wA.Shutdown(context.Background())
	defer apiB.Shutdown(context.Background())
	defer wC.Shutdown(context.Background())

	// Worker A starts run, pauses in waiting_approval, and releases its lease.
	resp, err := wA.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"id":"appr-1"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      true,
	})
	if err != nil || resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval from Worker A, got status=%s err=%v", resp.Status, err)
	}
	if calls.Load() != 0 {
		t.Fatalf("tool must not execute before approval")
	}

	// API node B approves with ResumeNow=false -> run is automatically re-queued for any worker!
	apps, err := apiB.ListReadyApprovals(resp.RunID)
	if err != nil || len(apps) != 1 {
		t.Fatalf("expected 1 pending approval on apiB, got %d err=%v", len(apps), err)
	}
	_, err = apiB.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     apps[0].ApprovalID,
		Approve:        true,
		BindingDigest:  apps[0].BindingDigest,
		Principal:      runtime.Principal{PrincipalID: "user:rev", PrincipalClass: "approver"},
		IdempotencyKey: "l3-ap-1",
		ResumeNow:      false,
	})
	if err != nil {
		t.Fatalf("DecideApproval on apiB: %v", err)
	}
	requeued, _ := apiB.GetRun(resp.RunID)
	if requeued.Status != "queued" {
		t.Fatalf("expected L3 DecideApproval(ResumeNow=false) to re-queue run, got %s", requeued.Status)
	}

	// Worker C claims the re-queued run and completes it!
	ctxC, cancelC := context.WithCancel(context.Background())
	doneC := make(chan struct{})
	go func() {
		defer close(doneC)
		_ = wC.RunWorker(ctxC, runtime.WorkerOptions{
			WorkerID:          "worker-C",
			MaxConcurrentRuns: 1,
			LeaseTTL:          2 * time.Second,
			HeartbeatInterval: 200 * time.Millisecond,
			PollInterval:      10 * time.Millisecond,
		})
	}()

	deadline := time.Now().Add(3 * time.Second)
	for {
		rec, _ := apiB.GetRun(resp.RunID)
		if rec.Status == "succeeded" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Worker C timed out completing approved run; status=%s fail=%+v", rec.Status, rec.Failure)
		}
		time.Sleep(15 * time.Millisecond)
	}
	cancelC()
	<-doneC

	if calls.Load() != 1 {
		t.Fatalf("expected tool executed once by Worker C, got %d", calls.Load())
	}
}

func TestPhase3_3_L3StaleWorkerFencedByHeartbeatAndEpoch(t *testing.T) {
	var clkMu sync.Mutex
	cur := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	nowFn := func() time.Time {
		clkMu.Lock()
		defer clkMu.Unlock()
		return cur
	}
	advance := func(d time.Duration) {
		clkMu.Lock()
		cur = cur.Add(d)
		clkMu.Unlock()
	}

	backend := store.NewMemoryLeaseBackend(nowFn)
	enteredA := make(chan struct{})
	aCancelled := make(chan struct{})
	var workerACalls atomic.Int64

	slowToolA := func(tctx tool.Context, in l3In) tool.Outcome[l3Out] {
		workerACalls.Add(1)
		close(enteredA)
		select {
		case <-tctx.Done():
			close(aCancelled)
			return tool.Fail[l3Out](tool.Failure{Kind: tool.FailureCancelled, Code: "CANCELLED", Message: "fenced worker cancelled"})
		case <-time.After(3 * time.Second):
			return tool.OK(l3Out{ID: in.ID, Result: "stale-A"})
		}
	}
	fastToolB := func(_ tool.Context, in l3In) tool.Outcome[l3Out] {
		return tool.OK(l3Out{ID: in.ID, Result: "fresh-B"})
	}

	wA, gid := buildL3Fixture(t, backend, "worker-A", false, slowToolA, nil)
	wB, _ := buildL3Fixture(t, backend, "worker-B", false, fastToolB, nil)
	defer wA.Shutdown(context.Background())
	defer wB.Shutdown(context.Background())

	resp, err := wA.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"id":"fence-1"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      false,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}

	// Start Worker A with a short heartbeat so it detects fencing quickly.
	ctxA, cancelA := context.WithCancel(context.Background())
	doneA := make(chan struct{})
	go func() {
		defer close(doneA)
		_ = wA.RunWorker(ctxA, runtime.WorkerOptions{
			WorkerID:          "worker-A",
			MaxConcurrentRuns: 1,
			LeaseTTL:          200 * time.Millisecond,
			HeartbeatInterval: 20 * time.Millisecond,
			PollInterval:      10 * time.Millisecond,
		})
	}()

	select {
	case <-enteredA:
	case <-time.After(2 * time.Second):
		t.Fatalf("Worker A never entered tool handler")
	}

	// Advance virtual clock beyond Worker A's lease TTL so Worker B steals the lease and increments owner_epoch.
	advance(5 * time.Minute)
	ctxB, cancelB := context.WithCancel(context.Background())
	doneB := make(chan struct{})
	go func() {
		defer close(doneB)
		_ = wB.RunWorker(ctxB, runtime.WorkerOptions{
			WorkerID:          "worker-B",
			MaxConcurrentRuns: 1,
			LeaseTTL:          30 * time.Second,
			HeartbeatInterval: 10 * time.Second,
			PollInterval:      10 * time.Millisecond,
		})
	}()

	// Worker A's heartbeat must detect ErrStaleOwnerEpoch and cancel Worker A's tool context!
	select {
	case <-aCancelled:
	case <-time.After(2 * time.Second):
		t.Fatalf("stale Worker A context was not cancelled after lease takeover")
	}

	// Worker B must recover and finish the run with its own result.
	deadline := time.Now().Add(3 * time.Second)
	for {
		rec, _ := wB.GetRun(resp.RunID)
		if rec.Status == "succeeded" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Worker B did not finish fenced run; status=%s fail=%+v", rec.Status, rec.Failure)
		}
		time.Sleep(15 * time.Millisecond)
	}
	cancelA()
	cancelB()
	<-doneA
	<-doneB

	finalRec, _ := wB.GetRun(resp.RunID)
	var out l3Out
	_ = json.Unmarshal(finalRec.OutputJSON, &out)
	if out.Result != "fresh-B" {
		t.Fatalf("expected Worker B output fresh-B, got %+v", out)
	}
}
