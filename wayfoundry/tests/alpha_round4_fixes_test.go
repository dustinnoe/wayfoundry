package tests

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flowtest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// =============================================================================
// 1. Parallel region static validation (WF-FLOW-002) & chained flow.Parallel
// =============================================================================

type r4ParIn struct {
	Seed string `json:"seed"`
}
type r4ParState struct {
	Seed string `json:"seed"`
	A    string `json:"a"`
	B    string `json:"b"`
	C    string `json:"c"`
	D    string `json:"d"`
}
type r4ParOut struct {
	Summary string `json:"summary"`
}

func r4Fork1(_ flow.NodeContext, st r4ParState) (r4ParState, error) { return st, nil }
func r4BranchA(_ flow.NodeContext, st r4ParState) (r4ParState, error) {
	st.A = st.Seed + "-A"
	return st, nil
}
func r4BranchB(_ flow.NodeContext, st r4ParState) (r4ParState, error) {
	st.B = st.Seed + "-B"
	return st, nil
}
func r4Join1(_ flow.NodeContext, br flow.Branches[r4ParState]) (r4ParState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		if bs, ok := br.At(i).State(); ok {
			if bs.A != "" {
				st.A = bs.A
			}
			if bs.B != "" {
				st.B = bs.B
			}
		}
	}
	return st, nil
}
func r4BranchC(_ flow.NodeContext, st r4ParState) (r4ParState, error) {
	st.C = st.A + "+C"
	return st, nil
}
func r4BranchD(_ flow.NodeContext, st r4ParState) (r4ParState, error) {
	st.D = st.B + "+D"
	return st, nil
}
func r4Join2(_ flow.NodeContext, br flow.Branches[r4ParState]) (r4ParState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		if bs, ok := br.At(i).State(); ok {
			if bs.C != "" {
				st.C = bs.C
			}
			if bs.D != "" {
				st.D = bs.D
			}
		}
	}
	return st, nil
}
func r4ParFinish(_ flow.NodeContext, st r4ParState) (r4ParOut, error) {
	return r4ParOut{Summary: st.C + "|" + st.D}, nil
}

func TestAlphaRound4_ParallelBypassRejectedAndChainedParallelWorks(t *testing.T) {
	// 1a. Static validation must reject external edge entering Parallel JoinNode directly.
	badJoinManifest := &manifest.ApplicationManifest{
		SchemaVersion:       "0.1.0-alpha",
		ApplicationID:       "parapp",
		RuntimeSpecVersion:  "0.1.0-alpha",
		CoreSpecVersion:     "1.0.0",
		CoreSourceCommit:    "66aeb8342ca2aa459479de80969793dfd946c2e0",
		DefinitionDigest:    "sha256:0000000000000000000000000000000000000000000000000000000000000000",
		ConfigurationDigest: "sha256:0000000000000000000000000000000000000000000000000000000000000000",
		Graphs: []manifest.GraphRecord{{
			GraphID:       "parapp/task/bypass/v1",
			Category:      "task",
			MajorVersion:  1,
			EntryNode:     "parapp/task/bypass/v1#route",
			TerminalNodes: []string{"parapp/task/bypass/v1#finish"},
			Limits:        manifest.GraphLimits{WallClockMS: 60000, Transitions: 32, Concurrency: 4, Retries: 2},
			Nodes: []manifest.NodeRecord{
				{NodeID: "parapp/task/bypass/v1#route", Kind: "router"},
				{NodeID: "parapp/task/bypass/v1#fork", Kind: "deterministic"},
				{NodeID: "parapp/task/bypass/v1#b1", Kind: "deterministic"},
				{NodeID: "parapp/task/bypass/v1#b2", Kind: "deterministic"},
				{NodeID: "parapp/task/bypass/v1#join", Kind: "join"},
				{NodeID: "parapp/task/bypass/v1#finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: "e1", From: "parapp/task/bypass/v1#route", To: "parapp/task/bypass/v1#fork", On: "route", RouteKey: "par"},
				{EdgeID: "e2", From: "parapp/task/bypass/v1#route", To: "parapp/task/bypass/v1#join", On: "default"},
				{EdgeID: "e3", From: "parapp/task/bypass/v1#fork", To: "parapp/task/bypass/v1#b1", On: "parallel"},
				{EdgeID: "e4", From: "parapp/task/bypass/v1#fork", To: "parapp/task/bypass/v1#b2", On: "parallel"},
				{EdgeID: "e5", From: "parapp/task/bypass/v1#b1", To: "parapp/task/bypass/v1#join", On: "join"},
				{EdgeID: "e6", From: "parapp/task/bypass/v1#b2", To: "parapp/task/bypass/v1#join", On: "join"},
				{EdgeID: "e7", From: "parapp/task/bypass/v1#join", To: "parapp/task/bypass/v1#finish", On: "succeeded"},
			},
			ParallelGroups: []manifest.ParallelGroupRecord{{
				GroupID:          "g1",
				ForkNode:         "parapp/task/bypass/v1#fork",
				BranchEntryNodes: []string{"parapp/task/bypass/v1#b1", "parapp/task/bypass/v1#b2"},
				JoinNode:         "parapp/task/bypass/v1#join",
				EffectMode:       "pure_or_read",
			}},
		}},
	}
	rawBad, _ := json.Marshal(badJoinManifest)
	if _, err := manifest.ParseAndValidate(rawBad); err == nil || !strings.Contains(err.Error(), "WF-FLOW-002") {
		t.Fatalf("expected WF-FLOW-002 error for external edge into parallel join, got: %v", err)
	}

	// 1b. Static validation must reject external edge entering a parallel branch node directly.
	badJoinManifest.Graphs[0].Edges[1].To = "parapp/task/bypass/v1#b1"
	rawBadBranch, _ := json.Marshal(badJoinManifest)
	if _, err := manifest.ParseAndValidate(rawBadBranch); err == nil || !strings.Contains(err.Error(), "WF-FLOW-002") {
		t.Fatalf("expected WF-FLOW-002 error for external edge into parallel branch, got: %v", err)
	}

	// 1c. Chained sequential flow.Parallel (Join1 used directly as Fork2) must validate and execute cleanly.
	gid := "parapp/task/chained/v1"
	gDef := flow.Task[r4ParIn, r4ParState, r4ParOut](
		flow.Edges(
			flow.StartAt(r4Fork1),
			flow.Edge(r4Join2, flow.Finish(r4ParFinish)),
		),
		flow.Parallel("stage1", r4Fork1, r4BranchA, r4BranchB).Join(r4Join1),
		flow.Parallel("stage2", r4Join1, r4BranchC, r4BranchD).Join(r4Join2),
	)
	gRef := generated.GraphReference[r4ParIn, r4ParOut](gid)
	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		ApplicationID:      "parapp",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		Graphs: []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#r4_fork1",
			TerminalNodes:  []string{gid + "#r4_par_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "seed", StateField: "seed"}}},
			Limits:         manifest.GraphLimits{WallClockMS: 60000, Transitions: 32, Concurrency: 4, Retries: 2},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#r4_fork1", Kind: "deterministic"},
				{NodeID: gid + "#r4_branch_a", Kind: "deterministic"},
				{NodeID: gid + "#r4_branch_b", Kind: "deterministic"},
				{NodeID: gid + "#r4_join1", Kind: "join"},
				{NodeID: gid + "#r4_branch_c", Kind: "deterministic"},
				{NodeID: gid + "#r4_branch_d", Kind: "deterministic"},
				{NodeID: gid + "#r4_join2", Kind: "join"},
				{NodeID: gid + "#r4_par_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: "e1", From: gid + "#r4_fork1", To: gid + "#r4_branch_a", On: "succeeded"},
				{EdgeID: "e2", From: gid + "#r4_fork1", To: gid + "#r4_branch_b", On: "succeeded"},
				{EdgeID: "e3", From: gid + "#r4_branch_a", To: gid + "#r4_join1", On: "succeeded"},
				{EdgeID: "e4", From: gid + "#r4_branch_b", To: gid + "#r4_join1", On: "succeeded"},
				{EdgeID: "e5", From: gid + "#r4_join1", To: gid + "#r4_branch_c", On: "succeeded"},
				{EdgeID: "e6", From: gid + "#r4_join1", To: gid + "#r4_branch_d", On: "succeeded"},
				{EdgeID: "e7", From: gid + "#r4_branch_c", To: gid + "#r4_join2", On: "succeeded"},
				{EdgeID: "e8", From: gid + "#r4_branch_d", To: gid + "#r4_join2", On: "succeeded"},
				{EdgeID: "e9", From: gid + "#r4_join2", To: gid + "#r4_par_finish", On: "succeeded"},
			},
			ParallelGroups: []manifest.ParallelGroupRecord{
				{GroupID: "stage1", ForkNode: gid + "#r4_fork1", BranchEntryNodes: []string{gid + "#r4_branch_a", gid + "#r4_branch_b"}, JoinNode: gid + "#r4_join1", EffectMode: "pure_or_read"},
				{GroupID: "stage2", ForkNode: gid + "#r4_join1", BranchEntryNodes: []string{gid + "#r4_branch_c", gid + "#r4_branch_d"}, JoinNode: gid + "#r4_join2", EffectMode: "pure_or_read"},
			},
		}},
	}
	m.Canonicalize()
	defDig, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = defDig
	m.ConfigurationDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000010"
	mBytes, _ := json.Marshal(m)
	if _, err := manifest.ParseAndValidate(mBytes); err != nil {
		t.Fatalf("expected chained flow.Parallel manifest to validate, got: %v", err)
	}
	reg, err := generated.NewRegistry(
		generated.WithManifest(mBytes, defDig),
		generated.BindGraph(gRef, gDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	cfg := &config.Resolved{
		Environment:         "test",
		Durability:          "L1",
		Application:         config.ApplicationConfig{ApplicationID: "parapp", RuntimeSpecVersion: "0.1.0-alpha"},
		Limits:              config.ResolvedLimits{WallClockMS: 60000, Transitions: 32, Concurrency: 4, Retries: 2, StateBytes: config.MaxStateBytes},
		ConfigurationDigest: m.ConfigurationDigest,
	}
	rt, err := runtime.Open(runtime.OpenOptions{
		Config:                cfg,
		Manifest:              m,
		Registry:              reg,
		AcknowledgeL1DataLoss: true,
	})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"seed":"X"}`),
		Principal: runtime.Principal{PrincipalID: "user:t", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
		Wait:      true,
	})
	if err != nil {
		t.Fatalf("StartRun chained parallel failed: %v", err)
	}
	rec, _ := rt.GetRun(resp.RunID)
	if resp.Status != "succeeded" {
		evs, _ := rt.StreamEvents(resp.RunID, 0)
		for _, ev := range evs {
			if ev.Type == "node.completed" {
				t.Logf("event seq=%d node=%s data=%+v", ev.Sequence, ev.Execution.NodeID, ev.Data)
			}
		}
		t.Fatalf("expected succeeded, got %s (failure=%+v)", resp.Status, rec.Failure)
	}
	var out r4ParOut
	if err := json.Unmarshal(rec.OutputJSON, &out); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if out.Summary != "X-A+C|X-B+D" {
		t.Fatalf("unexpected chained parallel summary: %q", out.Summary)
	}
}

// =============================================================================
// 2. Startup recovery WALL_CLOCK_EXHAUSTED completeness + suspended projection
// =============================================================================

type r4RecIn struct {
	Target string `json:"target"`
}
type r4RecState struct {
	Target string `json:"target"`
	Done   bool   `json:"done"`
}
type r4RecOut struct {
	Done bool `json:"done"`
}
type r4RecToolIn struct {
	Target string `json:"target"`
}
type r4RecToolOut struct {
	OK bool `json:"ok"`
}

var r4RecToolRef = generated.ToolReference[r4RecToolIn, r4RecToolOut]("recapp/tool/net/call/v1")

func r4RecToolRun(_ tool.Context, _ r4RecToolIn) tool.Outcome[r4RecToolOut] {
	return tool.Fail[r4RecToolOut](tool.NewFailure("UPSTREAM_DOWN", tool.FailureDependency, "503", tool.Retryable(true)))
}
func r4RecCallStep(ctx flow.NodeContext, st r4RecState) (r4RecState, error) {
	res := tool.Call(ctx, r4RecToolRef, r4RecToolIn{Target: st.Target})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.Done = true
	return st, nil
}
func r4RecFinish(_ flow.NodeContext, st r4RecState) (r4RecOut, error) {
	return r4RecOut{Done: st.Done}, nil
}

func TestAlphaRound4_RecoveryWallClockExhaustedClosesNodesAndSuspendedProjection(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "runtime.db")
	artRoot := filepath.Join(dir, "artifacts")

	gid := "recapp/task/outage/v1"
	tid := "recapp/tool/net/call/v1"
	gRef := generated.GraphReference[r4RecIn, r4RecOut](gid)
	tDef := tool.Read[r4RecToolIn, r4RecToolOut](r4RecToolRun, tool.Scope("net:{target}"))
	gDef := flow.Task[r4RecIn, r4RecState, r4RecOut](
		flow.Uses(r4RecToolRef),
		flow.Chain(r4RecCallStep, flow.Finish(r4RecFinish)),
	)
	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		ApplicationID:      "recapp",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		Tools: []manifest.ToolRecord{{
			ToolID:         tid,
			MajorVersion:   1,
			Effects:        []string{"read"},
			ResourceScopes: []string{"net:{target}"},
			RetryPolicy:    "auto_retry_read",
		}},
		Graphs: []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#r4_rec_call_step",
			TerminalNodes:  []string{gid + "#r4_rec_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			DeclaredTools:  []string{tid},
			Limits:         manifest.GraphLimits{WallClockMS: 10000, Transitions: 32, ToolCalls: 8, Concurrency: 2, Retries: 4},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#r4_rec_call_step", Kind: "deterministic", UsesTool: tid},
				{NodeID: gid + "#r4_rec_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: "e1", From: gid + "#r4_rec_call_step", To: gid + "#r4_rec_finish", On: "succeeded"},
			},
		}},
	}
	m.Canonicalize()
	_ = m.PopulateToolDefinitionDigests()
	defDig, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = defDig
	m.ConfigurationDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000020"
	mBytes, _ := json.Marshal(m)
	reg, err := generated.NewRegistry(
		generated.WithManifest(mBytes, defDig),
		generated.BindGraph(gRef, gDef),
		generated.BindTool(r4RecToolRef, tDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	cfg := &config.Resolved{
		Environment:  "development",
		Durability:   "L2",
		OutagePolicy: "suspend",
		Application:  config.ApplicationConfig{ApplicationID: "recapp", RuntimeSpecVersion: "0.1.0-alpha"},
		Limits:       config.ResolvedLimits{WallClockMS: 10000, Transitions: 32, ToolCalls: 8, Concurrency: 2, Retries: 4, StateBytes: config.MaxStateBytes},
		Policies: &config.PoliciesConfig{
			SchemaVersion: "0.1.0-alpha",
			Authorization: config.AuthorizationPolicy{
				Default: "deny",
				Grants: []config.AuthorizationGrant{{
					RuleID: "allow_read", PrincipalClass: "operator",
					Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"read"},
					Scopes: []string{"net:*"}, Environments: []string{"development"}, Actions: []string{"invoke"},
				}},
			},
			Approval: config.ApprovalPolicy{Default: "required"},
		},
		ConfigurationDigest: m.ConfigurationDigest,
	}

	clk := &runtime.FixedClock{Current: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)}
	maxRetries := 0
	st1, err := store.OpenSQLite(dbPath, artRoot, false)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	rt1, err := runtime.Open(runtime.OpenOptions{
		Config:         cfg,
		Manifest:       m,
		Registry:       reg,
		Store:          st1,
		Clock:          clk,
		MaxToolRetries: &maxRetries,
	})
	if err != nil {
		_ = st1.Close()
		t.Fatalf("Open rt1: %v", err)
	}
	resp, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"target":"api"}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
		Wait:      true,
	})
	if err != nil {
		_ = rt1.Shutdown(context.Background())
		t.Fatalf("StartRun: %v", err)
	}
	if resp.Status != "suspended" {
		rec1, _ := rt1.GetRun(resp.RunID)
		_ = rt1.Shutdown(context.Background())
		t.Fatalf("expected suspended, got %s (failure=%+v)", resp.Status, rec1.Failure)
	}

	// Verify suspended projection marks open node visit as "suspended", not "running".
	projSusp, err := rt1.InspectRun(resp.RunID)
	if err != nil {
		t.Fatalf("InspectRun suspended: %v", err)
	}
	if len(projSusp.NodeVisits) == 0 || projSusp.NodeVisits[0].Status != "suspended" {
		t.Fatalf("expected suspended node visit status while run is suspended, got %+v", projSusp.NodeVisits)
	}
	_ = rt1.Shutdown(context.Background())

	// Advance clock past wall_clock (10s) and reopen -> startup recovery terminates with WALL_CLOCK_EXHAUSTED.
	clk.Advance(30 * time.Second)
	st2, err := store.OpenSQLite(dbPath, artRoot, false)
	if err != nil {
		t.Fatalf("OpenSQLite2: %v", err)
	}
	rt2, err := runtime.Open(runtime.OpenOptions{
		Config:         cfg,
		Manifest:       m,
		Registry:       reg,
		Store:          st2,
		Clock:          clk,
		MaxToolRetries: &maxRetries,
	})
	if err != nil {
		t.Fatalf("Open rt2: %v", err)
	}
	defer rt2.Shutdown(context.Background())

	rec, err := rt2.GetRun(resp.RunID)
	if err != nil {
		t.Fatalf("GetRun: %v", err)
	}
	if rec.Status != "failed" || rec.Failure == nil || rec.Failure.Code != "WALL_CLOCK_EXHAUSTED" {
		t.Fatalf("expected failed/WALL_CLOCK_EXHAUSTED, got status=%s fail=%+v", rec.Status, rec.Failure)
	}
	if rec.BudgetUsed.WallClockMSUsed <= 0 {
		t.Fatalf("expected WallClockMSUsed > 0 after deadline recovery, got %d", rec.BudgetUsed.WallClockMSUsed)
	}

	proj, err := rt2.InspectRun(resp.RunID)
	if err != nil {
		t.Fatalf("InspectRun after recovery: %v", err)
	}
	if len(proj.Current.ActiveNodeIDs) != 0 || len(proj.Current.ActiveGraphInstanceIDs) != 0 {
		t.Fatalf("expected empty active_node_ids and active_graph_instance_ids, got nodes=%v graphs=%v",
			proj.Current.ActiveNodeIDs, proj.Current.ActiveGraphInstanceIDs)
	}
	for _, nv := range proj.NodeVisits {
		if nv.Status == "running" || nv.Status == "suspended" || nv.CompletedAt == nil {
			t.Fatalf("expected terminal closed node visit, got %+v", nv)
		}
	}
	for _, gi := range proj.GraphInstances {
		if gi.Status == "running" || gi.Status == "suspended" || gi.CompletedAt == nil {
			t.Fatalf("expected terminal closed graph instance, got %+v", gi)
		}
	}
	evs, _ := rt2.StreamEvents(resp.RunID, 0)
	assertEventDataMatchesSchema(t, evs)

	// ResumeRun on expired terminal run must surface the cause in RUN_ALREADY_TERMINAL.
	_, rerr := rt2.ResumeRun(context.Background(), resp.RunID)
	var pe *runtime.PublicError
	if !errors.As(rerr, &pe) || pe.Failure.Code != "RUN_ALREADY_TERMINAL" {
		t.Fatalf("expected RUN_ALREADY_TERMINAL, got %v", rerr)
	}
	if !strings.Contains(pe.Failure.Message, "WALL_CLOCK_EXHAUSTED") || pe.Failure.Cause == nil || pe.Failure.Cause.Code != "WALL_CLOCK_EXHAUSTED" {
		t.Fatalf("expected WALL_CLOCK_EXHAUSTED cause in RUN_ALREADY_TERMINAL, got msg=%q cause=%+v", pe.Failure.Message, pe.Failure.Cause)
	}
}

// =============================================================================
// 3. outage_policy: suspend respects non-retryable FailureDependency & OnBranchOutcomes
// =============================================================================

type r4ColIn struct {
	Items []string `json:"items"`
}
type r4ColState struct {
	Items  []string `json:"items"`
	OK     []string `json:"ok"`
	Failed []string `json:"failed"`
}
type r4ColOut struct {
	OKCount     int `json:"ok_count"`
	FailedCount int `json:"failed_count"`
}
type r4ColToolIn struct {
	Item string `json:"item"`
}
type r4ColToolOut struct {
	Item string `json:"item"`
}

var r4ColToolRef = generated.ToolReference[r4ColToolIn, r4ColToolOut]("colapp/tool/net/lookup/v1")

func r4ColToolRun(_ tool.Context, in r4ColToolIn) tool.Outcome[r4ColToolOut] {
	if in.Item == "bad" {
		// Non-retryable FailureDependency (Retryable defaults to false) -> must NOT suspend!
		return tool.Fail[r4ColToolOut](tool.NewFailure("UNPROCESSABLE_HOST", tool.FailureDependency, "permanent 422"))
	}
	return tool.OK(r4ColToolOut{Item: in.Item})
}
func r4ColSelect(_ flow.NodeContext, st r4ColState) ([]string, error) { return st.Items, nil }
func r4ColKey(item string) string                                     { return item }
func r4ColHandle(ctx flow.ItemContext[string], st r4ColState) (r4ColState, error) {
	res := tool.Call(ctx, r4ColToolRef, r4ColToolIn{Item: ctx.Item()})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.OK = append(st.OK, ctx.Item())
	return st, nil
}
func r4ColJoin(_ flow.NodeContext, br flow.Branches[r4ColState]) (r4ColState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() == flow.BranchSucceeded {
			if bs, ok := b.State(); ok {
				st.OK = append(st.OK, bs.OK...)
			}
		} else {
			st.Failed = append(st.Failed, b.Key())
		}
	}
	return st, nil
}
func r4ColFinish(_ flow.NodeContext, st r4ColState) (r4ColOut, error) {
	return r4ColOut{OKCount: len(st.OK), FailedCount: len(st.Failed)}, nil
}

func TestAlphaRound4_OutagePolicySuspendRespectsNonRetryableAndOnBranchOutcomes(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "runtime.db")
	artRoot := filepath.Join(dir, "artifacts")

	gid := "colapp/task/scan/v1"
	tid := "colapp/tool/net/lookup/v1"
	gRef := generated.GraphReference[r4ColIn, r4ColOut](gid)
	tDef := tool.Read[r4ColToolIn, r4ColToolOut](r4ColToolRun, tool.Scope("host:{item}"))
	gDef := flow.Task[r4ColIn, r4ColState, r4ColOut](
		flow.Uses(r4ColToolRef),
		flow.Edges(
			flow.StartAt(r4ColSelect),
			flow.Edge(r4ColJoin, flow.Finish(r4ColFinish)),
		),
		flow.Collection[r4ColState, string]("scan_items", r4ColSelect, r4ColKey, r4ColHandle).
			Max(16).
			OnBranchOutcomes("succeeded", "failed").
			Join(r4ColJoin),
	)
	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		ApplicationID:      "colapp",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		Tools: []manifest.ToolRecord{{
			ToolID:         tid,
			MajorVersion:   1,
			Effects:        []string{"read"},
			ResourceScopes: []string{"host:{item}"},
			RetryPolicy:    "auto_retry_read",
		}},
		Graphs: []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#r4_col_select",
			TerminalNodes:  []string{gid + "#r4_col_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "items", StateField: "items"}}},
			DeclaredTools:  []string{tid},
			Limits:         manifest.GraphLimits{WallClockMS: 60000, Transitions: 32, ToolCalls: 16, Concurrency: 4, Retries: 4},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#r4_col_select", Kind: "deterministic"},
				{NodeID: gid + "#r4_col_handle", Kind: "deterministic", UsesTool: tid},
				{NodeID: gid + "#r4_col_join", Kind: "join"},
				{NodeID: gid + "#r4_col_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: "e1", From: gid + "#r4_col_select", To: gid + "#r4_col_handle", On: "foreach"},
				{EdgeID: "e2", From: gid + "#r4_col_handle", To: gid + "#r4_col_join", On: "join"},
				{EdgeID: "e3", From: gid + "#r4_col_join", To: gid + "#r4_col_finish", On: "succeeded"},
			},
			Collections: []manifest.CollectionRecord{{
				CollectionID:   "scan_items",
				Selector:       gid + "#r4_col_select",
				Key:            "r4_col_key",
				Item:           gid + "#r4_col_handle",
				Join:           gid + "#r4_col_join",
				MaxItems:       16,
				EffectMode:     "pure_or_read",
				BranchOutcomes: []string{"succeeded", "failed"},
			}},
		}},
	}
	m.Canonicalize()
	_ = m.PopulateToolDefinitionDigests()
	defDig, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = defDig
	m.ConfigurationDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000030"
	mBytes, _ := json.Marshal(m)
	reg, err := generated.NewRegistry(
		generated.WithManifest(mBytes, defDig),
		generated.BindGraph(gRef, gDef),
		generated.BindTool(r4ColToolRef, tDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	cfg := &config.Resolved{
		Environment:  "development",
		Durability:   "L2",
		OutagePolicy: "suspend",
		Application:  config.ApplicationConfig{ApplicationID: "colapp", RuntimeSpecVersion: "0.1.0-alpha"},
		Limits:       config.ResolvedLimits{WallClockMS: 60000, Transitions: 32, ToolCalls: 16, Concurrency: 4, Retries: 4, StateBytes: config.MaxStateBytes},
		Policies: &config.PoliciesConfig{
			SchemaVersion: "0.1.0-alpha",
			Authorization: config.AuthorizationPolicy{
				Default: "deny",
				Grants: []config.AuthorizationGrant{{
					RuleID: "allow_read", PrincipalClass: "operator",
					Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"read"},
					Scopes: []string{"host:*"}, Environments: []string{"development"}, Actions: []string{"invoke"},
				}},
			},
			Approval: config.ApprovalPolicy{Default: "required"},
		},
		ConfigurationDigest: m.ConfigurationDigest,
	}
	st, err := store.OpenSQLite(dbPath, artRoot, false)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	rt, err := runtime.Open(runtime.OpenOptions{
		Config:   cfg,
		Manifest: m,
		Registry: reg,
		Store:    st,
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"items":["good1","bad","good2"]}`),
		Principal: runtime.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
		Wait:      true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	rec, _ := rt.GetRun(resp.RunID)
	if resp.Status != "succeeded" {
		t.Fatalf("expected non-retryable FailureDependency to flow into OnBranchOutcomes join and succeed (not suspend), got %s (failure=%+v)", resp.Status, rec.Failure)
	}
	var out r4ColOut
	_ = json.Unmarshal(rec.OutputJSON, &out)
	if out.OKCount != 2 || out.FailedCount != 1 {
		t.Fatalf("expected OKCount=2 FailedCount=1, got %+v", out)
	}
}

// =============================================================================
// 4. Default per-run RNG entropy vs explicit --random-seed 0
// =============================================================================

type r4RngIn struct{}
type r4RngState struct {
	Val int64 `json:"val"`
}
type r4RngOut struct {
	Val int64 `json:"val"`
}

func r4RngDraw(ctx flow.NodeContext, st r4RngState) (r4RngState, error) {
	n, err := ctx.RandomUint64("r", 1<<50)
	if err != nil {
		return st, err
	}
	st.Val = int64(n)
	return st, nil
}
func r4RngFinish(_ flow.NodeContext, st r4RngState) (r4RngOut, error) {
	return r4RngOut{Val: st.Val}, nil
}

func TestAlphaRound4_DefaultRandomSeedUsesPerRunEntropy(t *testing.T) {
	gid := "rngapp/task/draw/v1"
	gDef := flow.Task[r4RngIn, r4RngState, r4RngOut](flow.Chain(r4RngDraw, flow.Finish(r4RngFinish)))
	gRef := generated.GraphReference[r4RngIn, r4RngOut](gid)
	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		ApplicationID:      "rngapp",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		Graphs: []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#r4_rng_draw",
			TerminalNodes:  []string{gid + "#r4_rng_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated"},
			Limits:         manifest.GraphLimits{WallClockMS: 60000, Transitions: 32, Concurrency: 2, Retries: 2},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#r4_rng_draw", Kind: "deterministic"},
				{NodeID: gid + "#r4_rng_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#r4_rng_draw", To: gid + "#r4_rng_finish", On: "succeeded"}},
		}},
	}
	m.Canonicalize()
	defDig, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = defDig
	m.ConfigurationDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000040"
	mBytes, _ := json.Marshal(m)
	reg, err := generated.NewRegistry(
		generated.WithManifest(mBytes, defDig),
		generated.BindGraph(gRef, gDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	cfg := &config.Resolved{
		Environment:         "test",
		Durability:          "L1",
		Application:         config.ApplicationConfig{ApplicationID: "rngapp", RuntimeSpecVersion: "0.1.0-alpha"},
		Limits:              config.ResolvedLimits{WallClockMS: 60000, Transitions: 32, Concurrency: 2, Retries: 2, StateBytes: config.MaxStateBytes},
		ConfigurationDigest: m.ConfigurationDigest,
	}

	// Without HasRandomSeed (and real clock): separate runs must draw fresh entropy.
	rtEnt, err := runtime.Open(runtime.OpenOptions{Config: cfg, Manifest: m, Registry: reg, AcknowledgeL1DataLoss: true})
	if err != nil {
		t.Fatalf("Open entropy: %v", err)
	}
	defer rtEnt.Shutdown(context.Background())
	seen := map[int64]bool{}
	for i := 0; i < 5; i++ {
		resp, err := rtEnt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(`{}`),
			Principal: runtime.Principal{PrincipalID: "user:t", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			Wait:      true,
		})
		if err != nil {
			t.Fatalf("StartRun %d: %v", i, err)
		}
		rec, _ := rtEnt.GetRun(resp.RunID)
		if resp.Status != "succeeded" {
			t.Fatalf("StartRun %d status=%s failure=%+v", i, resp.Status, rec.Failure)
		}
		var out r4RngOut
		_ = json.Unmarshal(rec.OutputJSON, &out)
		seen[out.Val] = true
	}
	if len(seen) < 2 {
		t.Fatalf("expected distinct random draws across runs when no seed is set, got %v", seen)
	}

	// With explicit HasRandomSeed: true, RandomSeed: 0: repeated runs must draw identical values.
	rtDet, err := runtime.Open(runtime.OpenOptions{Config: cfg, Manifest: m, Registry: reg, RandomSeed: 0, HasRandomSeed: true, AcknowledgeL1DataLoss: true})
	if err != nil {
		t.Fatalf("Open det: %v", err)
	}
	defer rtDet.Shutdown(context.Background())
	var vals []int64
	for i := 0; i < 2; i++ {
		resp, err := rtDet.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(`{}`),
			Principal: runtime.Principal{PrincipalID: "user:t", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			Wait:      true,
		})
		if err != nil {
			t.Fatalf("StartRun det %d: %v", i, err)
		}
		rec, _ := rtDet.GetRun(resp.RunID)
		var out r4RngOut
		_ = json.Unmarshal(rec.OutputJSON, &out)
		vals = append(vals, out.Val)
	}
	if vals[0] != vals[1] {
		t.Fatalf("expected identical draws with explicit RandomSeed=0, got %d vs %d", vals[0], vals[1])
	}
}

// =============================================================================
// 5. Public SDK ergonomics: RunRecord JSON marshaling, Clock, LoadConfig, go doc
// =============================================================================

func TestAlphaRound4_PublicSDKErgonomicsAndLoadConfig(t *testing.T) {
	// 5a. RunRecord marshals InputJSON/OutputJSON as raw JSON, and unmarshals both raw JSON and legacy base64.
	rec := runtime.RunRecord{
		RunID:      "019a0000-0000-7000-8000-000000000001",
		Status:     "succeeded",
		InputJSON:  []byte(`{"message":"hello"}`),
		OutputJSON: []byte(`{"result":"world"}`),
	}
	marshaled, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("json.Marshal RunRecord: %v", err)
	}
	var asMap map[string]any
	if err := json.Unmarshal(marshaled, &asMap); err != nil {
		t.Fatalf("unmarshal RunRecord map: %v", err)
	}
	if _, ok := asMap["input_json"].(map[string]any); !ok {
		t.Fatalf("expected input_json to marshal as JSON object, got %T (%s)", asMap["input_json"], string(marshaled))
	}
	if _, ok := asMap["output_json"].(map[string]any); !ok {
		t.Fatalf("expected output_json to marshal as JSON object, got %T (%s)", asMap["output_json"], string(marshaled))
	}

	var decodedRaw runtime.RunRecord
	if err := json.Unmarshal(marshaled, &decodedRaw); err != nil {
		t.Fatalf("unmarshal raw JSON RunRecord: %v", err)
	}
	if string(decodedRaw.InputJSON) != `{"message":"hello"}` || string(decodedRaw.OutputJSON) != `{"result":"world"}` {
		t.Fatalf("round-trip mismatch: in=%s out=%s", decodedRaw.InputJSON, decodedRaw.OutputJSON)
	}

	legacyJSON := fmt.Sprintf(`{"run_id":"r1","status":"succeeded","input_json":%q,"output_json":%q}`,
		base64.StdEncoding.EncodeToString([]byte(`{"a":1}`)),
		base64.StdEncoding.EncodeToString([]byte(`{"b":2}`)),
	)
	var decodedLegacy runtime.RunRecord
	if err := json.Unmarshal([]byte(legacyJSON), &decodedLegacy); err != nil {
		t.Fatalf("unmarshal legacy base64 RunRecord: %v", err)
	}
	if string(decodedLegacy.InputJSON) != `{"a":1}` || string(decodedLegacy.OutputJSON) != `{"b":2}` {
		t.Fatalf("legacy base64 decode mismatch: in=%s out=%s", decodedLegacy.InputJSON, decodedLegacy.OutputJSON)
	}

	// 5b. runtime.Clock accepts FixedClock directly.
	var clk runtime.Clock = &runtime.FixedClock{Current: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	if clk.Now().Year() != 2026 {
		t.Fatalf("unexpected clock year: %v", clk.Now())
	}

	// 5c. runtime.LoadConfig resolves adapters & secret://env/... credentials across overlays.
	appDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(appDir, "config", "environments"), 0o755)
	_ = os.WriteFile(filepath.Join(appDir, "config", "application.yaml"), []byte(`schema_version: "0.1.0-alpha"
application_id: cfgdemo
runtime_spec_version: "0.1.0-alpha"
durability: L2
adapters:
  tickets/create/v1:
    driver: http
    endpoint: http://localhost:9000
    allow_insecure_connection: true
    credential: secret://env/WF_R4_TEST_TOKEN
    timeout: 5s
`), 0o644)
	_ = os.WriteFile(filepath.Join(appDir, "config", "environments", "staging.yaml"), []byte(`schema_version: "0.1.0-alpha"
adapters:
  tickets/create/v1:
    driver: http
    endpoint: https://staging.example.com/api
    credential: secret://env/WF_R4_TEST_TOKEN
    timeout: 12s
`), 0o644)
	t.Setenv("WF_R4_TEST_TOKEN", "tok-staging-123")

	appCfg, err := runtime.LoadConfig(appDir, "staging")
	if err != nil {
		t.Fatalf("runtime.LoadConfig: %v", err)
	}
	ad, ok := appCfg.Adapter("tickets/create/v1")
	if !ok {
		t.Fatalf("expected tickets/create/v1 adapter in AppConfig")
	}
	if ad.Endpoint != "https://staging.example.com/api" || ad.Timeout != 12*time.Second {
		t.Fatalf("unexpected resolved adapter config: %+v", ad)
	}
	tok, err := ad.ResolveCredential()
	if err != nil || tok != "tok-staging-123" {
		t.Fatalf("expected tok-staging-123, got %q err=%v", tok, err)
	}

	// 5d. artifact.CommitBytes invalid logicalRole includes regex in error message.
	_, aerr := artifact.CommitBytes(flowtest.NewNodeContext(), "Bad-Role", "text/plain", artifact.Internal, []byte("x"))
	if aerr == nil || !strings.Contains(aerr.Error(), "^[a-z][a-z0-9_]{0,63}$") {
		t.Fatalf("expected ARTIFACT_INVALID_ROLE message to include regex, got: %v", aerr)
	}

	// 5e. go doc renders runtime.RunRecord, runtime.BudgetUsage, and runtime.Clock directly.
	wfRoot := repoRootDir(t)
	for _, sym := range []struct {
		name   string
		expect string
	}{
		{"RunRecord", "WorkflowID"},
		{"BudgetUsage", "WallClockMSUsed"},
		{"Clock", "Now() time.Time"},
	} {
		cmd := exec.Command("go", "doc", "github.com/dustinnoe/wayfoundry/wayfoundry/runtime."+sym.name)
		cmd.Dir = wfRoot
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), sym.expect) {
			t.Fatalf("go doc runtime.%s did not render %q (err=%v): %s", sym.name, sym.expect, err, string(out))
		}
	}
}

// =============================================================================
// 6. CLI validation, exit codes, redaction, digest alignment & ops ergonomics
// =============================================================================

func TestAlphaRound4_CLIValidationExitCodesRedactionAndOps(t *testing.T) {
	bin := buildTestCLI(t)
	wfRoot := repoRootDir(t)
	baseDir := t.TempDir()

	// 6a. wayfoundry new: >63-char APP_ID rejected with exit 2.
	longAppID := strings.Repeat("a", 64)
	out, code := runCLI(t, bin, baseDir, nil, "new", longAppID, filepath.Join(baseDir, "longapp"))
	if code != 2 || !strings.Contains(out, "WF-NAME-001") {
		t.Fatalf("expected exit 2 WF-NAME-001 for 64-char APP_ID, got code=%d out=%s", code, out)
	}

	// 6b. wayfoundry new: omitted --module defaults cleanly to example.com/<APP_ID>.
	appDir := filepath.Join(baseDir, "r4_cli_app")
	out, code = runCLI(t, bin, baseDir, nil, "new", "r4_cli_app", appDir)
	if code != 0 {
		t.Fatalf("wayfoundry new without --module failed (code=%d): %s", code, out)
	}
	goModRaw, err := os.ReadFile(filepath.Join(appDir, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(goModRaw), "module example.com/r4_cli_app") {
		t.Fatalf("expected default module example.com/r4_cli_app, got:\n%s", string(goModRaw))
	}

	// 6c. wayfoundry new into existing repo with different APP_ID fails closed (WF-GENERATOR-012, exit 2).
	out, code = runCLI(t, bin, baseDir, nil, "new", "other_app", appDir)
	if code != 2 || !strings.Contains(out, "WF-GENERATOR-012") {
		t.Fatalf("expected exit 2 WF-GENERATOR-012 for different APP_ID in existing repo, got code=%d out=%s", code, out)
	}

	// Point go.mod at local wayfoundry module for offline compilation & execution.
	goModWithReplace := string(goModRaw) + fmt.Sprintf("\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => %s\n", filepath.ToSlash(wfRoot))
	if err := os.WriteFile(filepath.Join(appDir, "go.mod"), []byte(goModWithReplace), 0o644); err != nil {
		t.Fatalf("write go.mod replace: %v", err)
	}
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "task", "greet", "--major", "1", "--repo", appDir); code != 0 {
		t.Fatalf("generate graph failed (code=%d): %s", code, out)
	}

	// 6d. Orphan prompt_*.md.tmpl emits WF-FILE-016 warning and fails check --release (exit 2).
	orphanPrompt := filepath.Join(appDir, "app", "tasks", "greet", "v1", "prompt_unused.md.tmpl")
	if err := os.WriteFile(orphanPrompt, []byte("unused prompt\n"), 0o644); err != nil {
		t.Fatalf("write orphan prompt: %v", err)
	}
	unitWarn, err := compiler.Compile(compiler.CompileOptions{RepoRoot: appDir})
	if err != nil {
		t.Fatalf("expected non-release Compile to succeed with warning, got err: %v", err)
	}
	foundOrphanWarn := false
	for _, w := range unitWarn.Warnings {
		if strings.Contains(w.Error(), "WF-FILE-016") {
			foundOrphanWarn = true
		}
	}
	if !foundOrphanWarn {
		t.Fatalf("expected WF-FILE-016 warning for orphan prompt template, got warnings=%+v", unitWarn.Warnings)
	}
	if _, _, relErr := compiler.Check(compiler.CompileOptions{RepoRoot: appDir, Release: true}); relErr == nil || !strings.Contains(relErr.Error(), "WF-FILE-016") {
		t.Fatalf("expected check --release to fail on WF-FILE-016, got: %v", relErr)
	}
	_ = os.Remove(orphanPrompt)

	// 6e. WF-CONFIG-004 secret redaction: plaintext secret must NEVER be echoed in error output.
	appCfgPath := filepath.Join(appDir, "config", "application.yaml")
	origCfgRaw, _ := os.ReadFile(appCfgPath)
	secretSentinel := "sk-super-secret-plaintext-leak-987654321"
	badCfg := string(origCfgRaw) + fmt.Sprintf("\nadapters:\n  demo/api/v1:\n    driver: http\n    endpoint: https://api.example.com\n    credential: %s\n", secretSentinel)
	_ = os.WriteFile(appCfgPath, []byte(badCfg), 0o644)
	out, code = runCLI(t, bin, appDir, nil, "compile", "--repo", appDir)
	if code != 2 {
		t.Fatalf("expected exit 2 for invalid secret ref, got code=%d out=%s", code, out)
	}
	if strings.Contains(out, secretSentinel) {
		t.Fatalf("SECURITY VIOLATION: raw secret value leaked in WF-CONFIG-004 error output: %s", out)
	}
	_ = os.WriteFile(appCfgPath, origCfgRaw, 0o644)

	// 6f. Add an environment overlay & compile -> verify compile, manifest --environment, and inspect digests align!
	_ = os.MkdirAll(filepath.Join(appDir, "config", "environments"), 0o755)
	_ = os.WriteFile(filepath.Join(appDir, "config", "environments", "staging.yaml"), []byte("schema_version: \"0.1.0-alpha\"\nlimits:\n  wall_clock: 2m\n"), 0o644)

	compOut, code := runCLI(t, bin, appDir, nil, "compile", "--repo", appDir, "--environment", "staging")
	if code != 0 {
		t.Fatalf("compile --environment staging failed (code=%d): %s", code, compOut)
	}
	var compJSON struct {
		ConfigurationDigest       string            `json:"configuration_digest"`
		GraphConfigurationDigests map[string]string `json:"graph_configuration_digests"`
	}
	if err := json.Unmarshal([]byte(compOut), &compJSON); err != nil {
		t.Fatalf("parse compile JSON: %v\n%s", err, compOut)
	}

	manOut, code := runCLI(t, bin, appDir, nil, "manifest", "--repo", appDir, "--environment", "staging")
	if code != 0 {
		t.Fatalf("manifest --environment staging failed (code=%d): %s", code, manOut)
	}
	var manJSON manifest.ApplicationManifest
	if err := json.Unmarshal([]byte(manOut), &manJSON); err != nil {
		t.Fatalf("parse manifest JSON: %v", err)
	}
	if manJSON.ConfigurationDigest != compJSON.ConfigurationDigest {
		t.Fatalf("manifest --environment config digest %s != compile %s", manJSON.ConfigurationDigest, compJSON.ConfigurationDigest)
	}
	if len(manJSON.Graphs) != 1 || manJSON.Graphs[0].GraphConfigurationDigest != compJSON.GraphConfigurationDigests["r4_cli_app/task/greet/v1"] {
		t.Fatalf("manifest --environment graph_configuration_digest mismatch: %+v vs %+v", manJSON.Graphs, compJSON.GraphConfigurationDigests)
	}

	// 6g. wayfoundry compile on static validation error exits 2 (not 1).
	badGraphPath := filepath.Join(appDir, "app", "tasks", "greet", "v1", "graph.go")
	origGraphRaw, _ := os.ReadFile(badGraphPath)
	_ = os.WriteFile(badGraphPath, []byte("package greet\nimport \"github.com/dustinnoe/wayfoundry/wayfoundry/flow\"\nvar Graph = flow.ContextGraph[Input, State, Output](flow.Chain(Prepare, flow.Finish(Present)))\n"), 0o644)
	out, code = runCLI(t, bin, appDir, nil, "compile", "--repo", appDir)
	if code != 2 {
		t.Fatalf("expected compile validation failure to exit 2, got code=%d out=%s", code, out)
	}
	_ = os.WriteFile(badGraphPath, origGraphRaw, 0o644)
	if out, code := runCLI(t, bin, appDir, nil, "compile", "--repo", appDir); code != 0 {
		t.Fatalf("recompile failed (code=%d): %s", code, out)
	}

	// 6h. Input validation fail-fast checks on wayfoundry run (all exit 2):
	deepJSON := strings.Repeat("[", 10000) + "1" + strings.Repeat("]", 10000)
	deepFile := filepath.Join(baseDir, "deep.json")
	_ = os.WriteFile(deepFile, []byte(deepJSON), 0o644)
	if out, code := runCLI(t, bin, appDir, nil, "run", "r4_cli_app/task/greet/v1", "--repo", appDir, "--input", deepFile, "--wait"); code != 2 {
		t.Fatalf("expected 10k-deep JSON to exit 2, got code=%d out=%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "run", "r4_cli_app/task/greet/v1", "--repo", appDir, "--input-json", `{"message":"hi"}`, "--principal-class", "BAD-CLASS!", "--wait"); code != 2 {
		t.Fatalf("expected invalid --principal-class to exit 2, got code=%d out=%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "run", "r4_cli_app/task/greet/v1", "--repo", appDir, "--input-json", `{"message":"hi"}`, "--idempotency-key", strings.Repeat("k", 257), "--wait"); code != 2 {
		t.Fatalf("expected >256-byte --idempotency-key to exit 2, got code=%d out=%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "run", "r4_cli_app/task/greet/v1", "--repo", appDir, "--input-json", `{"message":"hi"}`, "--idempotency-key", "bad\nkey", "--wait"); code != 2 {
		t.Fatalf("expected control-char --idempotency-key to exit 2, got code=%d out=%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "run", "r4_cli_app/task/greet/v1", "--repo", appDir, "--input", appDir, "--wait"); code != 2 || !strings.Contains(out, "is a directory") {
		t.Fatalf("expected directory --input to exit 2 with friendly message, got code=%d out=%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "run", "r4_cli_app/task/greet/v1", "--repo", appDir, "--input", deepFile, "--input-json", `{"message":"hi"}`, "--wait"); code != 2 {
		t.Fatalf("expected mutually exclusive --input + --input-json to exit 2, got code=%d out=%s", code, out)
	}

	// 6i. Run with --input-json in staging environment and verify inspect, --checkpoints, runs list, resume, export!
	runOut, code := runCLI(t, bin, appDir, nil, "run", "r4_cli_app/task/greet/v1", "--repo", appDir, "--environment", "staging", "--input-json", `{"message":"hello-r4"}`, "--wait")
	if code != 0 {
		t.Fatalf("run --input-json failed (code=%d): %s", code, runOut)
	}
	var runSummary struct {
		RunID  string `json:"run_id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(runOut), &runSummary); err != nil || runSummary.RunID == "" || runSummary.Status != "succeeded" {
		t.Fatalf("unexpected run summary: err=%v raw=%s", err, runOut)
	}

	inspOut, code := runCLI(t, bin, appDir, nil, "inspect", runSummary.RunID, "--repo", appDir, "--environment", "staging", "--checkpoints", "--format", "json")
	if code != 0 {
		t.Fatalf("inspect --checkpoints failed (code=%d): %s", code, inspOut)
	}
	var inspJSON struct {
		GraphConfigurationDigest string             `json:"graph_configuration_digest"`
		Checkpoints              []store.Checkpoint `json:"checkpoints"`
	}
	if err := json.Unmarshal([]byte(inspOut), &inspJSON); err != nil {
		t.Fatalf("parse inspect JSON: %v", err)
	}
	if inspJSON.GraphConfigurationDigest != manJSON.Graphs[0].GraphConfigurationDigest {
		t.Fatalf("inspect graph_configuration_digest %s != manifest --environment staging %s",
			inspJSON.GraphConfigurationDigest, manJSON.Graphs[0].GraphConfigurationDigest)
	}
	if len(inspJSON.Checkpoints) == 0 {
		t.Fatalf("expected at least 1 persisted checkpoint in inspect --checkpoints")
	}

	inspTable, code := runCLI(t, bin, appDir, nil, "inspect", runSummary.RunID, "--repo", appDir, "--environment", "staging", "--checkpoints", "--format", "table")
	if code != 0 || !strings.Contains(inspTable, "CHECKPOINT_ID") {
		t.Fatalf("expected CHECKPOINT_ID in table output (code=%d):\n%s", code, inspTable)
	}

	// 6j. Resuming an already-succeeded run must exit 2 (NOT 6).
	if out, code := runCLI(t, bin, appDir, nil, "resume", runSummary.RunID, "--repo", appDir, "--environment", "staging"); code != 2 {
		t.Fatalf("expected resume on succeeded run to exit 2, got code=%d out=%s", code, out)
	}

	// 6k. export --format dir --out <existing_file> must exit 2 (NOT 1).
	existingFile := filepath.Join(baseDir, "already-a-file.txt")
	_ = os.WriteFile(existingFile, []byte("hello"), 0o644)
	if out, code := runCLI(t, bin, appDir, nil, "export", runSummary.RunID, "--repo", appDir, "--environment", "staging", "--format", "dir", "--out", existingFile); code != 2 {
		t.Fatalf("expected export --format dir to existing file to exit 2, got code=%d out=%s", code, out)
	}

	// 6l. runs list --environment, --active, and ENVIRONMENT column in table output.
	runsTable, code := runCLI(t, bin, appDir, nil, "runs", "list", "--repo", appDir, "--environment", "staging", "--format", "table")
	if code != 0 || !strings.Contains(runsTable, "ENVIRONMENT") || !strings.Contains(runsTable, "staging") {
		t.Fatalf("expected ENVIRONMENT column with staging in runs list table (code=%d):\n%s", code, runsTable)
	}
	runsDev, code := runCLI(t, bin, appDir, nil, "runs", "list", "--repo", appDir, "--environment", "development", "--format", "json")
	if code != 0 || strings.Contains(runsDev, runSummary.RunID) {
		t.Fatalf("expected --environment development to exclude staging run (code=%d): %s", code, runsDev)
	}
	runsActive, code := runCLI(t, bin, appDir, nil, "runs", "list", "--repo", appDir, "--active", "--format", "json")
	if code != 0 || strings.Contains(runsActive, runSummary.RunID) {
		t.Fatalf("expected --active to exclude succeeded run (code=%d): %s", code, runsActive)
	}

	// 6m. worker --concurrency 0 exits 2 fail-fast before dialing DB.
	if out, code := runCLI(t, bin, appDir, nil, "worker", "--repo", appDir, "--concurrency", "0"); code != 2 {
		t.Fatalf("expected worker --concurrency 0 to exit 2, got code=%d out=%s", code, out)
	}

	// 6n. doctor --strict fails with exit 2 when env secret is unset, succeeds when set, and reports non_terminal_runs.
	_ = os.WriteFile(appCfgPath, []byte(string(origCfgRaw)+"\nadapters:\n  demo/api/v1:\n    driver: http\n    endpoint: https://api.example.com\n    credential: secret://env/WF_R4_DOCTOR_SECRET\n"), 0o644)
	if out, code := runCLI(t, bin, appDir, nil, "compile", "--repo", appDir); code != 0 {
		t.Fatalf("recompile for doctor test failed: %s", out)
	}
	docOut, code := runCLI(t, bin, appDir, nil, "doctor", "--repo", appDir, "--strict")
	if code != 2 || !strings.Contains(docOut, "WF_R4_DOCTOR_SECRET") {
		t.Fatalf("expected doctor --strict to exit 2 on unset secret, got code=%d out=%s", code, docOut)
	}
	docOK, code := runCLI(t, bin, appDir, []string{"WF_R4_DOCTOR_SECRET=present"}, "doctor", "--repo", appDir, "--strict")
	if code != 0 || !strings.Contains(docOK, "non_terminal_runs") {
		t.Fatalf("expected doctor --strict with secret set to exit 0 and report non_terminal_runs, got code=%d out=%s", code, docOK)
	}

	// 6o. artifacts --help and artifacts get --help polish.
	artHelp, code := runCLI(t, bin, appDir, nil, "artifacts", "--help")
	if code != 0 || !strings.Contains(artHelp, "artifacts list") || !strings.Contains(artHelp, "artifacts get") {
		t.Fatalf("expected expanded artifacts --help (code=%d): %s", code, artHelp)
	}
	artGetHelp, code := runCLI(t, bin, appDir, nil, "artifacts", "get", "--help")
	if code != 0 || strings.Contains(artGetHelp, "(default: 1) (default 1)") {
		t.Fatalf("expected no duplicate default text in artifacts get --help (code=%d): %s", code, artGetHelp)
	}
}

// =============================================================================
// 7. Landing page quickstart snippet sanity
// =============================================================================

func TestAlphaRound4_LandingPageSnippets(t *testing.T) {
	monoRoot := filepath.Dir(repoRootDir(t))
	idxRaw, err := os.ReadFile(filepath.Join(monoRoot, "landing", "index.html"))
	if err != nil {
		t.Fatalf("read landing/index.html: %v", err)
	}
	idxStr := string(idxRaw)
	if strings.Contains(idxStr, "hero-cmd") {
		t.Fatalf("expected landing/index.html to omit hero-cmd bar (belongs in repo README.md)")
	}
	readmeRaw, err := os.ReadFile(filepath.Join(monoRoot, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	readmeStr := string(readmeRaw)
	tidyIdx := strings.Index(readmeStr, "go -C ./my-triage-app mod tidy")
	compileIdx := strings.Index(readmeStr, "wayfoundry compile --repo ./my-triage-app")
	if tidyIdx < 0 || compileIdx < 0 || tidyIdx > compileIdx {
		t.Fatalf("expected README.md quickstart to include go -C ./my-triage-app mod tidy before wayfoundry compile --repo ./my-triage-app")
	}
	appJSRaw, err := os.ReadFile(filepath.Join(monoRoot, "landing", "app.js"))
	if err != nil {
		t.Fatalf("read landing/app.js: %v", err)
	}
	if !strings.Contains(string(appJSRaw), `--input-json '{"message":"hello"}'`) {
		t.Fatalf("expected landing/app.js run tab to use --input-json '{\"message\":\"hello\"}'")
	}
}
