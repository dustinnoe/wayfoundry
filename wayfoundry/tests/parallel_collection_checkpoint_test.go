package tests

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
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

type p3WriteIn struct {
	Target string `json:"target"`
	Value  string `json:"value"`
}
type p3WriteOut struct {
	Written string `json:"written"`
}
type p3ParInput struct {
	ScopeA string `json:"scope_a"`
	ScopeB string `json:"scope_b"`
}
type p3ParState struct {
	p3ParInput
	BranchA string   `json:"branch_a"`
	BranchB string   `json:"branch_b"`
	Merged  []string `json:"merged"`
}
type p3ParOutput struct {
	Merged []string `json:"merged"`
}

var (
	p3ToolAutoRef = generated.ToolReference[p3WriteIn, p3WriteOut]("demo/tool/p3/auto_write/v1")
	p3ToolGateRef = generated.ToolReference[p3WriteIn, p3WriteOut]("demo/tool/p3/gated_write/v1")
)

func p3ParFork(_ flow.NodeContext, st p3ParState) (p3ParState, error) { return st, nil }

func p3BranchAuto(ctx flow.NodeContext, st p3ParState) (p3ParState, error) {
	res := tool.Call(ctx, p3ToolAutoRef, p3WriteIn{Target: st.ScopeA, Value: "A-done"})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.BranchA = out.Written
	return st, nil
}

func p3BranchGated(ctx flow.NodeContext, st p3ParState) (p3ParState, error) {
	res := tool.Call(ctx, p3ToolGateRef, p3WriteIn{Target: st.ScopeB, Value: "B-done"})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.BranchB = out.Written
	return st, nil
}

var p3SlowBranchGate atomic.Pointer[chan struct{}]

func p3BranchSlowAuto(ctx flow.NodeContext, st p3ParState) (p3ParState, error) {
	if chPtr := p3SlowBranchGate.Load(); chPtr != nil {
		select {
		case <-*chPtr:
		case <-time.After(5 * time.Second):
		}
	}
	res := tool.Call(ctx, p3ToolAutoRef, p3WriteIn{Target: st.ScopeB, Value: "B-done"})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.BranchB = out.Written
	return st, nil
}

func p3ParJoin(_ flow.NodeContext, br flow.Branches[p3ParState]) (p3ParState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		if i == 0 {
			st.BranchA = bs.BranchA
			st.Merged = append(st.Merged, bs.BranchA)
		} else {
			st.BranchB = bs.BranchB
			st.Merged = append(st.Merged, bs.BranchB)
		}
	}
	return st, nil
}

func p3ParFinish(_ flow.NodeContext, st p3ParState) (p3ParOutput, error) {
	return p3ParOutput{Merged: st.Merged}, nil
}

func buildP3ParallelFixture(
	t *testing.T,
	dir string,
	branchBName string,
	branchBFn func(flow.NodeContext, p3ParState) (p3ParState, error),
	autoCalls, gatedCalls *atomic.Int64,
	requireApprovalForAuto bool,
	faultHook runtime.FaultHook,
) (*runtime.Runtime, string, *config.Resolved, *manifest.ApplicationManifest, generated.Registry) {
	t.Helper()
	const gid = "demo/task/p3-parallel/v1"
	const autoTID = "demo/tool/p3/auto_write/v1"
	const gatedTID = "demo/tool/p3/gated_write/v1"

	autoTool := tool.Write[p3WriteIn, p3WriteOut](
		func(_ tool.Context, in p3WriteIn) tool.Outcome[p3WriteOut] {
			autoCalls.Add(1)
			return tool.OK(p3WriteOut{Written: in.Value})
		},
		tool.Scope("ticket:{target}"),
		tool.Idempotency(func(in p3WriteIn) string { return "auto-" + in.Target + "-" + in.Value }),
	)
	gatedTool := tool.Write[p3WriteIn, p3WriteOut](
		func(_ tool.Context, in p3WriteIn) tool.Outcome[p3WriteOut] {
			gatedCalls.Add(1)
			return tool.OK(p3WriteOut{Written: in.Value})
		},
		tool.Scope("ticket:{target}"),
		tool.Idempotency(func(in p3WriteIn) string { return "gated-" + in.Target + "-" + in.Value }),
	)

	gRef := generated.GraphReference[p3ParInput, p3ParOutput](gid)
	gDef := flow.Task[p3ParInput, p3ParState, p3ParOutput](
		flow.Uses(p3ToolAutoRef, p3ToolGateRef),
		flow.Edges(
			flow.StartAt(p3ParFork),
			flow.Edge(p3ParJoin, flow.Finish(p3ParFinish)),
		),
		flow.Parallel("writers", p3ParFork, p3BranchAuto, branchBFn).
			IndependentEffects().
			Join(p3ParJoin),
	)

	reg, err := generated.NewRegistry(
		generated.BindTool(p3ToolAutoRef, autoTool, nil),
		generated.BindTool(p3ToolGateRef, gatedTool, nil),
		generated.BindGraph(gRef, gDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#p3_par_fork",
		TerminalNodes:  []string{gid + "#p3_par_finish"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "scope_a", StateField: "scope_a"}, {InputField: "scope_b", StateField: "scope_b"}}},
		DeclaredTools:  []string{autoTID, gatedTID},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p3_par_fork", Kind: "deterministic"},
			{NodeID: gid + "#p3_branch_auto", Kind: "tool"},
			{NodeID: gid + "#" + branchBName, Kind: "tool"},
			{NodeID: gid + "#p3_par_join", Kind: "join"},
			{NodeID: gid + "#p3_par_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: "e1", From: gid + "#p3_par_fork", To: gid + "#p3_branch_auto", On: "succeeded"},
			{EdgeID: "e2", From: gid + "#p3_par_fork", To: gid + "#" + branchBName, On: "succeeded"},
			{EdgeID: "e3", From: gid + "#p3_branch_auto", To: gid + "#p3_par_join", On: "succeeded"},
			{EdgeID: "e4", From: gid + "#" + branchBName, To: gid + "#p3_par_join", On: "succeeded"},
			{EdgeID: "e5", From: gid + "#p3_par_join", To: gid + "#p3_par_finish", On: "succeeded"},
		},
		ParallelGroups: []manifest.ParallelGroupRecord{{
			GroupID:          gid + "#parallel/writers",
			ForkNode:         gid + "#p3_par_fork",
			BranchEntryNodes: []string{gid + "#p3_branch_auto", gid + "#" + branchBName},
			JoinNode:         gid + "#p3_par_join",
			EffectMode:       "declared_independent",
		}},
	}}, []manifest.ToolRecord{
		{ToolID: autoTID, InputSchema: "demo/contract/t/in/v1", OutputSchema: "demo/contract/t/out/v1", Effects: []string{"write"}, ResourceScopes: []string{"ticket:{target}"}, RetryPolicy: "idempotency_key", ToolDefinitionDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		{ToolID: gatedTID, InputSchema: "demo/contract/t/in/v1", OutputSchema: "demo/contract/t/out/v1", Effects: []string{"write"}, ResourceScopes: []string{"ticket:{target}"}, RetryPolicy: "idempotency_key", ToolDefinitionDigest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
	})

	cfg := config.DefaultL1("demo")
	cfg.Durability = "L2"
	cfg.Environment = "development"
	cfg.Storage = &config.StorageConfig{
		Metadata:  config.SQLiteMetadataConfig{Kind: "sqlite", Path: "var/wayfoundry/runtime.db"},
		Artifacts: config.FilesystemArtifactsConfig{Kind: "filesystem", Root: "var/wayfoundry/artifacts"},
	}
	cfg.HasExplicitPolicies = true
	approvalRules := []config.ApprovalRule{{
		RuleID:                  "require_gated",
		RequesterPrincipalClass: "operator",
		DeciderPrincipalClasses: []string{"approver"},
		Graph:                   gid,
		Tool:                    gatedTID,
		Effects:                 []string{"write"},
		Scope:                   "ticket:*",
		Environment:             "development",
		Action:                  "invoke",
		Definition:              "current",
		Decision:                "required",
		Validity:                "1h",
	}}
	if !requireApprovalForAuto {
		approvalRules = append([]config.ApprovalRule{{
			RuleID:                  "waive_auto",
			RequesterPrincipalClass: "operator",
			Graph:                   gid,
			Tool:                    autoTID,
			Effects:                 []string{"write"},
			Scope:                   "ticket:*",
			Environment:             "development",
			Action:                  "invoke",
			Definition:              "current",
			Decision:                "trusted_waiver",
			Validity:                "1h",
		}}, approvalRules...)
	} else {
		approvalRules = append(approvalRules, config.ApprovalRule{
			RuleID:                  "require_auto",
			RequesterPrincipalClass: "operator",
			DeciderPrincipalClasses: []string{"approver"},
			Graph:                   gid,
			Tool:                    autoTID,
			Effects:                 []string{"write"},
			Scope:                   "ticket:*",
			Environment:             "development",
			Action:                  "invoke",
			Definition:              "current",
			Decision:                "required",
			Validity:                "1h",
		})
	}
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{
				{
					RuleID:         "allow_op_invoke",
					PrincipalClass: "operator",
					Graphs:         []string{gid},
					Tools:          []string{autoTID, gatedTID},
					Effects:        []string{"write"},
					Scopes:         []string{"ticket:*"},
					Environments:   []string{"development"},
					Actions:        []string{"invoke"},
				},
				{
					RuleID:         "allow_rev_approve",
					PrincipalClass: "approver",
					Graphs:         []string{gid},
					Tools:          []string{autoTID, gatedTID},
					Effects:        []string{"write"},
					Scopes:         []string{"ticket:*"},
					Environments:   []string{"development"},
					Actions:        []string{"approve"},
				},
			},
		},
		Approval: config.ApprovalPolicy{Default: "required", Rules: approvalRules},
	}

	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:  dir,
		Config:    cfg,
		Manifest:  m,
		Registry:  reg,
		FaultHook: faultHook,
	})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	return rt, gid, cfg, m, reg
}

func TestPhase3_2_ParallelSettledBranchNotReexecutedOnApprovalResume(t *testing.T) {
	dir := t.TempDir()
	var autoCalls, gatedCalls atomic.Int64
	rt, gid, _, _, _ := buildP3ParallelFixture(t, dir, "p3_branch_gated", p3BranchGated, &autoCalls, &gatedCalls, false, nil)
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"scope_a":"1","scope_b":"2"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	if resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %s", resp.Status)
	}
	if autoCalls.Load() != 1 || gatedCalls.Load() != 0 {
		t.Fatalf("before approval: expected autoCalls=1 gatedCalls=0, got %d/%d", autoCalls.Load(), gatedCalls.Load())
	}

	apps, err := rt.ListReadyApprovals(resp.RunID)
	if err != nil || len(apps) != 1 {
		t.Fatalf("expected 1 pending approval, got %d err=%v", len(apps), err)
	}

	_, err = rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     apps[0].ApprovalID,
		Approve:        true,
		BindingDigest:  apps[0].BindingDigest,
		Principal:      runtime.Principal{PrincipalID: "user:rev", PrincipalClass: "approver"},
		IdempotencyKey: "ap-b-1",
		ResumeNow:      true,
	})
	if err != nil {
		t.Fatalf("DecideApproval: %v", err)
	}

	rec, err := rt.GetRun(resp.RunID)
	if err != nil || rec.Status != "succeeded" {
		t.Fatalf("expected succeeded, got status=%s fail=%+v err=%v", rec.Status, rec.Failure, err)
	}
	if autoCalls.Load() != 1 {
		t.Fatalf("settled branch A was re-executed on resume! autoCalls=%d", autoCalls.Load())
	}
	if gatedCalls.Load() != 1 {
		t.Fatalf("expected gatedCalls=1, got %d", gatedCalls.Load())
	}
	var out p3ParOutput
	_ = json.Unmarshal(rec.OutputJSON, &out)
	if len(out.Merged) != 2 || out.Merged[0] != "A-done" || out.Merged[1] != "B-done" {
		t.Fatalf("expected declaration-order join [A-done B-done], got %+v", out.Merged)
	}
}

func TestPhase3_2_ParallelMultiBranchConcurrentApprovals(t *testing.T) {
	dir := t.TempDir()
	var autoCalls, gatedCalls atomic.Int64
	rt, gid, _, _, _ := buildP3ParallelFixture(t, dir, "p3_branch_gated", p3BranchGated, &autoCalls, &gatedCalls, true, nil)
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"scope_a":"10","scope_b":"20"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	if resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %s", resp.Status)
	}

	apps, err := rt.ListReadyApprovals(resp.RunID)
	if err != nil || len(apps) != 2 {
		t.Fatalf("expected 2 concurrent pending approvals, got %d err=%v", len(apps), err)
	}

	// Approve first branch and resume: first branch settles, run remains waiting_approval for second.
	_, err = rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     apps[0].ApprovalID,
		Approve:        true,
		BindingDigest:  apps[0].BindingDigest,
		Principal:      runtime.Principal{PrincipalID: "user:rev", PrincipalClass: "approver"},
		IdempotencyKey: "multi-ap-1",
		ResumeNow:      true,
	})
	if err != nil {
		t.Fatalf("DecideApproval 1: %v", err)
	}
	midRun, _ := rt.GetRun(resp.RunID)
	if midRun.Status != "waiting_approval" {
		t.Fatalf("expected run to remain waiting_approval while second branch is pending, got %s", midRun.Status)
	}
	remApps, _ := rt.ListReadyApprovals(resp.RunID)
	if len(remApps) != 1 || remApps[0].ApprovalID != apps[1].ApprovalID {
		t.Fatalf("expected only second approval pending, got %+v", remApps)
	}
	if autoCalls.Load()+gatedCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 branch tool executed after first approval, got auto=%d gated=%d", autoCalls.Load(), gatedCalls.Load())
	}

	// Approve second branch and resume: first branch must NOT re-execute, second completes, Join succeeds.
	_, err = rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     apps[1].ApprovalID,
		Approve:        true,
		BindingDigest:  apps[1].BindingDigest,
		Principal:      runtime.Principal{PrincipalID: "user:rev", PrincipalClass: "approver"},
		IdempotencyKey: "multi-ap-2",
		ResumeNow:      true,
	})
	if err != nil {
		t.Fatalf("DecideApproval 2: %v", err)
	}
	finalRun, _ := rt.GetRun(resp.RunID)
	if finalRun.Status != "succeeded" {
		t.Fatalf("expected succeeded after both approvals, got %s fail=%+v", finalRun.Status, finalRun.Failure)
	}
	if autoCalls.Load() != 1 || gatedCalls.Load() != 1 {
		t.Fatalf("expected each branch tool executed exactly once, got auto=%d gated=%d", autoCalls.Load(), gatedCalls.Load())
	}
}

func TestPhase3_2_ParallelScopeOverlapPreservedAcrossResume(t *testing.T) {
	dir := t.TempDir()
	var autoCalls, gatedCalls atomic.Int64
	rt, gid, _, _, _ := buildP3ParallelFixture(t, dir, "p3_branch_gated", p3BranchGated, &autoCalls, &gatedCalls, false, nil)
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"scope_a":"99","scope_b":"99"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	if resp.Status == "waiting_approval" {
		apps, _ := rt.ListReadyApprovals(resp.RunID)
		if len(apps) > 0 {
			_, _ = rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
				ApprovalID:     apps[0].ApprovalID,
				Approve:        true,
				BindingDigest:  apps[0].BindingDigest,
				Principal:      runtime.Principal{PrincipalID: "user:rev", PrincipalClass: "approver"},
				IdempotencyKey: "overlap-ap",
				ResumeNow:      true,
			})
		}
	}
	rec, _ := rt.GetRun(resp.RunID)
	if rec.Status != "failed" {
		t.Fatalf("expected overlapping parallel scopes to fail across resume, got %s", rec.Status)
	}
}

func TestPhase3_2_ParallelCrashRecoverySkipsSettledBranch(t *testing.T) {
	dir := t.TempDir()
	var autoCalls, gatedCalls atomic.Int64
	var cpCount atomic.Int64
	gate := make(chan struct{})
	var closeGateOnce sync.Once
	releaseGate := func() { closeGateOnce.Do(func() { close(gate) }) }
	p3SlowBranchGate.Store(&gate)
	t.Cleanup(func() {
		releaseGate()
		p3SlowBranchGate.Store(nil)
	})

	crashOnce := func(boundary string) error {
		if boundary == "after_checkpoint_commit" {
			if autoCalls.Load() == 1 && cpCount.Add(1) == 2 {
				releaseGate()
				return errors.New("simulated crash mid-parallel")
			}
		}
		return nil
	}

	rt1, gid, cfg, m, reg := buildP3ParallelFixture(t, dir, "p3_branch_slow_auto", p3BranchSlowAuto, &autoCalls, &gatedCalls, false, crashOnce)
	resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"scope_a":"1","scope_b":"2"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      true,
	})
	releaseGate()
	_ = rt1.Shutdown(context.Background())

	rt2, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: dir,
		Config:   cfg,
		Manifest: m,
		Registry: reg,
	})
	if err != nil {
		t.Fatalf("reopen runtime: %v", err)
	}
	defer rt2.Shutdown(context.Background())

	rec, err := rt2.ResumeRun(context.Background(), resp.RunID)
	if err != nil {
		t.Fatalf("ResumeRun: %v", err)
	}
	if rec.Status != "succeeded" {
		t.Fatalf("expected succeeded after recovery+resume, got %s fail=%+v", rec.Status, rec.Failure)
	}
	if autoCalls.Load() != 2 {
		t.Fatalf("expected total autoCalls=2 (settled branch not re-executed), got %d", autoCalls.Load())
	}
}

// -----------------------------------------------------------------------------
// Collection Branch-Level Checkpointing Tests
// -----------------------------------------------------------------------------

type p3CollItem struct {
	ID    string `json:"id"`
	Gated bool   `json:"gated"`
}
type p3CollInput struct {
	Items []p3CollItem `json:"items"`
}
type p3CollState struct {
	p3CollInput
	Result  string   `json:"result"`
	Results []string `json:"results"`
}
type p3CollOutput struct {
	Results []string `json:"results"`
}

var (
	p3CollSelectCalls atomic.Int64
	p3CollItem0Calls  atomic.Int64
	p3CollItem1Calls  atomic.Int64
	p3CollItem2Calls  atomic.Int64
)

func p3SelectItems(_ flow.NodeContext, st p3CollState) ([]p3CollItem, error) {
	p3CollSelectCalls.Add(1)
	return st.Items, nil
}
func p3ItemKey(it p3CollItem) string { return it.ID }
func p3ProcessItem(ctx flow.ItemContext[p3CollItem], st p3CollState) (p3CollState, error) {
	it := ctx.Item()
	switch it.ID {
	case "i0":
		p3CollItem0Calls.Add(1)
	case "i1":
		p3CollItem1Calls.Add(1)
	case "i2":
		p3CollItem2Calls.Add(1)
	}
	var res tool.Outcome[p3WriteOut]
	if it.Gated {
		res = tool.Call(ctx, p3ToolGateRef, p3WriteIn{Target: it.ID, Value: "done-" + it.ID})
	} else {
		res = tool.Call(ctx, p3ToolAutoRef, p3WriteIn{Target: it.ID, Value: "done-" + it.ID})
	}
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.Result = out.Written
	return st, nil
}
func p3JoinItems(_ flow.NodeContext, br flow.Branches[p3CollState]) (p3CollState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		st.Results = append(st.Results, bs.Result)
	}
	return st, nil
}
func p3FinishColl(_ flow.NodeContext, st p3CollState) (p3CollOutput, error) {
	return p3CollOutput{Results: st.Results}, nil
}

func TestPhase3_2_CollectionSettledItemsAndSelectorNotReexecutedOnResume(t *testing.T) {
	dir := t.TempDir()
	const gid = "demo/task/p3-collection/v1"
	const autoTID = "demo/tool/p3/auto_write/v1"
	const gatedTID = "demo/tool/p3/gated_write/v1"

	p3CollSelectCalls.Store(0)
	p3CollItem0Calls.Store(0)
	p3CollItem1Calls.Store(0)
	p3CollItem2Calls.Store(0)

	autoTool := tool.Write[p3WriteIn, p3WriteOut](
		func(_ tool.Context, in p3WriteIn) tool.Outcome[p3WriteOut] {
			return tool.OK(p3WriteOut{Written: in.Value})
		},
		tool.Scope("item:{target}"),
		tool.Idempotency(func(in p3WriteIn) string { return "c-auto-" + in.Target }),
	)
	gatedTool := tool.Write[p3WriteIn, p3WriteOut](
		func(_ tool.Context, in p3WriteIn) tool.Outcome[p3WriteOut] {
			return tool.OK(p3WriteOut{Written: in.Value})
		},
		tool.Scope("item:{target}"),
		tool.Idempotency(func(in p3WriteIn) string { return "c-gated-" + in.Target }),
	)

	ref := generated.GraphReference[p3CollInput, p3CollOutput](gid)
	def := flow.Task[p3CollInput, p3CollState, p3CollOutput](
		flow.Uses(p3ToolAutoRef, p3ToolGateRef),
		flow.Edges(
			flow.StartAt(p3SelectItems),
			flow.Edge(p3JoinItems, flow.Finish(p3FinishColl)),
		),
		flow.Collection[p3CollState, p3CollItem]("batch", p3SelectItems, p3ItemKey, p3ProcessItem).
			Max(5).
			IndependentEffects().
			Join(p3JoinItems),
	)
	reg, err := generated.NewRegistry(
		generated.BindTool(p3ToolAutoRef, autoTool, nil),
		generated.BindTool(p3ToolGateRef, gatedTool, nil),
		generated.BindGraph(ref, def),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#p3_select_items",
		TerminalNodes:  []string{gid + "#p3_finish_coll"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "items", StateField: "items"}}},
		DeclaredTools:  []string{autoTID, gatedTID},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#p3_select_items", Kind: "deterministic"},
			{NodeID: gid + "#p3_process_item", Kind: "tool"},
			{NodeID: gid + "#p3_join_items", Kind: "join"},
			{NodeID: gid + "#p3_finish_coll", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: "e1", From: gid + "#p3_join_items", To: gid + "#p3_finish_coll", On: "succeeded"},
		},
		Collections: []manifest.CollectionRecord{{
			CollectionID: "batch",
			Selector:     gid + "#p3_select_items",
			Key:          gid + "#p3_item_key",
			Item:         gid + "#p3_process_item",
			Join:         gid + "#p3_join_items",
			MaxItems:     5,
			EffectMode:   "declared_independent",
		}},
	}}, []manifest.ToolRecord{
		{ToolID: autoTID, InputSchema: "demo/contract/t/in/v1", OutputSchema: "demo/contract/t/out/v1", Effects: []string{"write"}, ResourceScopes: []string{"item:{target}"}, RetryPolicy: "idempotency_key", ToolDefinitionDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		{ToolID: gatedTID, InputSchema: "demo/contract/t/in/v1", OutputSchema: "demo/contract/t/out/v1", Effects: []string{"write"}, ResourceScopes: []string{"item:{target}"}, RetryPolicy: "idempotency_key", ToolDefinitionDigest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
	})

	cfg := config.DefaultL1("demo")
	cfg.Durability = "L2"
	cfg.Environment = "development"
	cfg.Storage = &config.StorageConfig{
		Metadata:  config.SQLiteMetadataConfig{Kind: "sqlite", Path: "var/wayfoundry/runtime.db"},
		Artifacts: config.FilesystemArtifactsConfig{Kind: "filesystem", Root: "var/wayfoundry/artifacts"},
	}
	cfg.HasExplicitPolicies = true
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{
				{
					RuleID:         "allow_op_invoke",
					PrincipalClass: "operator",
					Graphs:         []string{gid},
					Tools:          []string{autoTID, gatedTID},
					Effects:        []string{"write"},
					Scopes:         []string{"item:*"},
					Environments:   []string{"development"},
					Actions:        []string{"invoke"},
				},
				{
					RuleID:         "allow_rev_approve",
					PrincipalClass: "approver",
					Graphs:         []string{gid},
					Tools:          []string{autoTID, gatedTID},
					Effects:        []string{"write"},
					Scopes:         []string{"item:*"},
					Environments:   []string{"development"},
					Actions:        []string{"approve"},
				},
			},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{
				{RuleID: "waive_auto", RequesterPrincipalClass: "operator", Graph: gid, Tool: autoTID, Effects: []string{"write"}, Scope: "item:*", Environment: "development", Action: "invoke", Definition: "current", Decision: "trusted_waiver", Validity: "1h"},
				{RuleID: "gate_item", RequesterPrincipalClass: "operator", DeciderPrincipalClasses: []string{"approver"}, Graph: gid, Tool: gatedTID, Effects: []string{"write"}, Scope: "item:*", Environment: "development", Action: "invoke", Definition: "current", Decision: "required", Validity: "1h"},
			},
		},
	}

	rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: dir, Config: cfg, Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"items":[{"id":"i0","gated":false},{"id":"i1","gated":true},{"id":"i2","gated":false}]}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		Wait:      true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	if resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %s", resp.Status)
	}
	if p3CollSelectCalls.Load() != 1 {
		t.Fatalf("expected selectCalls=1, got %d", p3CollSelectCalls.Load())
	}
	if p3CollItem0Calls.Load() != 1 || p3CollItem2Calls.Load() != 1 {
		t.Fatalf("expected settled items i0 and i2 called once, got i0=%d i2=%d", p3CollItem0Calls.Load(), p3CollItem2Calls.Load())
	}

	// Verify latest checkpoint stores foreach iteration frames and result_state for settled items.
	st, err := store.OpenSQLite(filepath.Join(dir, "var/wayfoundry/runtime.db"), filepath.Join(dir, "var/wayfoundry/artifacts"), true)
	if err != nil {
		t.Fatalf("OpenSQLite ro: %v", err)
	}
	cp, err := st.GetLatestCheckpoint(resp.RunID)
	_ = st.Close()
	if err != nil || cp == nil {
		t.Fatalf("GetLatestCheckpoint: cp=%v err=%v", cp, err)
	}
	settledForeach := 0
	for _, na := range cp.Scheduler.NodeAttempts {
		if len(na.ScheduleKey.IterationPath) > 0 && na.ScheduleKey.IterationPath[0].Kind == "foreach" && na.Status == "succeeded" && na.ResultState != nil {
			settledForeach++
		}
	}
	if settledForeach != 2 {
		t.Fatalf("expected 2 settled foreach attempts with result_state in checkpoint, got %d", settledForeach)
	}

	apps, err := rt.ListReadyApprovals(resp.RunID)
	if err != nil || len(apps) != 1 {
		t.Fatalf("expected 1 pending approval for i1, got %d err=%v", len(apps), err)
	}

	_, err = rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     apps[0].ApprovalID,
		Approve:        true,
		BindingDigest:  apps[0].BindingDigest,
		Principal:      runtime.Principal{PrincipalID: "user:rev", PrincipalClass: "approver"},
		IdempotencyKey: "coll-ap-1",
		ResumeNow:      true,
	})
	if err != nil {
		t.Fatalf("DecideApproval: %v", err)
	}

	rec, _ := rt.GetRun(resp.RunID)
	if rec.Status != "succeeded" {
		t.Fatalf("expected succeeded after collection resume, got %s fail=%+v", rec.Status, rec.Failure)
	}
	if p3CollSelectCalls.Load() != 1 {
		t.Fatalf("selector was re-executed on resume! selectCalls=%d", p3CollSelectCalls.Load())
	}
	if p3CollItem0Calls.Load() != 1 || p3CollItem2Calls.Load() != 1 {
		t.Fatalf("settled collection items were re-executed on resume! i0=%d i2=%d", p3CollItem0Calls.Load(), p3CollItem2Calls.Load())
	}
	var out p3CollOutput
	_ = json.Unmarshal(rec.OutputJSON, &out)
	if len(out.Results) != 3 || out.Results[0] != "done-i0" || out.Results[1] != "done-i1" || out.Results[2] != "done-i2" {
		t.Fatalf("expected selector-order results [done-i0 done-i1 done-i2], got %+v", out.Results)
	}
}
