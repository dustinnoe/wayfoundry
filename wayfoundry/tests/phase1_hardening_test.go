package tests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// -----------------------------------------------------------------------------
// 1.1 Action-Bound Approvals: ToolDefinitionDigest, fail-closed empty digest,
// compatibility check on ResumeNow, changed args/state rejection, loop gates
// -----------------------------------------------------------------------------

type p1MutIn struct {
	Target string `json:"target"`
}
type p1MutOut struct {
	Applied string `json:"applied"`
}
type p1MutState struct {
	Target     string `json:"target"`
	Applied    string `json:"applied"`
	RecordedTS string `json:"recorded_ts"`
	RecordedR  uint64 `json:"recorded_r"`
}
type p1MutFinal struct {
	Applied    string `json:"applied"`
	RecordedTS string `json:"recorded_ts"`
	RecordedR  uint64 `json:"recorded_r"`
}

func TestPhase1_1_ActionBoundApprovals(t *testing.T) {
	// Verify compiler populates ToolRecord.ToolDefinitionDigest.
	dir := createGoldenSampleRepo(t)
	if err := compiler.BootstrapBindings(dir); err != nil {
		t.Fatalf("BootstrapBindings: %v", err)
	}
	unit, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if len(unit.Manifest.Tools) == 0 {
		t.Fatalf("expected tools in golden manifest")
	}
	for _, tr := range unit.Manifest.Tools {
		if !strings.HasPrefix(tr.ToolDefinitionDigest, "sha256:") {
			t.Fatalf("tool %s missing tool_definition_digest: %q", tr.ToolID, tr.ToolDefinitionDigest)
		}
	}
}

var (
	p1ApplyToolRef  = generated.ToolReference[p1MutIn, p1MutOut]("demo/tool/ops/apply/v1")
	p1ArgSwapToggle atomic.Bool
)

func p1ApplyNode(ctx flow.NodeContext, st p1MutState) (p1MutState, error) {
	target := st.Target
	if p1ArgSwapToggle.Load() {
		target = st.Target + "-mutated"
	}
	res := tool.Call(ctx, p1ApplyToolRef, p1MutIn{Target: target})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	v, _ := res.Output()
	st.Applied = v.Applied
	return st, nil
}

func p1ApplyWithClockRandNode(ctx flow.NodeContext, st p1MutState) (p1MutState, error) {
	now, err := ctx.Now("ts")
	if err != nil {
		return st, err
	}
	r, err := ctx.RandomUint64("rnd", 1000000)
	if err != nil {
		return st, err
	}
	st.RecordedTS = now.UTC().Format(time.RFC3339Nano)
	st.RecordedR = r
	res := tool.Call(ctx, p1ApplyToolRef, p1MutIn{Target: st.Target})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	v, _ := res.Output()
	st.Applied = v.Applied
	return st, nil
}

func p1FinishNode(_ flow.NodeContext, st p1MutState) (p1MutFinal, error) {
	return p1MutFinal{Applied: st.Applied, RecordedTS: st.RecordedTS, RecordedR: st.RecordedR}, nil
}

func makeL2Config(appID string) *config.Resolved {
	cfg := config.DefaultL1(appID)
	cfg.Durability = "L2"
	cfg.Application.Durability = "L2"
	cfg.Storage = &config.StorageConfig{
		Metadata:  config.SQLiteMetadataConfig{Kind: "sqlite", Path: "var/wayfoundry/runtime.db"},
		Artifacts: config.FilesystemArtifactsConfig{Kind: "filesystem", Root: "var/wayfoundry/artifacts"},
	}
	return cfg
}

func TestPhase1_1_FailClosedBindingAndReplayTamper(t *testing.T) {
	const gid = "demo/task/p1-approve/v1"
	const tid = "demo/tool/ops/apply/v1"

	var adapterCalls atomic.Int32
	tDef := tool.Write[p1MutIn, p1MutOut](
		func(_ tool.Context, in p1MutIn) tool.Outcome[p1MutOut] {
			adapterCalls.Add(1)
			return tool.OK(p1MutOut{Applied: in.Target})
		},
		tool.Scope("res:{target}"),
	)
	gRef := generated.GraphReference[p1MutIn, p1MutFinal](gid)
	gDef := flow.Task[p1MutIn, p1MutState, p1MutFinal](
		flow.Uses(p1ApplyToolRef),
		flow.Chain(p1ApplyNode, flow.Finish(p1FinishNode)),
	)
	reg, err := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(p1ApplyToolRef, tDef))
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	buildManifest := func(transitions int64) *manifest.ApplicationManifest {
		lim := defaultGraphLimits()
		lim.Transitions = transitions
		return makeManifest("demo", "L2", []manifest.GraphRecord{{
			GraphID: gid, Category: "task", MajorVersion: 1,
			EntryNode: gid + "#p1_apply_node", TerminalNodes: []string{gid + "#p1_finish_node"},
			DeclaredTools:  []string{tid},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#p1_apply_node", Kind: "tool", UsesTool: tid},
				{NodeID: gid + "#p1_finish_node", Kind: "finish"},
			},
			Edges:  []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#p1_apply_node", To: gid + "#p1_finish_node", On: "succeeded"}},
			Limits: lim,
		}}, []manifest.ToolRecord{{
			ToolID: tid, MajorVersion: 1,
			Effects: []string{"write"}, ResourceScopes: []string{"res:{target}"},
			ApprovalRequired: true, RetryPolicy: "never_auto_retry",
		}})
	}

	tmpDir := t.TempDir()
	cfg := makeL2Config("demo")
	clk := &runtime.FixedClock{Current: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)}
	m1 := buildManifest(10)

	rt1, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m1, Registry: reg, Clock: clk})
	if err != nil {
		t.Fatalf("Open rt1: %v", err)
	}
	p1ArgSwapToggle.Store(false)

	// Start run -> pauses at approval with ToolDefinitionDigest populated.
	resp, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"prod-a"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %+v err=%v", resp, err)
	}
	apps, _ := rt1.ListReadyApprovals(resp.RunID)
	if len(apps) != 1 {
		t.Fatalf("expected 1 approval, got %d", len(apps))
	}
	if apps[0].Proposal.ToolDefinitionDigest == "" || apps[0].Proposal.ToolDefinitionDigest != m1.Tools[0].ToolDefinitionDigest {
		t.Fatalf("expected ToolDefinitionDigest %q, got %q", m1.Tools[0].ToolDefinitionDigest, apps[0].Proposal.ToolDefinitionDigest)
	}

	// 1. Empty BindingDigest MUST fail closed with MISSING_BINDING_DIGEST.
	if _, err := rt1.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: "",
		Principal: approverPrincipal, IdempotencyKey: "empty-bind",
	}); err == nil || !strings.Contains(err.Error(), "MISSING_BINDING_DIGEST") {
		t.Fatalf("expected MISSING_BINDING_DIGEST, got %v", err)
	}

	// 2. Changed arguments on replay MUST fail closed with APPROVAL_BINDING_MISMATCH and NEVER invoke adapter!
	p1ArgSwapToggle.Store(true)
	defer p1ArgSwapToggle.Store(false)
	if _, err := rt1.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: apps[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "approve-swap", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval: %v", err)
	}
	runAfterSwap, _ := rt1.GetRun(resp.RunID)
	if runAfterSwap.Status != "failed" || runAfterSwap.Failure == nil || runAfterSwap.Failure.Code != "APPROVAL_BINDING_MISMATCH" {
		t.Fatalf("expected APPROVAL_BINDING_MISMATCH on changed args replay, got status=%s fail=%+v", runAfterSwap.Status, runAfterSwap.Failure)
	}
	if adapterCalls.Load() != 0 {
		t.Fatalf("adapter must NEVER execute when arguments changed after approval; calls=%d", adapterCalls.Load())
	}

	// 3. DecideApproval(..., ResumeNow: true) MUST check run compatibility and refuse incompatible resume!
	p1ArgSwapToggle.Store(false)
	resp2, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"prod-b"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || resp2.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval for run2, got %+v err=%v", resp2, err)
	}
	apps2, _ := rt1.ListReadyApprovals(resp2.RunID)
	_ = rt1.Shutdown(context.Background())

	// Re-open with modified graph definition (changed Limits.Transitions), skipping startup recovery so run2 stays waiting_approval
	// and testing DecideApproval(..., ResumeNow: true) directly!
	m2 := buildManifest(25)
	rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m2, Registry: reg, Clock: clk})
	if err != nil {
		t.Fatalf("Open rt2: %v", err)
	}
	defer rt2.Shutdown(context.Background())
	// Startup recovery already suspended run2 because definition changed, AND DecideApproval(ResumeNow:true) also checks compatibility!
	r2Rec, _ := rt2.GetRun(resp2.RunID)
	if r2Rec.Status != "suspended" {
		t.Fatalf("expected run2 suspended on incompatible startup recovery, got %s", r2Rec.Status)
	}
	_, decErr := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps2[0].ApprovalID, Approve: true, BindingDigest: apps2[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "approve-incompat", ResumeNow: true,
	})
	if decErr == nil || !strings.Contains(decErr.Error(), "INCOMPATIBLE_DEFINITION") {
		t.Fatalf("expected INCOMPATIBLE_DEFINITION on DecideApproval(ResumeNow:true), got %v", decErr)
	}
	if adapterCalls.Load() != 0 {
		t.Fatalf("adapter must NEVER execute on incompatible definition; calls=%d", adapterCalls.Load())
	}
}

// -----------------------------------------------------------------------------
// 1.2 Checkpoint Attempt Continuity: NodeAttempts + ReadyWork, no double
// transition charge, no duplicate node.ready/node.started, deterministic Now/Rand
// -----------------------------------------------------------------------------

func TestPhase1_2_CheckpointAttemptContinuity(t *testing.T) {
	const gid = "demo/task/p1-continuity/v1"
	const tid = "demo/tool/ops/apply/v1"

	tDef := tool.Write[p1MutIn, p1MutOut](
		func(_ tool.Context, in p1MutIn) tool.Outcome[p1MutOut] {
			return tool.OK(p1MutOut{Applied: in.Target})
		},
		tool.Scope("res:{target}"),
	)
	gRef := generated.GraphReference[p1MutIn, p1MutFinal](gid)
	gDef := flow.Task[p1MutIn, p1MutState, p1MutFinal](
		flow.Uses(p1ApplyToolRef),
		flow.Chain(p1ApplyWithClockRandNode, flow.Finish(p1FinishNode)),
	)
	reg, err := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(p1ApplyToolRef, tDef))
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	lim := defaultGraphLimits()
	lim.Transitions = 2 // Exactly 2 nodes! Double-charging on resume would hit TRANSITIONS_EXHAUSTED!
	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#p1_apply_with_clock_rand_node", TerminalNodes: []string{gid + "#p1_finish_node"},
		DeclaredTools:  []string{tid},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p1_apply_with_clock_rand_node", Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#p1_finish_node", Kind: "finish"},
		},
		Edges:  []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#p1_apply_with_clock_rand_node", To: gid + "#p1_finish_node", On: "succeeded"}},
		Limits: lim,
	}}, []manifest.ToolRecord{{
		ToolID: tid, MajorVersion: 1,
		Effects: []string{"write"}, ResourceScopes: []string{"res:{target}"},
		ApprovalRequired: true, RetryPolicy: "never_auto_retry",
	}})

	tmpDir := t.TempDir()
	cfg := makeL2Config("demo")
	clk1 := &runtime.FixedClock{Current: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)}

	rt1, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg, Clock: clk1, RandomSeed: 42})
	if err != nil {
		t.Fatalf("Open rt1: %v", err)
	}
	resp, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"alpha"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %+v err=%v", resp, err)
	}
	apps, _ := rt1.ListReadyApprovals(resp.RunID)
	_ = rt1.Shutdown(context.Background())

	// Inspect raw checkpoint in SQLite to verify NodeAttempts is populated!
	roSt, err := store.OpenSQLite(filepath.Join(tmpDir, "var/wayfoundry/runtime.db"), filepath.Join(tmpDir, "var/wayfoundry/artifacts"), true)
	if err != nil {
		t.Fatalf("OpenSQLite ro: %v", err)
	}
	cp, err := roSt.GetLatestCheckpoint(resp.RunID)
	_ = roSt.Close()
	if err != nil || cp == nil {
		t.Fatalf("GetLatestCheckpoint: cp=%v err=%v", cp, err)
	}
	if len(cp.Scheduler.NodeAttempts) == 0 {
		t.Fatalf("expected populated Scheduler.NodeAttempts in checkpoint, got empty")
	}
	if cp.Scheduler.NodeAttempts[0].Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval attempt snap, got %+v", cp.Scheduler.NodeAttempts[0])
	}

	// Re-open with a DIFFERENT wall clock (+5m) and DIFFERENT RandomSeed (999)!
	// Deterministic replay MUST still return the originally recorded clock & random values from node_values!
	clk2 := &runtime.FixedClock{Current: time.Date(2026, 12, 5, 12, 5, 0, 0, time.UTC)}
	rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg, Clock: clk2, RandomSeed: 999})
	if err != nil {
		t.Fatalf("Open rt2: %v", err)
	}
	defer rt2.Shutdown(context.Background())

	if _, err := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: apps[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "cont-approve-1", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval: %v", err)
	}

	finalRun, err := rt2.GetRun(resp.RunID)
	if err != nil || finalRun.Status != "succeeded" {
		t.Fatalf("expected succeeded (Limits.Transitions=2 must not be double-charged), got status=%s fail=%+v err=%v", finalRun.Status, finalRun.Failure, err)
	}
	if finalRun.BudgetUsed.TransitionsUsed != 2 {
		t.Fatalf("expected TransitionsUsed=2, got %d", finalRun.BudgetUsed.TransitionsUsed)
	}
	var out p1MutFinal
	if err := json.Unmarshal(finalRun.OutputJSON, &out); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if out.RecordedTS != "2026-12-05T12:00:00Z" {
		t.Fatalf("expected replayed original ctx.Now() 2026-12-05T12:00:00Z, got %q", out.RecordedTS)
	}

	// Verify no duplicate node.started / node.ready events for the resumed node!
	evs, _ := rt2.StreamEvents(resp.RunID, 0)
	startedCount := 0
	readyCount := 0
	for _, ev := range evs {
		if ev.Execution.NodeID == gid+"#p1_apply_with_clock_rand_node" {
			if ev.Type == "node.started" {
				startedCount++
			}
			if ev.Type == "node.ready" {
				readyCount++
			}
		}
	}
	if startedCount != 1 || readyCount != 1 {
		t.Fatalf("expected exactly 1 node.ready and 1 node.started across approval resume, got ready=%d started=%d", readyCount, startedCount)
	}
}

// -----------------------------------------------------------------------------
// 1.3 Inline Reconciliation, Backoff Delays, Recovery effect.completed, Model Ceilings
// -----------------------------------------------------------------------------

var p1RecToolRef = generated.ToolReference[p1MutIn, p1MutOut]("demo/tool/ops/reconcile_inline/v1")

func p1RecNode(ctx flow.NodeContext, st p1MutState) (p1MutState, error) {
	res := tool.Call(ctx, p1RecToolRef, p1MutIn{Target: st.Target})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	v, _ := res.Output()
	st.Applied = v.Applied
	return st, nil
}

func TestPhase1_3_InlineReconciliationAndBackoff(t *testing.T) {
	const gid = "demo/task/p1-reconcile/v1"
	const tid = "demo/tool/ops/reconcile_inline/v1"

	// Mode: "reconciled" | "absent_then_ok" | "unknown"
	mode := "reconciled"
	var runCalls, recCalls atomic.Int32

	tDef := tool.Write[p1MutIn, p1MutOut](
		func(_ tool.Context, in p1MutIn) tool.Outcome[p1MutOut] {
			n := runCalls.Add(1)
			if mode == "absent_then_ok" && n >= 2 {
				return tool.OK(p1MutOut{Applied: in.Target + ":retried"})
			}
			return tool.Unknown[p1MutOut](tool.NewFailure("NET_TIMEOUT", tool.FailureTimeout, "timeout after write"))
		},
		tool.Scope("res:{target}"),
		tool.Reconcile[p1MutIn, p1MutOut](func(_ tool.Context, req tool.ReconcileRequest[p1MutIn]) tool.ReconcileResult[p1MutOut] {
			recCalls.Add(1)
			switch mode {
			case "reconciled":
				return tool.Reconciled(tool.OK(p1MutOut{Applied: req.Input.Target + ":reconciled"}))
			case "absent_then_ok":
				return tool.Absent[p1MutOut]()
			default:
				return tool.ReconcileUnknown[p1MutOut](tool.NewFailure("STILL_UNKNOWN", tool.FailureDependency, "remote state ambiguous"))
			}
		}),
	)

	gRef := generated.GraphReference[p1MutIn, p1MutFinal](gid)
	gDef := flow.Task[p1MutIn, p1MutState, p1MutFinal](
		flow.Uses(p1RecToolRef),
		flow.Chain(p1RecNode, flow.Finish(p1FinishNode)),
	)
	reg, err := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(p1RecToolRef, tDef))
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#p1_rec_node", TerminalNodes: []string{gid + "#p1_finish_node"},
		DeclaredTools:  []string{tid},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p1_rec_node", Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#p1_finish_node", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#p1_rec_node", To: gid + "#p1_finish_node", On: "succeeded"}},
	}}, []manifest.ToolRecord{{
		ToolID: tid, MajorVersion: 1,
		Effects: []string{"write"}, ResourceScopes: []string{"res:{target}"},
		ApprovalRequired: false, RetryPolicy: "reconcile",
	}})

	// Waive approval for test so tool runs immediately
	cfg := config.DefaultL1("demo")
	cfg.HasExplicitPolicies = true
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{{
				RuleID: "allow_rec", PrincipalClass: "operator",
				Graphs: []string{gid}, Tools: []string{tid},
				Effects: []string{"write"}, Scopes: []string{"res:*"},
				Environments: []string{"test"}, Actions: []string{"invoke"},
			}},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{{
				RuleID: "waive_rec", RequesterPrincipalClass: "operator",
				Graph: gid, Tool: tid, Effects: []string{"write"}, Scope: "res:*",
				Environment: "test", Action: "invoke", Definition: "current",
				Decision: "trusted_waiver", Validity: "10m",
			}},
		},
	}

	var sleptDelays []time.Duration
	clk := &runtime.FixedClock{Current: time.Date(2026, 12, 5, 13, 0, 0, 0, time.UTC)}
	rt, err := runtime.Open(runtime.OpenOptions{
		Config: cfg, Manifest: m, Registry: reg, Clock: clk,
		RetrySleepFn: func(_ context.Context, d time.Duration) error {
			sleptDelays = append(sleptDelays, d)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	// Case 1: Inline Reconciled -> succeeds without re-running adapter!
	mode = "reconciled"
	runCalls.Store(0)
	recCalls.Store(0)
	r1, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"x"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || r1.Status != "succeeded" {
		t.Fatalf("expected inline Reconciled succeeded, got %+v err=%v", r1, err)
	}
	if runCalls.Load() != 1 || recCalls.Load() != 1 {
		t.Fatalf("expected 1 run + 1 reconcile, got run=%d rec=%d", runCalls.Load(), recCalls.Load())
	}

	// Case 2: Inline Absent -> sleeps deterministic backoff and retries to success!
	mode = "absent_then_ok"
	runCalls.Store(0)
	recCalls.Store(0)
	sleptDelays = nil
	r2, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"y"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || r2.Status != "succeeded" {
		t.Fatalf("expected inline Absent+retry succeeded, got %+v err=%v", r2, err)
	}
	if runCalls.Load() != 2 || recCalls.Load() != 1 {
		t.Fatalf("expected 2 runs + 1 reconcile, got run=%d rec=%d", runCalls.Load(), recCalls.Load())
	}
	if len(sleptDelays) != 1 || sleptDelays[0] < 225*time.Millisecond || sleptDelays[0] > 275*time.Millisecond {
		t.Fatalf("expected 1 deterministic backoff sleep (~250ms ±10%%), got %v", sleptDelays)
	}

	// Case 3: Inline ReconcileUnknown -> outcome_unknown
	mode = "unknown"
	runCalls.Store(0)
	recCalls.Store(0)
	r3, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"z"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || r3.Status != "outcome_unknown" {
		t.Fatalf("expected outcome_unknown, got %+v err=%v", r3, err)
	}
}

type p1ModelView struct {
	Prompt string `json:"prompt"`
}
type p1ModelResp struct {
	Answer string `json:"answer"`
}
type p1ModelState struct {
	Prompt string `json:"prompt"`
	Answer string `json:"answer"`
}
type p1ModelOut struct {
	Answer string `json:"answer"`
}

func p1ModelStep(ctx flow.NodeContext, st p1ModelState) (p1ModelState, error) {
	out, err := model.Structured[p1ModelView, p1ModelResp](ctx, "budgeted", p1ModelView{Prompt: st.Prompt})
	if err != nil {
		return st, err
	}
	st.Answer = out.Answer
	return st, nil
}

func p1ModelFinish(_ flow.NodeContext, st p1ModelState) (p1ModelOut, error) {
	return p1ModelOut{Answer: st.Answer}, nil
}

type p1UsageProvider struct {
	usage model.Usage
}

func (p *p1UsageProvider) Invoke(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
	return model.Response{
		StructuredJSON:    []byte(`{"answer":"ok"}`),
		ProviderRequestID: "req-1",
		Usage:             p.usage,
	}, nil
}

func TestPhase1_3_ModelTokenAndCostCeilings(t *testing.T) {
	const gid = "demo/task/p1-model-ceiling/v1"
	gRef := generated.GraphReference[p1ModelView, p1ModelOut](gid)
	gDef := flow.Task[p1ModelView, p1ModelState, p1ModelOut](
		flow.Models("budgeted"),
		flow.Chain(p1ModelStep, flow.Finish(p1ModelFinish)),
	)
	prov := &p1UsageProvider{}
	reg, err := generated.NewRegistry(
		generated.BindGraph(gRef, gDef),
		generated.BindModelProvider("mock", prov),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#p1_model_step", TerminalNodes: []string{gid + "#p1_model_finish"},
		DeclaredModels: []string{"budgeted"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p1_model_step", Kind: "model", UsesModel: "budgeted"},
			{NodeID: gid + "#p1_model_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#p1_model_step", To: gid + "#p1_model_finish", On: "succeeded"}},
	}}, nil)

	cfg := config.DefaultL1("demo")
	cfg.Models = &config.ModelsConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Profiles: map[string]config.ModelProfile{
			"budgeted": {
				Provider:              "mock",
				Model:                 "mock-1",
				Timeout:               "10s",
				RetryCeiling:          1,
				TokenCeiling:          100,
				CostCeilingMicrounits: 50,
				ResponseContract:      "required",
			},
		},
	}

	rt, err := runtime.Open(runtime.OpenOptions{Config: cfg, Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	// 1. Within ceilings -> succeeds
	prov.usage = model.ProviderUsage(40, 30, 25)
	rOK, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"prompt":"hi"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || rOK.Status != "succeeded" {
		t.Fatalf("expected succeeded within ceilings, got %+v err=%v", rOK, err)
	}

	// 2. Token ceiling exceeded -> fails with MODEL_TOKEN_CEILING_EXCEEDED
	prov.usage = model.ProviderUsage(80, 30, 10)
	rTok, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"prompt":"hi"}`), Principal: opPrincipal, Wait: true,
	})
	recTok, _ := rt.GetRun(rTok.RunID)
	if recTok.Status != "failed" || recTok.Failure == nil || recTok.Failure.Code != "MODEL_TOKEN_CEILING_EXCEEDED" {
		t.Fatalf("expected MODEL_TOKEN_CEILING_EXCEEDED, got status=%s fail=%+v", recTok.Status, recTok.Failure)
	}

	// 3. Cost ceiling exceeded -> fails with MODEL_COST_CEILING_EXCEEDED
	prov.usage = model.ProviderUsage(20, 20, 99)
	rCost, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"prompt":"hi"}`), Principal: opPrincipal, Wait: true,
	})
	recCost, _ := rt.GetRun(rCost.RunID)
	if recCost.Status != "failed" || recCost.Failure == nil || recCost.Failure.Code != "MODEL_COST_CEILING_EXCEEDED" {
		t.Fatalf("expected MODEL_COST_CEILING_EXCEEDED, got status=%s fail=%+v", recCost.Status, recCost.Failure)
	}
}

func TestPhase1_3_RecoveryNeverAutoRetryEmitsEffectCompleted(t *testing.T) {
	const gid = "demo/task/p1-crash-never/v1"
	const tid = "demo/tool/ops/apply/v1"

	tDef := tool.Write[p1MutIn, p1MutOut](
		func(_ tool.Context, in p1MutIn) tool.Outcome[p1MutOut] {
			return tool.OK(p1MutOut{Applied: in.Target})
		},
		tool.Scope("res:{target}"),
		tool.NeverAutoRetry(),
	)
	gRef := generated.GraphReference[p1MutIn, p1MutFinal](gid)
	gDef := flow.Task[p1MutIn, p1MutState, p1MutFinal](
		flow.Uses(p1ApplyToolRef),
		flow.Chain(p1ApplyNode, flow.Finish(p1FinishNode)),
	)
	reg, err := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(p1ApplyToolRef, tDef))
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#p1_apply_node", TerminalNodes: []string{gid + "#p1_finish_node"},
		DeclaredTools:  []string{tid},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p1_apply_node", Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#p1_finish_node", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#p1_apply_node", To: gid + "#p1_finish_node", On: "succeeded"}},
	}}, []manifest.ToolRecord{{
		ToolID: tid, MajorVersion: 1,
		Effects: []string{"write"}, ResourceScopes: []string{"res:{target}"},
		ApprovalRequired: false, RetryPolicy: "never_auto_retry",
	}})

	cfg := makeL2Config("demo")
	cfg.HasExplicitPolicies = true
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{{
				RuleID: "allow_w", PrincipalClass: "operator",
				Graphs: []string{gid}, Tools: []string{tid},
				Effects: []string{"write"}, Scopes: []string{"res:*"},
				Environments: []string{"test"}, Actions: []string{"invoke"},
			}},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{{
				RuleID: "waive_w", RequesterPrincipalClass: "operator",
				Graph: gid, Tool: tid, Effects: []string{"write"}, Scope: "res:*",
				Environment: "test", Action: "invoke", Definition: "current",
				Decision: "trusted_waiver", Validity: "10m",
			}},
		},
	}

	tmpDir := t.TempDir()
	rt1, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
		FaultHook: func(boundary string) error {
			if boundary == "after_adapter_before_commit" {
				return errors.New("simulated hard crash after write")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Open rt1: %v", err)
	}
	resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"disk1"}`), Principal: opPrincipal, Wait: true,
	})
	_ = rt1.Shutdown(context.Background())

	// Restart without fault hook -> startup RecoverAll transitions never_auto_retry op to unknown AND emits effect.completed!
	rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("Open rt2: %v", err)
	}
	defer rt2.Shutdown(context.Background())

	rec, _ := rt2.GetRun(resp.RunID)
	if rec.Status != "outcome_unknown" {
		t.Fatalf("expected outcome_unknown after crash recovery, got %s", rec.Status)
	}
	evs, _ := rt2.StreamEvents(resp.RunID, 0)
	foundEffCompleted := false
	for _, ev := range evs {
		if ev.Type == "effect.completed" && ev.Data["status"] == "unknown" {
			foundEffCompleted = true
			break
		}
	}
	if !foundEffCompleted {
		t.Fatalf("expected explicit effect.completed(status=unknown) event during never_auto_retry recovery")
	}
}

// -----------------------------------------------------------------------------
// 1.5 Per-Graph Version Compatibility Pinning
// -----------------------------------------------------------------------------

func TestPhase1_5_PerGraphCompatibilityPinning(t *testing.T) {
	const gidA = "demo/task/graph-a/v1"
	const gidB = "demo/task/graph-b/v1"
	const tid = "demo/tool/ops/apply/v1"

	tDef := tool.Write[p1MutIn, p1MutOut](
		func(_ tool.Context, in p1MutIn) tool.Outcome[p1MutOut] {
			return tool.OK(p1MutOut{Applied: in.Target})
		},
		tool.Scope("res:{target}"),
	)
	gRefA := generated.GraphReference[p1MutIn, p1MutFinal](gidA)
	gDefA := flow.Task[p1MutIn, p1MutState, p1MutFinal](
		flow.Uses(p1ApplyToolRef),
		flow.Chain(p1ApplyNode, flow.Finish(p1FinishNode)),
	)
	gRefB := generated.GraphReference[chainInput, chainOutput](gidB)
	gDefB := flow.Task[chainInput, chainState, chainOutput](
		flow.Chain(chainPrepare, flow.Finish(chainPresent)),
	)
	reg, err := generated.NewRegistry(
		generated.BindGraph(gRefA, gDefA),
		generated.BindGraph(gRefB, gDefB),
		generated.BindTool(p1ApplyToolRef, tDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	graphARec := func(transitions int64) manifest.GraphRecord {
		lim := defaultGraphLimits()
		lim.Transitions = transitions
		return manifest.GraphRecord{
			GraphID: gidA, Category: "task", MajorVersion: 1,
			EntryNode: gidA + "#p1_apply_node", TerminalNodes: []string{gidA + "#p1_finish_node"},
			DeclaredTools:  []string{tid},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gidA + "#p1_apply_node", Kind: "tool", UsesTool: tid},
				{NodeID: gidA + "#p1_finish_node", Kind: "finish"},
			},
			Edges:  []manifest.EdgeRecord{{EdgeID: gidA + "#edge/a", From: gidA + "#p1_apply_node", To: gidA + "#p1_finish_node", On: "succeeded"}},
			Limits: lim,
		}
	}
	graphBRec := func(transitions int64) manifest.GraphRecord {
		lim := defaultGraphLimits()
		lim.Transitions = transitions
		return manifest.GraphRecord{
			GraphID: gidB, Category: "task", MajorVersion: 1,
			EntryNode: gidB + "#chain_prepare", TerminalNodes: []string{gidB + "#chain_present"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "mode", StateField: "mode"}, {InputField: "text", StateField: "text"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gidB + "#chain_prepare", Kind: "deterministic"},
				{NodeID: gidB + "#chain_present", Kind: "finish"},
			},
			Edges:  []manifest.EdgeRecord{{EdgeID: gidB + "#edge/a", From: gidB + "#chain_prepare", To: gidB + "#chain_present", On: "succeeded"}},
			Limits: lim,
		}
	}
	toolRecs := []manifest.ToolRecord{{
		ToolID: tid, MajorVersion: 1,
		Effects: []string{"write"}, ResourceScopes: []string{"res:{target}"},
		ApprovalRequired: true, RetryPolicy: "never_auto_retry",
	}}

	tmpDir := t.TempDir()
	clk := &runtime.FixedClock{Current: time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC)}
	cfg1 := makeL2Config("demo")
	m1 := makeManifest("demo", "L2", []manifest.GraphRecord{graphARec(10), graphBRec(10)}, toolRecs)

	rt1, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg1, Manifest: m1, Registry: reg, Clock: clk})
	if err != nil {
		t.Fatalf("Open rt1: %v", err)
	}
	p1ArgSwapToggle.Store(false)
	respA, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gidA, InputJSON: []byte(`{"target":"untouched"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || respA.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %+v err=%v", respA, err)
	}
	appsA, _ := rt1.ListReadyApprovals(respA.RunID)
	_ = rt1.Shutdown(context.Background())

	// Edit ONLY unrelated Graph B (different Transitions) AND add an unrelated model profile & unrelated policy grant!
	m2 := makeManifest("demo", "L2", []manifest.GraphRecord{graphARec(10), graphBRec(99)}, toolRecs)
	if m2.DefinitionDigest == m1.DefinitionDigest {
		t.Fatalf("expected app-wide DefinitionDigest to differ after editing Graph B")
	}
	cfg2 := makeL2Config("demo")
	cfg2.Models = &config.ModelsConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Profiles: map[string]config.ModelProfile{
			"unrelated_profile": {
				Provider: "mock", Model: "m1", Timeout: "10s",
				RetryCeiling: 0, TokenCeiling: 1000, CostCeilingMicrounits: 0, ResponseContract: "required",
			},
		},
	}
	cfg2.Policies.Authorization.Grants = append(cfg2.Policies.Authorization.Grants, config.AuthorizationGrant{
		RuleID: "unrelated_b_grant", PrincipalClass: "operator",
		Graphs: []string{gidB}, Tools: []string{"demo/tool/other/read/v1"},
		Effects: []string{"read"}, Scopes: []string{"other:*"},
		Environments: []string{"test"}, Actions: []string{"invoke"},
	})
	cfg2.ConfigurationDigest = canon.DigestBytes([]byte("changed-app-wide-config"))

	// Re-open with m2 + cfg2 -> paused run of untouched Graph A MUST recover & resume cleanly!
	rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg2, Manifest: m2, Registry: reg, Clock: clk})
	if err != nil {
		t.Fatalf("Open rt2: %v", err)
	}
	recAfterUnrelated, _ := rt2.GetRun(respA.RunID)
	if recAfterUnrelated.Status != "waiting_approval" {
		t.Fatalf("editing unrelated Graph B/policy must NOT suspend Graph A run; got %s (fail=%+v)", recAfterUnrelated.Status, recAfterUnrelated.Failure)
	}
	if _, err := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: appsA[0].ApprovalID, Approve: true, BindingDigest: appsA[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "per-graph-ok", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval after unrelated edit: %v", err)
	}
	recDone, _ := rt2.GetRun(respA.RunID)
	if recDone.Status != "succeeded" {
		t.Fatalf("expected Graph A to succeed after unrelated edits, got %s", recDone.Status)
	}

	// Now pause another run of Graph A and edit Graph A itself -> MUST suspend as INCOMPATIBLE_DEFINITION!
	respA2, _ := rt2.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gidA, InputJSON: []byte(`{"target":"edited"}`), Principal: opPrincipal, Wait: true,
	})
	_ = rt2.Shutdown(context.Background())

	m3 := makeManifest("demo", "L2", []manifest.GraphRecord{graphARec(42), graphBRec(99)}, toolRecs)
	rt3, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg2, Manifest: m3, Registry: reg, Clock: clk})
	if err != nil {
		t.Fatalf("Open rt3: %v", err)
	}
	defer rt3.Shutdown(context.Background())
	recEdited, _ := rt3.GetRun(respA2.RunID)
	if recEdited.Status != "suspended" || recEdited.Failure == nil || recEdited.Failure.Code != "INCOMPATIBLE_DEFINITION" {
		t.Fatalf("expected Graph A run suspended (INCOMPATIBLE_DEFINITION) after editing Graph A, got status=%s fail=%+v", recEdited.Status, recEdited.Failure)
	}
	if _, err := rt3.ResumeRun(context.Background(), respA2.RunID); err == nil || !strings.Contains(err.Error(), "INCOMPATIBLE_DEFINITION") {
		t.Fatalf("expected ResumeRun to fail with INCOMPATIBLE_DEFINITION, got %v", err)
	}
}

// -----------------------------------------------------------------------------
// 1.6 Governance-Explaining Compiler Diagnostics
// -----------------------------------------------------------------------------

func TestPhase1_6_GovernanceExplainingCompilerDiagnostics(t *testing.T) {
	dir := createGoldenSampleRepo(t)
	// Add a Write tool under app/tools/github/update_issue/v1
	writeTestFile(t, dir, "app/tools/github/update_issue/v1/contract.go", `package updateissue

type Input struct {
	Repository string `+"`json:\"repository\" validate:\"required,max=100\"`"+`
	Label      string `+"`json:\"label\" validate:\"required,max=50\"`"+`
}

type Output struct {
	Updated bool `+"`json:\"updated\"`"+`
}
`)
	writeTestFile(t, dir, "app/tools/github/update_issue/v1/tool.go", `package updateissue

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("repo:{repository}"),
)

func Run(_ tool.Context, _ Input) tool.Outcome[Output] {
	return tool.OK(Output{Updated: true})
}
`)
	if err := compiler.BootstrapBindings(dir); err != nil {
		t.Fatalf("BootstrapBindings: %v", err)
	}

	// Introduce TWO simultaneous architectural violations in two different graphs:
	// 1) Orchestrator declaring a tool (WF-CATEGORY-001)
	// 2) ContextGraph declaring a Write tool (WF-CATEGORY-002)
	writeTestFile(t, dir, "app/orchestrators/issue_triage/v1/graph.go", `package issuetriage

import (
	evidencesearch "example.com/sampleapp/internal/wayfoundrygen/bindings/contexts/evidence_search/v1"
	searchcode "example.com/sampleapp/internal/wayfoundrygen/bindings/tools/search/code/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.Orchestrator[Input, State, Output](
	flow.Uses(searchcode.V1),
	flow.Chain(
		flow.Call(GatherEvidence, evidencesearch.V1).Reduce(MergeEvidence),
		flow.Finish(Summarize),
	),
)
`)
	writeTestFile(t, dir, "app/contexts/evidence_search/v1/graph.go", `package evidencesearch

import (
	updateissue "example.com/sampleapp/internal/wayfoundrygen/bindings/tools/github/update_issue/v1"
	searchcode "example.com/sampleapp/internal/wayfoundrygen/bindings/tools/search/code/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.ContextGraph[Input, State, Output](
	flow.Uses(searchcode.V1, updateissue.V1),
	flow.Models("ranker"),
	flow.Chain(SearchCode, RankEvidence, flow.Finish(ProjectEvidence)),
)
`)

	_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
	if err == nil {
		t.Fatalf("expected compile error for architectural violations")
	}
	var ce *compiler.CompileError
	if !errors.As(err, &ce) {
		t.Fatalf("expected *compiler.CompileError, got %T: %v", err, err)
	}
	var foundCat1, foundCat2 bool
	for _, d := range ce.Diagnostics {
		if d.Path == "app" || d.Line == 0 || d.Column == 0 {
			t.Fatalf("diagnostic lacks exact file:line:col: %+v", d)
		}
		if d.Hint == "" {
			t.Fatalf("diagnostic lacks actionable remediation hint: %+v", d)
		}
		if d.RequirementID == "WF-CATEGORY-001" && strings.HasSuffix(d.Path, "app/orchestrators/issue_triage/v1/graph.go") {
			foundCat1 = true
		}
		if d.RequirementID == "WF-CATEGORY-002" && strings.HasSuffix(d.Path, "app/contexts/evidence_search/v1/graph.go") {
			foundCat2 = true
		}
	}
	if !foundCat1 || !foundCat2 {
		t.Fatalf("expected BOTH WF-CATEGORY-001 and WF-CATEGORY-002 diagnostics in single compile pass; got:\n%s", ce.Error())
	}
	// Verify formatted output includes human-readable hint lines
	if !strings.Contains(ce.Error(), "hint:") {
		t.Fatalf("expected formatted error to include hint:, got:\n%s", ce.Error())
	}
	_ = fmt.Sprintf("verified %d diagnostics", len(ce.Diagnostics))
}

type p1LoopGateIn struct {
	Max int `json:"max"`
}
type p1LoopGateState struct {
	Max  int `json:"max"`
	Iter int `json:"iter"`
}
type p1LoopGateOut struct {
	Iters int `json:"iters"`
}

func p1LoopBump(_ flow.NodeContext, st p1LoopGateState) (p1LoopGateState, error) {
	st.Iter++
	return st, nil
}
func p1LoopApprove(_ flow.NodeContext, st p1LoopGateState) (flow.ApprovalRequest[map[string]any], error) {
	return flow.ApprovalRequest[map[string]any]{
		Summary:        fmt.Sprintf("Approve iteration %d", st.Iter),
		Preview:        map[string]any{"iter": st.Iter},
		ExpiresAfterMS: 600000,
	}, nil
}
func p1LoopDecide(_ flow.NodeContext, st p1LoopGateState) (flow.Route, error) {
	if st.Iter < st.Max {
		return flow.Route("again"), nil
	}
	return flow.Route("done"), nil
}
func p1LoopFinish(_ flow.NodeContext, st p1LoopGateState) (p1LoopGateOut, error) {
	return p1LoopGateOut{Iters: st.Iter}, nil
}

func TestPhase1_1_WorkflowApprovalGateLoopAndBinding(t *testing.T) {
	const gid = "demo/task/p1-loop-approve/v1"
	gRef := generated.GraphReference[p1LoopGateIn, p1LoopGateOut](gid)
	gDef := flow.Task[p1LoopGateIn, p1LoopGateState, p1LoopGateOut](
		flow.Edges(
			flow.StartAt(p1LoopBump),
			flow.Edge(p1LoopBump, flow.Approve(p1LoopApprove)),
			flow.Edge(flow.Approve(p1LoopApprove), flow.Router(p1LoopDecide)).OnOutcome("approved"),
			flow.Edge(flow.Router(p1LoopDecide), p1LoopBump).Route("again"),
			flow.Edge(flow.Router(p1LoopDecide), flow.Finish(p1LoopFinish)).Default(),
		),
		flow.Loop("approve_loop").Header(p1LoopBump).MaxVisits(5),
	)
	reg, err := generated.NewRegistry(generated.BindGraph(gRef, gDef))
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#p1_loop_bump", TerminalNodes: []string{gid + "#p1_loop_finish"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "max", StateField: "max"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p1_loop_bump", Kind: "deterministic"},
			{NodeID: gid + "#p1_loop_approve", Kind: "approval"},
			{NodeID: gid + "#p1_loop_decide", Kind: "router"},
			{NodeID: gid + "#p1_loop_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: gid + "#edge/a", From: gid + "#p1_loop_bump", To: gid + "#p1_loop_approve", On: "succeeded"},
			{EdgeID: gid + "#edge/b", From: gid + "#p1_loop_approve", To: gid + "#p1_loop_decide", On: "approved"},
			{EdgeID: gid + "#edge/c", From: gid + "#p1_loop_decide", To: gid + "#p1_loop_bump", On: "route", RouteKey: "again"},
			{EdgeID: gid + "#edge/d", From: gid + "#p1_loop_decide", To: gid + "#p1_loop_finish", On: "default"},
		},
		Loops: []manifest.LoopRecord{{LoopID: "approve_loop", Header: gid + "#p1_loop_bump", MaxVisits: 5}},
	}}, nil)

	tmpDir := t.TempDir()
	cfg := makeL2Config("demo")
	clk := &runtime.FixedClock{Current: time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)}
	rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg, Clock: clk})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	// Iteration 1 pauses at workflow approval gate.
	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"max":2}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval iter 1, got %+v err=%v", resp, err)
	}
	apps1, _ := rt.ListReadyApprovals(resp.RunID)
	if len(apps1) != 1 {
		t.Fatalf("expected 1 pending approval iter 1, got %d", len(apps1))
	}

	// Approve iteration 1 -> loops to iteration 2 and MUST request a NEW approval (not reuse iter 1)!
	if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps1[0].ApprovalID, Approve: true, BindingDigest: apps1[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "loop-app-1", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval iter 1: %v", err)
	}
	rMid, _ := rt.GetRun(resp.RunID)
	if rMid.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval on iteration 2 (must not silently reuse iter 1 approval), got %s", rMid.Status)
	}
	apps2, _ := rt.ListReadyApprovals(resp.RunID)
	if len(apps2) != 1 || apps2[0].ApprovalID == apps1[0].ApprovalID {
		t.Fatalf("expected distinct pending approval for iter 2, got %+v", apps2)
	}

	// Approve iteration 2 -> finishes cleanly!
	if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps2[0].ApprovalID, Approve: true, BindingDigest: apps2[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "loop-app-2", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval iter 2: %v", err)
	}
	rDone, _ := rt.GetRun(resp.RunID)
	if rDone.Status != "succeeded" {
		t.Fatalf("expected succeeded after iter 2 approval, got %s fail=%+v", rDone.Status, rDone.Failure)
	}
}

var p1IdemToolRef = generated.ToolReference[p1MutIn, p1MutOut]("demo/tool/ops/idem_inline/v1")

func p1IdemNode(ctx flow.NodeContext, st p1MutState) (p1MutState, error) {
	res := tool.Call(ctx, p1IdemToolRef, p1MutIn{Target: st.Target})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	v, _ := res.Output()
	st.Applied = v.Applied
	return st, nil
}

func TestPhase1_3_IdempotencyKeyInlineUnknownRetry(t *testing.T) {
	const gid = "demo/task/p1-idem-inline/v1"
	const tid = "demo/tool/ops/idem_inline/v1"

	var attempts atomic.Int32
	var seenKeys []string
	tDef := tool.Write[p1MutIn, p1MutOut](
		func(tctx tool.Context, in p1MutIn) tool.Outcome[p1MutOut] {
			k, _ := tctx.IdempotencyKey()
			seenKeys = append(seenKeys, k)
			if attempts.Add(1) == 1 {
				return tool.Unknown[p1MutOut](tool.NewFailure("NET_DROP", tool.FailureTimeout, "connection dropped"))
			}
			return tool.OK(p1MutOut{Applied: in.Target + ":" + k})
		},
		tool.Scope("res:{target}"),
		tool.Idempotency(func(in p1MutIn) string { return "idem-" + in.Target }),
	)
	gRef := generated.GraphReference[p1MutIn, p1MutFinal](gid)
	gDef := flow.Task[p1MutIn, p1MutState, p1MutFinal](
		flow.Uses(p1IdemToolRef),
		flow.Chain(p1IdemNode, flow.Finish(p1FinishNode)),
	)
	reg, err := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(p1IdemToolRef, tDef))
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#p1_idem_node", TerminalNodes: []string{gid + "#p1_finish_node"},
		DeclaredTools:  []string{tid},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p1_idem_node", Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#p1_finish_node", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#p1_idem_node", To: gid + "#p1_finish_node", On: "succeeded"}},
	}}, []manifest.ToolRecord{{
		ToolID: tid, MajorVersion: 1,
		Effects: []string{"write"}, ResourceScopes: []string{"res:{target}"},
		ApprovalRequired: false, RetryPolicy: "idempotency_key",
	}})

	cfg := config.DefaultL1("demo")
	cfg.HasExplicitPolicies = true
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{{
				RuleID: "allow_idem", PrincipalClass: "operator",
				Graphs: []string{gid}, Tools: []string{tid},
				Effects: []string{"write"}, Scopes: []string{"res:*"},
				Environments: []string{"test"}, Actions: []string{"invoke"},
			}},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{{
				RuleID: "waive_idem", RequesterPrincipalClass: "operator",
				Graph: gid, Tool: tid, Effects: []string{"write"}, Scope: "res:*",
				Environment: "test", Action: "invoke", Definition: "current",
				Decision: "trusted_waiver", Validity: "10m",
			}},
		},
	}

	var slept int
	rt, err := runtime.Open(runtime.OpenOptions{
		Config: cfg, Manifest: m, Registry: reg,
		RetrySleepFn: func(_ context.Context, _ time.Duration) error {
			slept++
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"target":"k1"}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || resp.Status != "succeeded" {
		t.Fatalf("expected inline idempotency_key retry to succeed, got %+v err=%v", resp, err)
	}
	if attempts.Load() != 2 || slept != 1 {
		t.Fatalf("expected 2 attempts and 1 backoff sleep, got attempts=%d slept=%d", attempts.Load(), slept)
	}
	if len(seenKeys) != 2 || seenKeys[0] != "idem-k1" || seenKeys[1] != "idem-k1" {
		t.Fatalf("expected identical idempotency key across retry, got %v", seenKeys)
	}
}
