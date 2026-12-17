package tests

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

type outageIn struct {
	Target string `json:"target"`
}
type outageOut struct {
	Done bool `json:"done"`
}
type outageGraphIn struct {
	A string `json:"a"`
	B string `json:"b"`
}
type outageGraphState struct {
	outageGraphIn
	ADone bool `json:"a_done"`
	BDone bool `json:"b_done"`
}
type outageGraphOut struct {
	ADone bool `json:"a_done"`
	BDone bool `json:"b_done"`
}

var (
	outageReadRef      = generated.ToolReference[outageIn, outageOut]("demo/tool/outage/read/v1")
	outageReconcileRef = generated.ToolReference[outageIn, outageOut]("demo/tool/outage/reconcile_write/v1")
	outageNoRetryRef   = generated.ToolReference[outageIn, outageOut]("demo/tool/outage/unverifiable/v1")
)

func outageFork(_ flow.NodeContext, st outageGraphState) (outageGraphState, error) { return st, nil }

func outageBranchReadA(ctx flow.NodeContext, st outageGraphState) (outageGraphState, error) {
	res := tool.Call(ctx, outageReadRef, outageIn{Target: st.A})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.ADone = true
	return st, nil
}

func outageBranchReadB(ctx flow.NodeContext, st outageGraphState) (outageGraphState, error) {
	res := tool.Call(ctx, outageReadRef, outageIn{Target: st.B})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.BDone = true
	return st, nil
}

func outageJoin(_ flow.NodeContext, br flow.Branches[outageGraphState]) (outageGraphState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		if i == 0 {
			st.ADone = bs.ADone
		} else {
			st.BDone = bs.BDone
		}
	}
	return st, nil
}

func outageFinish(_ flow.NodeContext, st outageGraphState) (outageGraphOut, error) {
	return outageGraphOut{ADone: st.ADone, BDone: st.BDone}, nil
}

func outageSingleReconcile(ctx flow.NodeContext, st outageGraphState) (outageGraphState, error) {
	res := tool.Call(ctx, outageReconcileRef, outageIn{Target: st.A})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.ADone = true
	return st, nil
}

func outageSingleUnverifiable(ctx flow.NodeContext, st outageGraphState) (outageGraphState, error) {
	res := tool.Call(ctx, outageNoRetryRef, outageIn{Target: st.A})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.ADone = true
	return st, nil
}

// TestOutagePolicySuspend_ParallelReadReusesSiblingAndResumes verifies that with outage_policy=suspend:
//  1. When branch B exhausts retries on a dependency outage, the run suspends (non-terminal) with exact failure info.
//  2. Completed sibling branch A is checkpointed and NEVER re-executed on ResumeRun.
//  3. Once service B recovers, ResumeRun increments AttemptNumber and completes cleanly on the same run_id.
func TestOutagePolicySuspend_ParallelReadReusesSiblingAndResumes(t *testing.T) {
	var callsA, callsB atomic.Int32
	var bDown atomic.Bool
	bDown.Store(true)

	readSpec := tool.Read[outageIn, outageOut](
		func(_ tool.Context, in outageIn) tool.Outcome[outageOut] {
			if in.Target == "svc-a" {
				callsA.Add(1)
				return tool.OK(outageOut{Done: true})
			}
			callsB.Add(1)
			if bDown.Load() {
				return tool.Fail[outageOut](tool.NewFailure("SVC_B_OUTAGE", tool.FailureDependency, "HTTP 502 from svc-b", tool.Retryable(true)))
			}
			return tool.OK(outageOut{Done: true})
		},
		tool.Scope("svc:{target}"),
	)

	gid := "demo/task/outage-parallel/v1"
	tid := "demo/tool/outage/read/v1"
	gDef := flow.Task[outageGraphIn, outageGraphState, outageGraphOut](
		flow.Uses(outageReadRef),
		flow.Edges(
			flow.StartAt(outageFork),
			flow.Edge(outageJoin, flow.Finish(outageFinish)),
		),
		flow.Parallel("reads", outageFork, outageBranchReadA, outageBranchReadB).
			Join(outageJoin),
	)

	reg, err := generated.NewRegistry(
		generated.BindTool(outageReadRef, readSpec, nil),
		generated.BindGraph(generated.GraphReference[outageGraphIn, outageGraphOut](gid), gDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#outage_fork",
		TerminalNodes:  []string{gid + "#outage_finish"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "a", StateField: "a"}, {InputField: "b", StateField: "b"}}},
		DeclaredTools:  []string{tid},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#outage_fork", Kind: "deterministic"},
			{NodeID: gid + "#outage_branch_read_a", Kind: "tool"},
			{NodeID: gid + "#outage_branch_read_b", Kind: "tool"},
			{NodeID: gid + "#outage_join", Kind: "join"},
			{NodeID: gid + "#outage_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: "e1", From: gid + "#outage_fork", To: gid + "#outage_branch_read_a", On: "succeeded"},
			{EdgeID: "e2", From: gid + "#outage_fork", To: gid + "#outage_branch_read_b", On: "succeeded"},
			{EdgeID: "e3", From: gid + "#outage_branch_read_a", To: gid + "#outage_join", On: "succeeded"},
			{EdgeID: "e4", From: gid + "#outage_branch_read_b", To: gid + "#outage_join", On: "succeeded"},
			{EdgeID: "e5", From: gid + "#outage_join", To: gid + "#outage_finish", On: "succeeded"},
		},
		ParallelGroups: []manifest.ParallelGroupRecord{{
			GroupID:          gid + "#parallel/reads",
			ForkNode:         gid + "#outage_fork",
			BranchEntryNodes: []string{gid + "#outage_branch_read_a", gid + "#outage_branch_read_b"},
			JoinNode:         gid + "#outage_join",
			EffectMode:       "pure_or_read",
		}},
	}}, []manifest.ToolRecord{{
		ToolID: tid, InputSchema: "demo/contract/in/v1", OutputSchema: "demo/contract/out/v1",
		Effects: []string{"read"}, ResourceScopes: []string{"svc:{target}"}, RetryPolicy: "safe_retry",
		ToolDefinitionDigest: "sha256:1111111111111111111111111111111111111111111111111111111111111111",
	}})

	cfg := config.DefaultL1("demo")
	cfg.Durability = "L2"
	cfg.OutagePolicy = "suspend"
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
			Grants: []config.AuthorizationGrant{{
				RuleID: "allow_read", PrincipalClass: "operator", Graphs: []string{gid}, Tools: []string{tid},
				Effects: []string{"read"}, Scopes: []string{"svc:*"}, Environments: []string{"development"}, Actions: []string{"invoke"},
			}},
		},
		Approval: config.ApprovalPolicy{Default: "required"},
	}

	tmp := t.TempDir()
	maxRetries := 2
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:       tmp,
		Config:         cfg,
		Manifest:       m,
		Registry:       reg,
		MaxToolRetries: &maxRetries,
		RetrySleepFn:   func(context.Context, time.Duration) error { return nil },
	})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	inBytes, _ := json.Marshal(outageGraphIn{A: "svc-a", B: "svc-b"})
	startResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        gid,
		InputJSON:      inBytes,
		Principal:      runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
		IdempotencyKey: "outage-par-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	if startResp.Status != "suspended" {
		rec, _ := rt.GetRun(startResp.RunID)
		t.Fatalf("expected run suspended on dependency outage, got %q (failure=%+v)", startResp.Status, rec.Failure)
	}
	rec1, _ := rt.GetRun(startResp.RunID)
	if rec1.Failure == nil || rec1.Failure.Code != "SVC_B_OUTAGE" {
		t.Fatalf("expected failure SVC_B_OUTAGE on suspended run, got %+v", rec1.Failure)
	}
	if callsA.Load() != 1 {
		t.Fatalf("expected branch A called once before suspension, got %d", callsA.Load())
	}
	if callsB.Load() != 3 { // initial + 2 retries
		t.Fatalf("expected branch B called 3 times before suspension, got %d", callsB.Load())
	}

	// Bring svc-b back online and resume the SAME run_id!
	bDown.Store(false)
	resumed, err := rt.ResumeRun(context.Background(), startResp.RunID)
	if err != nil {
		t.Fatalf("ResumeRun: %v", err)
	}
	if resumed.Status != "succeeded" {
		t.Fatalf("expected resumed run succeeded, got %q (failure=%+v)", resumed.Status, resumed.Failure)
	}
	if resumed.AttemptNumber != 2 {
		t.Fatalf("expected AttemptNumber=2 after resume, got %d", resumed.AttemptNumber)
	}
	if callsA.Load() != 1 {
		t.Fatalf("expected completed sibling branch A NOT re-executed on resume, got callsA=%d", callsA.Load())
	}
}

// TestOutagePolicySuspend_ReconcileOutageSuspendsAndReconcilesOnResume verifies that
// when a Destroy/Write tool with reconcile policy hits an outage on both write AND reconcile:
//   - Case 1 (mutation did NOT land): resumes -> Reconcile returns Absent -> safely executes write once -> succeeded.
//   - Case 2 (mutation HAD landed): resumes -> Reconcile returns Reconciled(OK) -> ZERO duplicate write -> succeeded.
func TestOutagePolicySuspend_ReconcileOutageSuspendsAndReconcilesOnResume(t *testing.T) {
	for _, tc := range []struct {
		name              string
		effectHadLanded   bool
		expectedWriteCall int32
	}{
		{name: "ReconcileAbsentThenExecute", effectHadLanded: false, expectedWriteCall: 2},
		{name: "ReconcilePresentNoDuplicateWrite", effectHadLanded: true, expectedWriteCall: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var writeCalls, reconcileCalls atomic.Int32
			var down atomic.Bool
			var remoteState atomic.Bool
			down.Store(true)

			tgt := tool.DefineTarget(tool.StrongConsistency())
			recSpec := tool.Write[outageIn, outageOut](
				func(_ tool.Context, in outageIn) tool.Outcome[outageOut] {
					writeCalls.Add(1)
					if down.Load() {
						if tc.effectHadLanded {
							remoteState.Store(true)
						}
						return tool.Unknown[outageOut](tool.NewFailure("GH_WRITE_OUTAGE", tool.FailureDependency, "HTTP 502"))
					}
					remoteState.Store(true)
					return tool.OK(outageOut{Done: true})
				},
				tool.Scope("gh:token/{target}"),
				tool.Target(tgt, tool.VerifyWith(func(_ tool.Context, req tool.ReconcileRequest[outageIn]) tool.ReconcileResult[outageOut] {
					reconcileCalls.Add(1)
					if down.Load() {
						return tool.ReconcileUnknown[outageOut](tool.NewFailure("GH_RECONCILE_OUTAGE", tool.FailureDependency, "HTTP 502"))
					}
					if remoteState.Load() {
						return tool.Reconciled(tool.OK(outageOut{Done: true}))
					}
					return tool.Absent[outageOut]()
				})),
			)

			gid := "demo/task/outage-reconcile/v1"
			tid := "demo/tool/outage/reconcile_write/v1"
			gDef := flow.Task[outageGraphIn, outageGraphState, outageGraphOut](
				flow.Uses(outageReconcileRef),
				flow.Edges(
					flow.StartAt(outageSingleReconcile),
					flow.Edge(outageSingleReconcile, flow.Finish(outageFinish)),
				),
			)
			reg, err := generated.NewRegistry(
				generated.BindTool(outageReconcileRef, recSpec, nil),
				generated.BindGraph(generated.GraphReference[outageGraphIn, outageGraphOut](gid), gDef),
			)
			if err != nil {
				t.Fatalf("NewRegistry: %v", err)
			}

			m := makeManifest("demo", "L2", []manifest.GraphRecord{{
				GraphID:        gid,
				Category:       "task",
				MajorVersion:   1,
				EntryNode:      gid + "#outage_single_reconcile",
				TerminalNodes:  []string{gid + "#outage_finish"},
				Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "a", StateField: "a"}, {InputField: "b", StateField: "b"}}},
				DeclaredTools:  []string{tid},
				Nodes: []manifest.NodeRecord{
					{NodeID: gid + "#outage_single_reconcile", Kind: "tool"},
					{NodeID: gid + "#outage_finish", Kind: "finish"},
				},
				Edges: []manifest.EdgeRecord{
					{EdgeID: "e1", From: gid + "#outage_single_reconcile", To: gid + "#outage_finish", On: "succeeded"},
				},
			}}, []manifest.ToolRecord{{
				ToolID: tid, InputSchema: "demo/contract/in/v1", OutputSchema: "demo/contract/out/v1",
				Effects: []string{"write"}, ResourceScopes: []string{"gh:token/{target}"}, RetryPolicy: "reconcile",
				ToolDefinitionDigest: "sha256:2222222222222222222222222222222222222222222222222222222222222222",
			}})

			cfg := config.DefaultL1("demo")
			cfg.Durability = "L2"
			cfg.OutagePolicy = "suspend"
			cfg.Environment = "development"
			cfg.Storage = &config.StorageConfig{
				Metadata:  config.SQLiteMetadataConfig{Kind: "sqlite", Path: filepath.ToSlash("var/wayfoundry/runtime.db")},
				Artifacts: config.FilesystemArtifactsConfig{Kind: "filesystem", Root: filepath.ToSlash("var/wayfoundry/artifacts")},
			}
			cfg.HasExplicitPolicies = true
			cfg.Policies = &config.PoliciesConfig{
				SchemaVersion: wayfoundry.SpecVersion,
				Authorization: config.AuthorizationPolicy{
					Default: "deny",
					Grants: []config.AuthorizationGrant{{
						RuleID: "allow_write", PrincipalClass: "operator", Graphs: []string{gid}, Tools: []string{tid},
						Effects: []string{"write"}, Scopes: []string{"gh:token/*"}, Environments: []string{"development"}, Actions: []string{"invoke"},
					}},
				},
				Approval: config.ApprovalPolicy{
					Default: "required",
					Rules: []config.ApprovalRule{{
						RuleID: "waive_w", RequesterPrincipalClass: "operator", Graph: gid, Tool: tid,
						Effects: []string{"write"}, Scope: "gh:token/*", Environment: "development",
						Action: "invoke", Definition: "current", Decision: "trusted_waiver", Validity: "1h",
					}},
				},
			}

			rt, err := runtime.Open(runtime.OpenOptions{
				RepoRoot:     t.TempDir(),
				Config:       cfg,
				Manifest:     m,
				Registry:     reg,
				RetrySleepFn: func(context.Context, time.Duration) error { return nil },
			})
			if err != nil {
				t.Fatalf("runtime.Open: %v", err)
			}
			defer func() { _ = rt.Shutdown(context.Background()) }()

			inBytes, _ := json.Marshal(outageGraphIn{A: "tok-ci-001", B: "unused"})
			startResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
				GraphID:        gid,
				InputJSON:      inBytes,
				Principal:      runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
				IdempotencyKey: "outage-rec-" + tc.name,
				Wait:           true,
			})
			if err != nil {
				t.Fatalf("StartRun: %v", err)
			}
			if startResp.Status != "suspended" {
				rec, _ := rt.GetRun(startResp.RunID)
				t.Fatalf("expected suspended on reconcile outage, got %q (failure=%+v)", startResp.Status, rec.Failure)
			}

			// Restore GitHub and resume the SAME run_id!
			down.Store(false)
			resumed, err := rt.ResumeRun(context.Background(), startResp.RunID)
			if err != nil {
				t.Fatalf("ResumeRun: %v", err)
			}
			if resumed.Status != "succeeded" {
				t.Fatalf("expected succeeded after resume, got %q (failure=%+v)", resumed.Status, resumed.Failure)
			}
			if writeCalls.Load() != tc.expectedWriteCall {
				t.Fatalf("expected %d write calls, got %d (reconcileCalls=%d)", tc.expectedWriteCall, writeCalls.Load(), reconcileCalls.Load())
			}
			if reconcileCalls.Load() < 2 {
				t.Fatalf("expected >= 2 reconcile calls (1 failed during outage + 1 on resume), got %d", reconcileCalls.Load())
			}
		})
	}
}

// TestOutagePolicySuspend_NeverAutoRetryRemainsOutcomeUnknown verifies WF-RECOVERY-013:
// unverifiable communicate tools still become terminal outcome_unknown (never suspended/replayed).
func TestOutagePolicySuspend_NeverAutoRetryRemainsOutcomeUnknown(t *testing.T) {
	tgt := tool.DefineTarget()
	spec := tool.Communicate[outageIn, outageOut](
		func(_ tool.Context, in outageIn) tool.Outcome[outageOut] {
			return tool.Unknown[outageOut](tool.NewFailure("SLACK_UNCERTAIN", tool.FailureDependency, "connection dropped"))
		},
		tool.Scope("slack:{target}"),
		tool.Target(tgt, tool.Unverifiable()),
	)

	gid := "demo/task/outage-unverifiable/v1"
	tid := "demo/tool/outage/unverifiable/v1"
	gDef := flow.Task[outageGraphIn, outageGraphState, outageGraphOut](
		flow.Uses(outageNoRetryRef),
		flow.Edges(
			flow.StartAt(outageSingleUnverifiable),
			flow.Edge(outageSingleUnverifiable, flow.Finish(outageFinish)),
		),
	)
	reg, err := generated.NewRegistry(
		generated.BindTool(outageNoRetryRef, spec, nil),
		generated.BindGraph(generated.GraphReference[outageGraphIn, outageGraphOut](gid), gDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#outage_single_unverifiable",
		TerminalNodes:  []string{gid + "#outage_finish"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "a", StateField: "a"}, {InputField: "b", StateField: "b"}}},
		DeclaredTools:  []string{tid},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#outage_single_unverifiable", Kind: "tool"},
			{NodeID: gid + "#outage_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: "e1", From: gid + "#outage_single_unverifiable", To: gid + "#outage_finish", On: "succeeded"},
		},
	}}, []manifest.ToolRecord{{
		ToolID: tid, InputSchema: "demo/contract/in/v1", OutputSchema: "demo/contract/out/v1",
		Effects: []string{"communicate"}, ResourceScopes: []string{"slack:{target}"}, RetryPolicy: "never_auto_retry",
		ToolDefinitionDigest: "sha256:3333333333333333333333333333333333333333333333333333333333333333",
	}})

	cfg := config.DefaultL1("demo")
	cfg.Durability = "L2"
	cfg.OutagePolicy = "suspend"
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
			Grants: []config.AuthorizationGrant{{
				RuleID: "allow_comm", PrincipalClass: "operator", Graphs: []string{gid}, Tools: []string{tid},
				Effects: []string{"communicate"}, Scopes: []string{"slack:*"}, Environments: []string{"development"}, Actions: []string{"invoke"},
			}},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{{
				RuleID: "waive_c", RequesterPrincipalClass: "operator", Graph: gid, Tool: tid,
				Effects: []string{"communicate"}, Scope: "slack:*", Environment: "development",
				Action: "invoke", Definition: "current", Decision: "trusted_waiver", Validity: "1h",
			}},
		},
	}

	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: t.TempDir(),
		Config:   cfg,
		Manifest: m,
		Registry: reg,
	})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	inBytes, _ := json.Marshal(outageGraphIn{A: "secops", B: "unused"})
	startResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        gid,
		InputJSON:      inBytes,
		Principal:      runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
		IdempotencyKey: "outage-unverifiable-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	if startResp.Status != "outcome_unknown" {
		t.Fatalf("expected never_auto_retry to remain terminal outcome_unknown, got %q", startResp.Status)
	}
}
