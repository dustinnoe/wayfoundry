package tests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/visual"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Shared test principals
var (
	opPrincipal = runtime.Principal{
		PrincipalID:          "user:operator_1",
		PrincipalClass:       "operator",
		AuthenticationMethod: "oidc",
		Assurance:            "substantial",
	}
	approverPrincipal = runtime.Principal{
		PrincipalID:          "user:approver_1",
		PrincipalClass:       "approver",
		AuthenticationMethod: "oidc",
		Assurance:            "high",
	}
)

func baseSource() manifest.SourceLocation {
	return manifest.SourceLocation{
		Path:        "app/tasks/test/v1/graph.go",
		StartLine:   1,
		StartColumn: 1,
		EndLine:     10,
		EndColumn:   2,
		Digest:      canon.DigestBytes([]byte("test")),
	}
}

func defaultGraphLimits() manifest.GraphLimits {
	return manifest.GraphLimits{
		WallClockMS: config.DefaultWallClockMS,
		Transitions: config.DefaultTransitions,
		ModelCalls:  config.DefaultModelCalls,
		ToolCalls:   config.DefaultToolCalls,
		Retries:     config.DefaultRetries,
		Concurrency: config.DefaultConcurrency,
	}
}

func makeManifest(appID string, durability string, graphs []manifest.GraphRecord, tools []manifest.ToolRecord) *manifest.ApplicationManifest {
	rec := manifest.RecoveryPolicy{CheckpointPolicy: "none", ResumePolicy: "restart_only"}
	if durability == "L2" {
		rec = manifest.RecoveryPolicy{CheckpointPolicy: "node_boundaries", ResumePolicy: "pinned_definition"}
	}
	var contracts []manifest.ContractRecord
	for i := range graphs {
		g := &graphs[i]
		g.Recovery = rec
		if g.Source.Path == "" {
			g.Source = baseSource()
		}
		if g.Limits.WallClockMS == 0 {
			g.Limits = defaultGraphLimits()
		}
		if g.InputSchema == "" {
			g.InputSchema = appID + "/contract/" + g.Category + "/g/input/v1"
			g.StateSchema = appID + "/contract/" + g.Category + "/g/state/v1"
			g.OutputSchema = appID + "/contract/" + g.Category + "/g/output/v1"
		}
		for j := range g.Nodes {
			if g.Nodes[j].Source.Path == "" {
				g.Nodes[j].Source = baseSource()
			}
		}
		g.PublicContract = manifest.BuildGraphPublicContract(1, map[string]bool{"succeeded": true, "empty": true, "failed": true, "partially_completed": true, "outcome_unknown": true})
		contracts = append(contracts, manifest.ContractRecord{
			ContractID: g.InputSchema,
			Kind:       "graph_input",
			SchemaRef:  "urn:wayfoundry:contract:test:in:v1",
			Version:    "1.0.0",
			Digest:     canon.DigestBytes([]byte("{}")),
		})
	}
	for i := range tools {
		t := &tools[i]
		if t.Source.Path == "" {
			t.Source = baseSource()
		}
		if t.InputSchema == "" {
			t.InputSchema = appID + "/contract/tool/ns/t/input/v1"
			t.OutputSchema = appID + "/contract/tool/ns/t/output/v1"
		}
		t.PublicContract = manifest.BuildToolPublicContract(1, t.Effects)
	}
	m := &manifest.ApplicationManifest{
		SchemaVersion:       wayfoundry.SpecVersion,
		RuntimeSpecVersion:  wayfoundry.SpecVersion,
		CoreSpecVersion:     wayfoundry.CoreSpecVersion,
		CoreSourceCommit:    wayfoundry.CoreSourceCommit,
		ApplicationID:       appID,
		ConfigurationDigest: canon.DigestBytes([]byte("cfg")),
		Graphs:              graphs,
		Tools:               tools,
		Contracts:           contracts,
	}
	m.Canonicalize()
	_ = m.PopulateToolDefinitionDigests()
	dig, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = dig
	return m
}

// -----------------------------------------------------------------------------
// Capability 1: Linear flow.Chain, Auto-Init, Finish (succeeded, empty, failed)
// -----------------------------------------------------------------------------

type chainInput struct {
	Mode string `json:"mode"`
	Text string `json:"text"`
}
type chainState struct {
	chainInput
	Upper string `json:"upper"`
}
type chainOutput struct {
	Result string `json:"result"`
}

func chainPrepare(_ flow.NodeContext, st chainState) (chainState, error) {
	st.Upper = strings.ToUpper(st.Text)
	return st, nil
}

func chainPresent(_ flow.NodeContext, st chainState) (chainOutput, error) {
	switch st.Mode {
	case "empty":
		return chainOutput{}, flow.Empty()
	case "fail":
		return chainOutput{}, flow.Fail(tool.NewFailure("EXPLICIT_FAIL", tool.FailurePermanent, "requested failure"))
	case "panic":
		panic("boom secret=sk-1234567890abcdef123456")
	default:
		return chainOutput{Result: st.Upper}, nil
	}
}

func TestCapability_LinearChainAndOutcomes(t *testing.T) {
	const gid = "demo/task/linear-chain/v1"
	ref := generated.GraphReference[chainInput, chainOutput](gid)
	def := flow.Task[chainInput, chainState, chainOutput](
		flow.Chain(chainPrepare, flow.Finish(chainPresent)),
	)
	reg, err := generated.NewRegistry(generated.BindGraph(ref, def))
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#chain_prepare",
		TerminalNodes:  []string{gid + "#chain_present"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "mode", StateField: "mode"}, {InputField: "text", StateField: "text"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#chain_prepare", Kind: "deterministic"},
			{NodeID: gid + "#chain_present", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: gid + "#edge/chain_prepare_to_chain_present", From: gid + "#chain_prepare", To: gid + "#chain_present", On: "succeeded"},
		},
	}}, nil)

	clk := &runtime.FixedClock{Current: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	rt, err := runtime.Open(runtime.OpenOptions{
		Config:   config.DefaultL1("demo"),
		Manifest: m,
		Registry: reg,
		Clock:    clk,
		UUIDs:    runtime.NewDeterministicUUIDs(clk.Current),
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	// 1. Succeeded + Idempotent StartRun repeat + conflict detection (WF-API-002..003)
	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        gid,
		InputJSON:      []byte(`{"mode":"ok","text":"hello"}`),
		Principal:      opPrincipal,
		IdempotencyKey: "req-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("StartRun ok: %v", err)
	}
	if resp.Status != "succeeded" {
		t.Fatalf("expected succeeded, got %s", resp.Status)
	}
	proj, err := rt.InspectRun(resp.RunID)
	if err != nil {
		t.Fatalf("InspectRun: %v", err)
	}
	if proj.Terminal == nil || proj.Terminal.Status != "succeeded" {
		t.Fatalf("unexpected terminal: %+v", proj.Terminal)
	}
	outMap, _ := proj.Terminal.Output.(map[string]any)
	if outMap["result"] != "HELLO" {
		t.Fatalf("expected HELLO, got %v", outMap["result"])
	}

	// Idempotent repeat returns identical workflow_id and run_id
	rep, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        gid,
		InputJSON:      []byte(`{"mode":"ok","text":"hello"}`),
		Principal:      opPrincipal,
		IdempotencyKey: "req-1",
		Wait:           true,
	})
	if err != nil || rep.RunID != resp.RunID || rep.WorkflowID != resp.WorkflowID {
		t.Fatalf("idempotent repeat mismatch: got %+v err=%v", rep, err)
	}

	// Reusing same key with different input returns conflict
	if _, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        gid,
		InputJSON:      []byte(`{"mode":"ok","text":"different"}`),
		Principal:      opPrincipal,
		IdempotencyKey: "req-1",
		Wait:           true,
	}); err == nil {
		t.Fatalf("expected conflict on idempotency key reuse with different input")
	}

	// 2. Empty terminal outcome
	respEmpty, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"mode":"empty","text":"x"}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if err != nil || respEmpty.Status != "empty" {
		t.Fatalf("expected empty, got %+v err=%v", respEmpty, err)
	}

	// 3. Explicit Fail outcome
	respFail, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"mode":"fail","text":"x"}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if err != nil || respFail.Status != "failed" {
		t.Fatalf("expected failed, got %+v err=%v", respFail, err)
	}

	// 4. Panic containment -> redacted bug failure (WF-ERROR-006)
	respPanic, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"mode":"panic","text":"x"}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if err != nil || respPanic.Status != "failed" {
		t.Fatalf("expected failed on panic, got %+v err=%v", respPanic, err)
	}
	panicRun, _ := rt.GetRun(respPanic.RunID)
	if panicRun.Failure == nil || panicRun.Failure.Kind != "bug" || strings.Contains(panicRun.Failure.Message, "sk-12345") {
		t.Fatalf("expected redacted bug failure, got %+v", panicRun.Failure)
	}
}

// -----------------------------------------------------------------------------
// Capability 2: flow.Edges + flow.Router (Route key, Default fallback, error)
// -----------------------------------------------------------------------------

type routerInput struct {
	Target string `json:"target"`
}
type routerState struct {
	routerInput
	Chosen string `json:"chosen"`
}
type routerOutput struct {
	Chosen string `json:"chosen"`
}

func decideRoute(_ flow.NodeContext, st routerState) (flow.Route, error) {
	if st.Target == "err" {
		return "", errors.New("router failed")
	}
	return flow.Route(st.Target), nil
}
func handleAlpha(_ flow.NodeContext, st routerState) (routerState, error) {
	st.Chosen = "alpha_branch"
	return st, nil
}
func handleFallback(_ flow.NodeContext, st routerState) (routerState, error) {
	st.Chosen = "default_branch"
	return st, nil
}
func finishRoute(_ flow.NodeContext, st routerState) (routerOutput, error) {
	return routerOutput{Chosen: st.Chosen}, nil
}

func TestCapability_RouterAndDefault(t *testing.T) {
	const gid = "demo/task/router-test/v1"
	ref := generated.GraphReference[routerInput, routerOutput](gid)
	def := flow.Task[routerInput, routerState, routerOutput](
		flow.Edges(
			flow.StartAt(flow.Router(decideRoute)),
			flow.Edge(decideRoute, handleAlpha).Route("alpha"),
			flow.Edge(decideRoute, handleFallback).Default(),
			flow.Edge(handleAlpha, flow.Finish(finishRoute)),
			flow.Edge(handleFallback, finishRoute),
		),
	)
	reg, _ := generated.NewRegistry(generated.BindGraph(ref, def))
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#decide_route",
		TerminalNodes:  []string{gid + "#finish_route"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#decide_route", Kind: "router"},
			{NodeID: gid + "#handle_alpha", Kind: "deterministic"},
			{NodeID: gid + "#handle_fallback", Kind: "deterministic"},
			{NodeID: gid + "#finish_route", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: gid + "#edge/decide_route_to_handle_alpha", From: gid + "#decide_route", To: gid + "#handle_alpha", On: "route", RouteKey: "alpha"},
			{EdgeID: gid + "#edge/decide_route_to_handle_fallback", From: gid + "#decide_route", To: gid + "#handle_fallback", On: "default"},
			{EdgeID: gid + "#edge/handle_alpha_to_finish_route", From: gid + "#handle_alpha", To: gid + "#finish_route", On: "succeeded"},
			{EdgeID: gid + "#edge/handle_fallback_to_finish_route", From: gid + "#handle_fallback", To: gid + "#finish_route", On: "succeeded"},
		},
	}}, nil)

	rt, _ := runtime.Open(runtime.OpenOptions{Config: config.DefaultL1("demo"), Manifest: m, Registry: reg})
	defer rt.Shutdown(context.Background())

	// Matched route
	r1, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{GraphID: gid, InputJSON: []byte(`{"target":"alpha"}`), Principal: opPrincipal, Wait: true})
	p1, _ := rt.InspectRun(r1.RunID)
	if p1.Terminal.Output.(map[string]any)["chosen"] != "alpha_branch" {
		t.Fatalf("expected alpha_branch, got %+v", p1.Terminal)
	}

	// Unmatched route selects Default
	r2, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{GraphID: gid, InputJSON: []byte(`{"target":"something_else"}`), Principal: opPrincipal, Wait: true})
	p2, _ := rt.InspectRun(r2.RunID)
	if p2.Terminal.Output.(map[string]any)["chosen"] != "default_branch" {
		t.Fatalf("expected default_branch, got %+v", p2.Terminal)
	}

	// Router error fails graph (WF-FLOW-003)
	r3, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{GraphID: gid, InputJSON: []byte(`{"target":"err"}`), Principal: opPrincipal, Wait: true})
	if r3.Status != "failed" {
		t.Fatalf("expected failed on router error, got %s", r3.Status)
	}
}

// -----------------------------------------------------------------------------
// Capability 3: flow.Parallel (isolated branches, declaration-order Join, IndependentEffects disjoint-scope proof)
// -----------------------------------------------------------------------------

type parInput struct {
	ScopeA string `json:"scope_a"`
	ScopeB string `json:"scope_b"`
}
type parState struct {
	parInput
	ResA   string   `json:"res_a"`
	ResB   string   `json:"res_b"`
	Merged []string `json:"merged"`
}
type parOutput struct {
	Merged []string `json:"merged"`
}

type writeIn struct {
	Target string `json:"target"`
}
type writeOut struct {
	Done string `json:"done"`
}

var parWriteToolRef = generated.ToolReference[writeIn, writeOut]("demo/tool/fs/write/v1")

func parFork(_ flow.NodeContext, st parState) (parState, error) { return st, nil }
func parBranchA(ctx flow.NodeContext, st parState) (parState, error) {
	// Mutate slice to verify isolation from branch B (WF-STATE-005)
	st.Merged = append(st.Merged, "from_A")
	out := tool.Call(ctx, parWriteToolRef, writeIn{Target: st.ScopeA})
	if out.Status() != tool.StatusOK {
		return st, out.Err()
	}
	v, _ := out.Output()
	st.ResA = v.Done
	return st, nil
}
func parBranchB(ctx flow.NodeContext, st parState) (parState, error) {
	st.Merged = append(st.Merged, "from_B")
	out := tool.Call(ctx, parWriteToolRef, writeIn{Target: st.ScopeB})
	if out.Status() != tool.StatusOK {
		return st, out.Err()
	}
	v, _ := out.Output()
	st.ResB = v.Done
	return st, nil
}
func parJoin(_ flow.NodeContext, br flow.Branches[parState]) (parState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		if i == 0 {
			st.ResA = bs.ResA
			st.Merged = append(st.Merged, "0:"+bs.ResA)
		} else {
			st.ResB = bs.ResB
			st.Merged = append(st.Merged, "1:"+bs.ResB)
		}
	}
	return st, nil
}
func parFinish(_ flow.NodeContext, st parState) (parOutput, error) {
	return parOutput{Merged: st.Merged}, nil
}

func TestCapability_ParallelAndDisjointScopeProof(t *testing.T) {
	const gid = "demo/task/parallel-test/v1"
	const tid = "demo/tool/fs/write/v1"
	gRef := generated.GraphReference[parInput, parOutput](gid)
	gDef := flow.Task[parInput, parState, parOutput](
		flow.Uses(parWriteToolRef),
		flow.Edges(
			flow.StartAt(parFork),
			flow.Edge(parJoin, flow.Finish(parFinish)),
		),
		flow.Parallel("writers", parFork, parBranchA, parBranchB).
			IndependentEffects().
			Join(parJoin),
	)
	tDef := tool.Write[writeIn, writeOut](
		func(_ tool.Context, in writeIn) tool.Outcome[writeOut] {
			return tool.OK(writeOut{Done: "wrote:" + in.Target})
		},
		tool.Scope("bucket:{target}"),
		tool.NeverAutoRetry(),
	)
	reg, err := generated.NewRegistry(
		generated.BindGraph(gRef, gDef),
		generated.BindTool(parWriteToolRef, tDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#par_fork",
		TerminalNodes:  []string{gid + "#par_finish"},
		DeclaredTools:  []string{tid},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "scope_a", StateField: "scope_a"}, {InputField: "scope_b", StateField: "scope_b"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#par_fork", Kind: "deterministic"},
			{NodeID: gid + "#par_branch_a", Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#par_branch_b", Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#par_join", Kind: "join"},
			{NodeID: gid + "#par_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: gid + "#edge/par_fork_to_par_branch_a", From: gid + "#par_fork", To: gid + "#par_branch_a", On: "succeeded"},
			{EdgeID: gid + "#edge/par_fork_to_par_branch_b", From: gid + "#par_fork", To: gid + "#par_branch_b", On: "succeeded"},
			{EdgeID: gid + "#edge/par_branch_a_to_par_join", From: gid + "#par_branch_a", To: gid + "#par_join", On: "succeeded"},
			{EdgeID: gid + "#edge/par_branch_b_to_par_join", From: gid + "#par_branch_b", To: gid + "#par_join", On: "succeeded"},
			{EdgeID: gid + "#edge/par_join_to_par_finish", From: gid + "#par_join", To: gid + "#par_finish", On: "succeeded"},
		},
		ParallelGroups: []manifest.ParallelGroupRecord{{
			GroupID:          gid + "#parallel/writers",
			ForkNode:         gid + "#par_fork",
			BranchEntryNodes: []string{gid + "#par_branch_a", gid + "#par_branch_b"},
			JoinNode:         gid + "#par_join",
			EffectMode:       "declared_independent",
			Mode:             "isolated",
		}},
	}}, []manifest.ToolRecord{{
		ToolID:         tid,
		MajorVersion:   1,
		Effects:        []string{"write"},
		ResourceScopes: []string{"bucket:{target}"},
		RetryPolicy:    "never_auto_retry",
	}})

	// Configure trusted waiver so parallel writes run immediately without blocking on approval
	cfg := config.DefaultL1("demo")
	cfg.HasExplicitPolicies = true
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{{
				RuleID: "allow_write", PrincipalClass: "operator",
				Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"write"},
				Scopes: []string{"bucket:*", "bucket:*/*"}, Environments: []string{"test"}, Actions: []string{"invoke"},
			}},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{
				{RuleID: "waive_one", RequesterPrincipalClass: "operator", Graph: gid, Tool: tid, Effects: []string{"write"}, Scope: "bucket:*", Environment: "test", Action: "invoke", Definition: "current", Decision: "trusted_waiver", Validity: "1h"},
				{RuleID: "waive_two", RequesterPrincipalClass: "operator", Graph: gid, Tool: tid, Effects: []string{"write"}, Scope: "bucket:*/*", Environment: "test", Action: "invoke", Definition: "current", Decision: "trusted_waiver", Validity: "1h"},
			},
		},
	}

	rt, err := runtime.Open(runtime.OpenOptions{Config: cfg, Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	// 1. Disjoint scopes SUCCEED and join in declaration order (0 then 1)
	r1, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"scope_a":"alpha","scope_b":"beta"}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if err != nil || r1.Status != "succeeded" {
		t.Fatalf("expected succeeded for disjoint parallel scopes, got %+v err=%v", r1, err)
	}
	p1, _ := rt.InspectRun(r1.RunID)
	merged := p1.Terminal.Output.(map[string]any)["merged"].([]any)
	if len(merged) != 2 || merged[0] != "0:wrote:alpha" || merged[1] != "1:wrote:beta" {
		t.Fatalf("unexpected join order/result: %v", merged)
	}

	// 2. Overlapping scopes ("alpha" and "alpha/sub") FAIL disjoint-scope proof (WF-DSL-011)
	r2, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"scope_a":"alpha","scope_b":"alpha/sub"}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if err != nil || r2.Status != "failed" {
		t.Fatalf("expected failed on overlapping parallel mutating scopes, got %+v err=%v", r2, err)
	}
	rec2, _ := rt.GetRun(r2.RunID)
	if rec2.Failure == nil || rec2.Failure.Code != "CONCURRENT_SCOPE_OVERLAP" {
		t.Fatalf("expected CONCURRENT_SCOPE_OVERLAP failure, got %+v", rec2.Failure)
	}
}

// -----------------------------------------------------------------------------
// Capability 4: flow.Collection (keys validation, duplicate rejection, empty collection, selector-order join)
// -----------------------------------------------------------------------------

type collItem struct {
	ID  string `json:"id"`
	Val int    `json:"val"`
}
type collInput struct {
	Items []collItem `json:"items"`
}
type collState struct {
	collInput
	ItemSum int      `json:"item_sum"`
	Keys    []string `json:"keys"`
	Total   int      `json:"total"`
}
type collOutput struct {
	Keys  []string `json:"keys"`
	Total int      `json:"total"`
}

func selectItems(_ flow.NodeContext, st collState) ([]collItem, error) { return st.Items, nil }
func itemKey(it collItem) string                                       { return it.ID }
func processItem(ctx flow.ItemContext[collItem], st collState) (collState, error) {
	st.ItemSum = ctx.Item().Val * 2
	return st, nil
}
func joinItems(_ flow.NodeContext, br flow.Branches[collState]) (collState, error) {
	st := br.Base()
	st.Keys = []string{}
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		st.Keys = append(st.Keys, b.Key())
		st.Total += bs.ItemSum
	}
	return st, nil
}
func finishColl(_ flow.NodeContext, st collState) (collOutput, error) {
	return collOutput{Keys: st.Keys, Total: st.Total}, nil
}

func TestCapability_Collection(t *testing.T) {
	const gid = "demo/task/collection-test/v1"
	ref := generated.GraphReference[collInput, collOutput](gid)
	def := flow.Task[collInput, collState, collOutput](
		flow.Edges(
			flow.StartAt(selectItems),
			flow.Edge(joinItems, flow.Finish(finishColl)),
		),
		flow.Collection[collState, collItem]("batch", selectItems, itemKey, processItem).Max(3).Join(joinItems),
	)
	reg, _ := generated.NewRegistry(generated.BindGraph(ref, def))
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#select_items",
		TerminalNodes:  []string{gid + "#finish_coll"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "items", StateField: "items"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#select_items", Kind: "deterministic"},
			{NodeID: gid + "#process_item", Kind: "deterministic"},
			{NodeID: gid + "#join_items", Kind: "join"},
			{NodeID: gid + "#finish_coll", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: gid + "#edge/join_items_to_finish_coll", From: gid + "#join_items", To: gid + "#finish_coll", On: "succeeded"},
		},
		Collections: []manifest.CollectionRecord{{
			CollectionID: "batch",
			Selector:     gid + "#select_items",
			Key:          gid + "#item_key",
			Item:         gid + "#process_item",
			Join:         gid + "#join_items",
			MaxItems:     3,
			EffectMode:   "pure_or_read",
		}},
	}}, nil)

	rt, _ := runtime.Open(runtime.OpenOptions{Config: config.DefaultL1("demo"), Manifest: m, Registry: reg})
	defer rt.Shutdown(context.Background())

	// 1. Normal collection preserves selector order
	r1, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"items":[{"id":"k1","val":10},{"id":"k2","val":20}]}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if r1.Status != "succeeded" {
		t.Fatalf("expected succeeded, got %s", r1.Status)
	}
	p1, _ := rt.InspectRun(r1.RunID)
	out1 := p1.Terminal.Output.(map[string]any)
	if out1["total"] != float64(60) {
		t.Fatalf("expected total 60, got %v", out1["total"])
	}

	// 2. Empty collection proceeds directly to join (WF-DSL-009)
	r2, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"items":[]}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if r2.Status != "succeeded" {
		t.Fatalf("expected succeeded for empty collection, got %s", r2.Status)
	}

	// 3. Duplicate keys rejected before starting any item (WF-DSL-009)
	r3, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"items":[{"id":"dup","val":1},{"id":"dup","val":2}]}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if r3.Status != "failed" {
		t.Fatalf("expected failed on duplicate keys, got %s", r3.Status)
	}
	rec3, _ := rt.GetRun(r3.RunID)
	if rec3.Failure.Code != "COLLECTION_DUPLICATE_KEY" {
		t.Fatalf("expected COLLECTION_DUPLICATE_KEY, got %+v", rec3.Failure)
	}

	// 4. Exceeding MaxItems rejected
	r4, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   gid,
		InputJSON: []byte(`{"items":[{"id":"a","val":1},{"id":"b","val":2},{"id":"c","val":3},{"id":"d","val":4}]}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if r4.Status != "failed" {
		t.Fatalf("expected failed on exceeding MaxItems, got %s", r4.Status)
	}
}

// -----------------------------------------------------------------------------
// Capability 5: flow.Loop (bounded cycle with MaxVisits + budget_exhausted)
// -----------------------------------------------------------------------------

type loopInput struct {
	TargetCount int `json:"target_count"`
}
type loopState struct {
	loopInput
	Count int `json:"count"`
}
type loopOutput struct {
	FinalCount int `json:"final_count"`
}

func loopStep(_ flow.NodeContext, st loopState) (loopState, error) {
	st.Count++
	return st, nil
}
func loopCheck(_ flow.NodeContext, st loopState) (flow.Route, error) {
	if st.Count >= st.TargetCount {
		return "done", nil
	}
	return "again", nil
}
func loopDone(_ flow.NodeContext, st loopState) (loopOutput, error) {
	return loopOutput{FinalCount: st.Count}, nil
}

func TestCapability_BoundedLoop(t *testing.T) {
	const gid = "demo/task/loop-test/v1"
	ref := generated.GraphReference[loopInput, loopOutput](gid)
	def := flow.Task[loopInput, loopState, loopOutput](
		flow.Edges(
			flow.StartAt(loopStep),
			flow.Edge(loopStep, flow.Router(loopCheck)),
			flow.Edge(loopCheck, loopStep).Route("again"),
			flow.Edge(loopCheck, flow.Finish(loopDone)).Default(),
		),
		flow.Loop("retry_loop").Header(loopStep).MaxVisits(3),
	)
	reg, _ := generated.NewRegistry(generated.BindGraph(ref, def))
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#loop_step",
		TerminalNodes:  []string{gid + "#loop_done"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target_count", StateField: "target_count"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#loop_step", Kind: "deterministic"},
			{NodeID: gid + "#loop_check", Kind: "router"},
			{NodeID: gid + "#loop_done", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: gid + "#edge/loop_step_to_loop_check", From: gid + "#loop_step", To: gid + "#loop_check", On: "succeeded"},
			{EdgeID: gid + "#edge/loop_check_to_loop_step", From: gid + "#loop_check", To: gid + "#loop_step", On: "route", RouteKey: "again"},
			{EdgeID: gid + "#edge/loop_check_to_loop_done", From: gid + "#loop_check", To: gid + "#loop_done", On: "default"},
		},
		Loops: []manifest.LoopRecord{{LoopID: "retry_loop", Header: gid + "#loop_step", MaxVisits: 3}},
	}}, nil)

	rt, _ := runtime.Open(runtime.OpenOptions{Config: config.DefaultL1("demo"), Manifest: m, Registry: reg})
	defer rt.Shutdown(context.Background())

	// Target 3 visits succeeds (visits 1, 2, 3)
	r1, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{GraphID: gid, InputJSON: []byte(`{"target_count":3}`), Principal: opPrincipal, Wait: true})
	if r1.Status != "succeeded" {
		t.Fatalf("expected succeeded for 3 visits, got %s", r1.Status)
	}
	p1, _ := rt.InspectRun(r1.RunID)
	if p1.Terminal.Output.(map[string]any)["final_count"] != float64(3) {
		t.Fatalf("expected final_count 3, got %v", p1.Terminal.Output)
	}

	// Target 5 visits hits MaxVisits=3 -> budget_exhausted (WF-FLOW-006)
	r2, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{GraphID: gid, InputJSON: []byte(`{"target_count":5}`), Principal: opPrincipal, Wait: true})
	if r2.Status != "failed" {
		t.Fatalf("expected failed on exceeding MaxVisits, got %s", r2.Status)
	}
	rec2, _ := rt.GetRun(r2.RunID)
	if rec2.Failure.Kind != "budget_exhausted" || rec2.Failure.Code != "LOOP_MAX_VISITS_EXCEEDED" {
		t.Fatalf("expected LOOP_MAX_VISITS_EXCEEDED, got %+v", rec2.Failure)
	}
}

// -----------------------------------------------------------------------------
// Capability 6 & 7 & 8 & 9 & 10 & 11:
// Orchestrator -> ContextGraph (Read tool with retry + mock Model) + Task (Write tool + Approval + Artifacts + Now/RandomUint64)
// -----------------------------------------------------------------------------

type subCtxIn struct {
	Query string `json:"query"`
}
type subCtxState struct {
	subCtxIn
	RawHit string `json:"raw_hit"`
	Ranked string `json:"ranked"`
}
type subCtxOut struct {
	Ranked string `json:"ranked"`
}

type readToolIn struct {
	Query string `json:"query"`
}
type readToolOut struct {
	Hit string `json:"hit"`
}

type rankView struct {
	Query string `json:"query"`
	Hit   string `json:"hit"`
}
type rankResp struct {
	Top string `json:"top"`
}

type orchIn struct {
	Repo  string `json:"repo"`
	Query string `json:"query"`
}
type orchState struct {
	orchIn
	Ranked   string        `json:"ranked"`
	Recorded string        `json:"recorded"`
	Summary  *artifact.Ref `json:"summary,omitempty"`
}
type orchOut struct {
	Ranked   string       `json:"ranked"`
	Recorded string       `json:"recorded"`
	Summary  artifact.Ref `json:"summary"`
}

var (
	subCtxRef    = generated.GraphReference[subCtxIn, subCtxOut]("demo/context/search-ctx/v1")
	readToolRef  = generated.ToolReference[readToolIn, readToolOut]("demo/tool/search/read/v1")
	orchGraphRef = generated.GraphReference[orchIn, orchOut]("demo/orchestrator/full-flow/v1")
)

func fetchRead(ctx flow.NodeContext, st subCtxState) (subCtxState, error) {
	out := tool.Call(ctx, readToolRef, readToolIn{Query: st.Query})
	if out.Status() != tool.StatusOK {
		return st, out.Err()
	}
	v, _ := out.Output()
	st.RawHit = v.Hit
	return st, nil
}
func rankModel(ctx flow.NodeContext, st subCtxState) (subCtxState, error) {
	resp, err := model.Structured[rankView, rankResp](ctx, "ranker", rankView{Query: st.Query, Hit: st.RawHit})
	if err != nil {
		return st, err
	}
	st.Ranked = resp.Top
	return st, nil
}
func finishCtx(_ flow.NodeContext, st subCtxState) (subCtxOut, error) {
	return subCtxOut{Ranked: st.Ranked}, nil
}

func mapToCtx(st orchState) (subCtxIn, error) {
	return subCtxIn{Query: st.Query}, nil
}
func reduceCtx(_ flow.NodeContext, st orchState, out subCtxOut) (orchState, error) {
	st.Ranked = out.Ranked
	return st, nil
}

type gatePreview struct {
	Summary string `json:"summary"`
}

func approveGate(_ flow.NodeContext, st orchState) (flow.ApprovalRequest[gatePreview], error) {
	return flow.ApprovalRequest[gatePreview]{
		Summary:        "Approve summary commit for " + st.Repo,
		Preview:        gatePreview{Summary: st.Ranked},
		ExpiresAfterMS: 60000,
	}, nil
}

func recordAndCommit(ctx flow.NodeContext, st orchState) (orchState, error) {
	ts, err := ctx.Now("commit_time")
	if err != nil {
		return st, err
	}
	rnd, err := ctx.RandomUint64("salt", 1000)
	if err != nil {
		return st, err
	}
	st.Recorded = fmt.Sprintf("%s#%d", canon.FormatTimestamp(ts), rnd)
	ref, err := artifact.CommitJSON(ctx, "triage_summary", artifact.Confidential, map[string]any{
		"ranked":   st.Ranked,
		"recorded": st.Recorded,
	})
	if err != nil {
		return st, err
	}
	// Verify immediate ReadJSON succeeds and matches
	readBack, err := artifact.ReadJSON[map[string]any](ctx, ref)
	if err != nil {
		return st, err
	}
	if readBack["ranked"] != st.Ranked {
		return st, flow.Fail(tool.NewFailure("ARTIFACT_READBACK_MISMATCH", tool.FailureBug, "readback mismatch"))
	}
	st.Summary = &ref
	return st, nil
}

func finishOrch(_ flow.NodeContext, st orchState) (orchOut, error) {
	return orchOut{Ranked: st.Ranked, Recorded: st.Recorded, Summary: *st.Summary}, nil
}

type deterministicMockProvider struct {
	calls atomic.Int32
}

func (p *deterministicMockProvider) Invoke(_ context.Context, req model.Request) (model.Response, *model.ProviderError) {
	n := p.calls.Add(1)
	if n == 1 {
		// First attempt returns transient rate_limited to verify model retry budget & events (WF-MODEL-007)
		return model.Response{}, &model.ProviderError{
			Kind:        model.ErrRateLimited,
			SafeMessage: "try again",
			Retryable:   true,
			Usage:       model.UnavailableUsage(),
		}
	}
	return model.Response{
		StructuredJSON:    []byte(`{"top":"ranked:` + strings.TrimSpace(req.Prompt) + `"}`),
		ProviderRequestID: "mock-req-2",
		Usage:             model.ProviderUsage(42, 12, 150),
	}, nil
}

func TestCapability_FullOrchestratorModelToolApprovalArtifactAndVisual(t *testing.T) {
	var readCalls atomic.Int32
	readToolDef := tool.Read[readToolIn, readToolOut](
		func(_ tool.Context, in readToolIn) tool.Outcome[readToolOut] {
			if readCalls.Add(1) == 1 {
				// First call returns transient retryable timeout -> exercises safe_retry (WF-LIMIT-004)
				return tool.Fail[readToolOut](tool.NewFailure("TEMP_TIMEOUT", tool.FailureTimeout, "transient timeout"))
			}
			return tool.OK(readToolOut{Hit: "hit:" + in.Query})
		},
		tool.Scope("search:{query}"),
	)

	ctxDef := flow.ContextGraph[subCtxIn, subCtxState, subCtxOut](
		flow.Uses(readToolRef),
		flow.Models("ranker"),
		flow.Chain(fetchRead, rankModel, flow.Finish(finishCtx)),
	)
	orchDef := flow.Orchestrator[orchIn, orchState, orchOut](
		flow.Chain(
			flow.Call(mapToCtx, subCtxRef).Reduce(reduceCtx),
			flow.Approve(approveGate),
			recordAndCommit,
			flow.Finish(finishOrch),
		),
	)

	mockProv := &deterministicMockProvider{}
	reg, err := generated.NewRegistry(
		generated.BindGraph(subCtxRef, ctxDef),
		generated.BindGraph(orchGraphRef, orchDef),
		generated.BindTool(readToolRef, readToolDef),
		generated.BindModelProvider("local_mock", mockProv),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	const ctxID = "demo/context/search-ctx/v1"
	const orchID = "demo/orchestrator/full-flow/v1"
	const tid = "demo/tool/search/read/v1"

	m := makeManifest("demo", "L2", []manifest.GraphRecord{
		{
			GraphID:        ctxID,
			Category:       "context",
			MajorVersion:   1,
			EntryNode:      ctxID + "#fetch_read",
			TerminalNodes:  []string{ctxID + "#finish_ctx"},
			DeclaredTools:  []string{tid},
			DeclaredModels: []string{"ranker"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "query", StateField: "query"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: ctxID + "#fetch_read", Kind: "tool", UsesTool: tid},
				{NodeID: ctxID + "#rank_model", Kind: "model", UsesModel: "ranker", ModelViewSchema: "demo/contract/context/search-ctx/rank/view/v1", ModelResponseSchema: "demo/contract/context/search-ctx/rank/response/v1"},
				{NodeID: ctxID + "#finish_ctx", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: ctxID + "#edge/fetch_read_to_rank_model", From: ctxID + "#fetch_read", To: ctxID + "#rank_model", On: "succeeded"},
				{EdgeID: ctxID + "#edge/rank_model_to_finish_ctx", From: ctxID + "#rank_model", To: ctxID + "#finish_ctx", On: "succeeded"},
			},
		},
		{
			GraphID:        orchID,
			Category:       "orchestrator",
			MajorVersion:   1,
			EntryNode:      orchID + "#map_to_ctx",
			TerminalNodes:  []string{orchID + "#finish_orch"},
			DeclaredGraphs: []string{ctxID},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "query", StateField: "query"}, {InputField: "repo", StateField: "repo"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: orchID + "#map_to_ctx", Kind: "subgraph", UsesGraph: ctxID, Reducer: "reduce_ctx"},
				{NodeID: orchID + "#approve_gate", Kind: "approval"},
				{NodeID: orchID + "#record_and_commit", Kind: "artifact"},
				{NodeID: orchID + "#finish_orch", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: orchID + "#edge/map_to_ctx_to_approve_gate", From: orchID + "#map_to_ctx", To: orchID + "#approve_gate", On: "succeeded"},
				{EdgeID: orchID + "#edge/approve_gate_to_record_and_commit", From: orchID + "#approve_gate", To: orchID + "#record_and_commit", On: "succeeded"},
				{EdgeID: orchID + "#edge/record_and_commit_to_finish_orch", From: orchID + "#record_and_commit", To: orchID + "#finish_orch", On: "succeeded"},
			},
		},
	}, []manifest.ToolRecord{{
		ToolID:         tid,
		MajorVersion:   1,
		Effects:        []string{"read"},
		ResourceScopes: []string{"search:{query}"},
		RetryPolicy:    "safe_retry",
	}})

	tmpDir := t.TempDir()
	cfg := config.DefaultL1("demo")
	cfg.Durability = "L2"
	cfg.Storage = &config.StorageConfig{
		Metadata:  config.SQLiteMetadataConfig{Kind: "sqlite", Path: "var/wayfoundry/runtime.db"},
		Artifacts: config.FilesystemArtifactsConfig{Kind: "filesystem", Root: "var/wayfoundry/artifacts"},
	}
	cfg.Models = &config.ModelsConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Profiles: map[string]config.ModelProfile{
			"ranker": {
				Provider:              "local_mock",
				Model:                 "mock-v1",
				Timeout:               "30s",
				RetryCeiling:          2,
				TokenCeiling:          4096,
				CostCeilingMicrounits: 10000,
				ResponseContract:      "required",
			},
		},
	}

	clk := &runtime.FixedClock{Current: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:        tmpDir,
		Config:          cfg,
		Manifest:        m,
		Registry:        reg,
		PromptTemplates: map[string]string{ctxID + "#rank_model": "Q={{ view.query }} H={{ view.hit }}"},
		Clock:           clk,
		UUIDs:           runtime.NewDeterministicUUIDs(clk.Current),
		RandomSeed:      7,
	})
	if err != nil {
		t.Fatalf("Open L2: %v", err)
	}
	rtClosed := false
	defer func() {
		if !rtClosed {
			_ = rt.Shutdown(context.Background())
		}
	}()

	// Start run: runs ContextGraph (read tool retried once + model retried once), then pauses at approve_gate!
	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   orchID,
		InputJSON: []byte(`{"repo":"acme/app","query":"bug42"}`),
		Principal: opPrincipal,
		Wait:      true,
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	if resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %s", resp.Status)
	}
	if readCalls.Load() != 2 {
		t.Fatalf("expected 2 read tool attempts (1 transient failure + 1 retry), got %d", readCalls.Load())
	}
	if mockProv.calls.Load() != 2 {
		t.Fatalf("expected 2 model provider attempts (1 rate_limited + 1 retry), got %d", mockProv.calls.Load())
	}

	// Simulate process restart on L2 while waiting_approval (WF-EVENT-018, WF-APPROVAL-011)
	if err := rt.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	rtClosed = true

	rt2, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:        tmpDir,
		Config:          cfg,
		Manifest:        m,
		Registry:        reg,
		PromptTemplates: map[string]string{ctxID + "#rank_model": "Q={{ view.query }} H={{ view.hit }}"},
		Clock:           clk,
		UUIDs:           runtime.NewDeterministicUUIDs(clk.Current.Add(time.Minute)),
		RandomSeed:      7,
	})
	if err != nil {
		t.Fatalf("Re-open L2 after restart: %v", err)
	}
	defer rt2.Shutdown(context.Background())

	// Verify idempotent second recovery does not corrupt state (WF-FAULT-002)
	if err := rt2.RecoverAll(context.Background()); err != nil {
		t.Fatalf("second RecoverAll: %v", err)
	}

	// Verify waiting_approval status preserved across restart!
	afterRestart, _ := rt2.GetRun(resp.RunID)
	if afterRestart.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval after L2 restart, got %s", afterRestart.Status)
	}

	// Verify second process cannot acquire exclusive owner lock (WF-PERSIST-010)
	if _, lockErr := store.OpenSQLite(filepath.Join(tmpDir, "var/wayfoundry/runtime.db"), filepath.Join(tmpDir, "var/wayfoundry/artifacts"), false); !errors.Is(lockErr, store.ErrStoreLocked) {
		t.Fatalf("expected ErrStoreLocked on second writer process, got %v", lockErr)
	}

	// List pending approvals
	apps, err := rt2.ListReadyApprovals(resp.RunID)
	if err != nil || len(apps) != 1 {
		t.Fatalf("expected 1 pending approval, got %d err=%v", len(apps), err)
	}
	ap := apps[0]

	// Reject mismatched binding_digest (WF-APPROVAL-001)
	if _, err := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     ap.ApprovalID,
		Approve:        true,
		BindingDigest:  "sha256:0000000000000000000000000000000000000000000000000000000000000000",
		Principal:      approverPrincipal,
		IdempotencyKey: "bad-bind",
	}); err == nil {
		t.Fatalf("expected conflict on binding_digest mismatch")
	}

	// Approve with valid binding_digest and resume!
	decided, err := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     ap.ApprovalID,
		Approve:        true,
		BindingDigest:  ap.BindingDigest,
		Principal:      approverPrincipal,
		IdempotencyKey: "approve-1",
		Reason:         "looks safe",
		ResumeNow:      true,
	})
	if err != nil || decided.Status != "approved" {
		t.Fatalf("DecideApproval failed: %+v err=%v", decided, err)
	}

	// Competing second decision must fail with conflict (WF-EVENT-022)
	if _, err := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID:     ap.ApprovalID,
		Approve:        false,
		BindingDigest:  ap.BindingDigest,
		Principal:      approverPrincipal,
		IdempotencyKey: "compete-2",
	}); err == nil {
		t.Fatalf("expected conflict on competing approval decision")
	}

	finalRun, err := rt2.GetRun(resp.RunID)
	if err != nil || finalRun.Status != "succeeded" {
		t.Fatalf("expected succeeded after approval resume, got %+v err=%v", finalRun, err)
	}
	// Verify child ContextGraph was NOT re-executed after restart (WF-RECOVERY-005)!
	if readCalls.Load() != 2 || mockProv.calls.Load() != 2 {
		t.Fatalf("child graph re-executed on resume! readCalls=%d modelCalls=%d", readCalls.Load(), mockProv.calls.Load())
	}

	// Inspect projection & resumable event stream (WF-API-005, WF-INSPECT-004)
	proj, err := rt2.InspectRun(resp.RunID)
	if err != nil {
		t.Fatalf("InspectRun: %v", err)
	}
	if proj.Status != "succeeded" || len(proj.ArtifactRefs) != 1 {
		t.Fatalf("unexpected projection: status=%s artifacts=%d", proj.Status, len(proj.ArtifactRefs))
	}
	// Verify ArtifactRef contains NO filesystem path/locator (WF-ARTIFACT-002)
	artJSON, _ := json.Marshal(proj.ArtifactRefs[0])
	if strings.Contains(string(artJSON), tmpDir) || strings.Contains(string(artJSON), "var/wayfoundry") {
		t.Fatalf("WF-ARTIFACT-002 violation: ArtifactRef leaked storage locator: %s", string(artJSON))
	}

	// Verify gap-free monotonic event sequence & resumable streaming
	allEvs, _ := rt2.StreamEvents(resp.RunID, 0)
	if len(allEvs) < 15 {
		t.Fatalf("expected rich event stream, got %d events", len(allEvs))
	}
	for i, ev := range allEvs {
		if ev.Sequence != int64(i+1) {
			t.Fatalf("sequence gap at index %d: got %d", i, ev.Sequence)
		}
	}
	tailEvs, _ := rt2.StreamEvents(resp.RunID, allEvs[5].Sequence)
	if len(tailEvs) != len(allEvs)-6 {
		t.Fatalf("expected %d tail events, got %d", len(allEvs)-6, len(tailEvs))
	}

	// Verify deterministic visualization formats (JSON, DOT, Mermaid with run overlay)
	mermaid, err := visual.RenderMermaid(m, orchID, proj)
	if err != nil || !strings.Contains(mermaid, "flowchart TD") || !strings.Contains(mermaid, "(succeeded)") {
		t.Fatalf("unexpected Mermaid output: %v\n%s", err, mermaid)
	}
	dot, err := visual.RenderDOT(m, orchID, proj)
	if err != nil || !strings.Contains(dot, "digraph wayfoundry") {
		t.Fatalf("unexpected DOT output: %v\n%s", err, dot)
	}
	visJSON, err := visual.RenderJSON(m, orchID, proj)
	if err != nil || !strings.Contains(string(visJSON), "run_overlay") {
		t.Fatalf("unexpected visual JSON: %v", err)
	}

	// Verify L2 artifact corruption detection (WF-ARTIFACT-004, WF-FAULT-003):
	// tamper with the on-disk content-addressed file and confirm ReadArtifact fails with ErrArtifactCorrupt!
	hexHash := strings.TrimPrefix(proj.ArtifactRefs[0].Digest, "sha256:")
	artFile := filepath.Join(tmpDir, "var/wayfoundry/artifacts", hexHash[:2], hexHash)
	if err := os.WriteFile(artFile, []byte("corrupted"), 0o600); err != nil {
		t.Fatalf("tamper artifact: %v", err)
	}
	roStore, err := store.OpenSQLite(filepath.Join(tmpDir, "var/wayfoundry/runtime.db"), filepath.Join(tmpDir, "var/wayfoundry/artifacts"), true)
	if err != nil {
		t.Fatalf("open read-only store: %v", err)
	}
	defer roStore.Close()
	if _, _, err := roStore.ReadArtifact(proj.ArtifactRefs[0].ArtifactID, 1, proj.ArtifactRefs[0].Digest, 1024*1024); !errors.Is(err, store.ErrArtifactCorrupt) {
		t.Fatalf("expected ErrArtifactCorrupt on tampered artifact file, got %v", err)
	}
}

// -----------------------------------------------------------------------------
// Capability 12 & 13: L2 Crash Recovery for never_auto_retry (-> outcome_unknown) & Reconcile
// -----------------------------------------------------------------------------

type mutIn struct {
	Target string `json:"target"`
}
type mutOut struct {
	TicketID string `json:"ticket_id"`
}
type mutState struct {
	mutIn
	TicketID string `json:"ticket_id"`
}

var (
	neverRetryRef = generated.ToolReference[mutIn, mutOut]("demo/tool/tickets/create_strict/v1")
	reconcileRef  = generated.ToolReference[mutIn, mutOut]("demo/tool/tickets/create_reconcile/v1")
)

func runNeverRetryNode(ctx flow.NodeContext, st mutState) (mutState, error) {
	out := tool.Call(ctx, neverRetryRef, mutIn{Target: st.Target})
	if out.Status() != tool.StatusOK {
		return st, out.Err()
	}
	v, _ := out.Output()
	st.TicketID = v.TicketID
	return st, nil
}
func runReconcileNode(ctx flow.NodeContext, st mutState) (mutState, error) {
	out := tool.Call(ctx, reconcileRef, mutIn{Target: st.Target})
	if out.Status() != tool.StatusOK {
		return st, out.Err()
	}
	v, _ := out.Output()
	st.TicketID = v.TicketID
	return st, nil
}
func finishMut(_ flow.NodeContext, st mutState) (mutOut, error) {
	return mutOut{TicketID: st.TicketID}, nil
}

func TestCapability_L2CrashRecoveryNeverAutoRetryAndReconcile(t *testing.T) {
	const gidStrict = "demo/task/crash-strict/v1"
	const gidRec = "demo/task/crash-reconcile/v1"
	const tidStrict = "demo/tool/tickets/create_strict/v1"
	const tidRec = "demo/tool/tickets/create_reconcile/v1"

	var strictAdapterCalls atomic.Int32
	var recAdapterCalls atomic.Int32
	var reconcileCalls atomic.Int32

	strictTool := tool.Write[mutIn, mutOut](
		func(_ tool.Context, in mutIn) tool.Outcome[mutOut] {
			strictAdapterCalls.Add(1)
			return tool.OK(mutOut{TicketID: "T-1"})
		},
		tool.Scope("tickets:{target}"),
		tool.NeverAutoRetry(),
	)
	recTool := tool.Write[mutIn, mutOut](
		func(_ tool.Context, in mutIn) tool.Outcome[mutOut] {
			recAdapterCalls.Add(1)
			return tool.OK(mutOut{TicketID: "T-REC-1"})
		},
		tool.Scope("tickets:{target}"),
		tool.Reconcile[mutIn, mutOut](func(_ tool.Context, req tool.ReconcileRequest[mutIn]) tool.ReconcileResult[mutOut] {
			reconcileCalls.Add(1)
			// Authoritative external evidence confirms the ticket WAS created!
			return tool.Reconciled(tool.OK(mutOut{TicketID: "T-REC-1"}))
		}),
	)

	gStrict := flow.Task[mutIn, mutState, mutOut](flow.Uses(neverRetryRef), flow.Chain(runNeverRetryNode, flow.Finish(finishMut)))
	gRec := flow.Task[mutIn, mutState, mutOut](flow.Uses(reconcileRef), flow.Chain(runReconcileNode, flow.Finish(finishMut)))

	reg, _ := generated.NewRegistry(
		generated.BindGraph(generated.GraphReference[mutIn, mutOut](gidStrict), gStrict),
		generated.BindGraph(generated.GraphReference[mutIn, mutOut](gidRec), gRec),
		generated.BindTool(neverRetryRef, strictTool),
		generated.BindTool(reconcileRef, recTool),
	)

	m := makeManifest("demo", "L2", []manifest.GraphRecord{
		{
			GraphID: gidStrict, Category: "task", MajorVersion: 1,
			EntryNode: gidStrict + "#run_never_retry_node", TerminalNodes: []string{gidStrict + "#finish_mut"},
			DeclaredTools:  []string{tidStrict},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gidStrict + "#run_never_retry_node", Kind: "tool", UsesTool: tidStrict},
				{NodeID: gidStrict + "#finish_mut", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: gidStrict + "#edge/a", From: gidStrict + "#run_never_retry_node", To: gidStrict + "#finish_mut", On: "succeeded"}},
		},
		{
			GraphID: gidRec, Category: "task", MajorVersion: 1,
			EntryNode: gidRec + "#run_reconcile_node", TerminalNodes: []string{gidRec + "#finish_mut"},
			DeclaredTools:  []string{tidRec},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gidRec + "#run_reconcile_node", Kind: "tool", UsesTool: tidRec},
				{NodeID: gidRec + "#finish_mut", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: gidRec + "#edge/a", From: gidRec + "#run_reconcile_node", To: gidRec + "#finish_mut", On: "succeeded"}},
		},
	}, []manifest.ToolRecord{
		{ToolID: tidStrict, MajorVersion: 1, Effects: []string{"write"}, ResourceScopes: []string{"tickets:{target}"}, RetryPolicy: "never_auto_retry"},
		{ToolID: tidRec, MajorVersion: 1, Effects: []string{"write"}, ResourceScopes: []string{"tickets:{target}"}, RetryPolicy: "reconcile"},
	})

	tmpDir := t.TempDir()
	cfg := config.DefaultL1("demo")
	cfg.Durability = "L2"
	cfg.HasExplicitPolicies = true
	cfg.Storage = &config.StorageConfig{
		Metadata:  config.SQLiteMetadataConfig{Kind: "sqlite", Path: "var/wayfoundry/runtime.db"},
		Artifacts: config.FilesystemArtifactsConfig{Kind: "filesystem", Root: "var/wayfoundry/artifacts"},
	}
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{{
				RuleID: "allow_tickets", PrincipalClass: "operator",
				Graphs: []string{gidStrict, gidRec}, Tools: []string{tidStrict, tidRec},
				Effects: []string{"write"}, Scopes: []string{"tickets:*"}, Environments: []string{"test"}, Actions: []string{"invoke"},
			}},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{
				{RuleID: "waive_strict", RequesterPrincipalClass: "operator", Graph: gidStrict, Tool: tidStrict, Effects: []string{"write"}, Scope: "tickets:*", Environment: "test", Action: "invoke", Definition: "current", Decision: "trusted_waiver", Validity: "1h"},
				{RuleID: "waive_rec", RequesterPrincipalClass: "operator", Graph: gidRec, Tool: tidRec, Effects: []string{"write"}, Scope: "tickets:*", Environment: "test", Action: "invoke", Definition: "current", Decision: "trusted_waiver", Validity: "1h"},
			},
		},
	}

	// Inject crash right after external adapter succeeds before local commit (WF-FAULT-004)!
	crashAfterAdapter := func(boundary string) error {
		if boundary == "after_adapter_before_commit" {
			return errors.New("simulated hard process crash")
		}
		return nil
	}

	rt1, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg, FaultHook: crashAfterAdapter,
	})
	if err != nil {
		t.Fatalf("Open rt1: %v", err)
	}

	// Both runs execute external adapter once, then crash before local commit!
	rStrict, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{GraphID: gidStrict, InputJSON: []byte(`{"target":"proj1"}`), Principal: opPrincipal, Wait: true})
	rRec, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{GraphID: gidRec, InputJSON: []byte(`{"target":"proj2"}`), Principal: opPrincipal, Wait: true})
	// Force leave both runs in running state with started operations by simulating hard crash
	_ = rt1.Shutdown(context.Background())

	if strictAdapterCalls.Load() != 1 || recAdapterCalls.Load() != 1 {
		t.Fatalf("expected 1 adapter call each before crash, got strict=%d rec=%d", strictAdapterCalls.Load(), recAdapterCalls.Load())
	}

	// Restart without fault hook -> startup recovery runs!
	rt2, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
	})
	if err != nil {
		t.Fatalf("Open rt2 (recovery): %v", err)
	}
	defer rt2.Shutdown(context.Background())

	// 1. never_auto_retry MUST be outcome_unknown and NEVER re-call adapter (WF-RECOVERY-013, WF-FAULT-005)!
	strictAfter, _ := rt2.GetRun(rStrict.RunID)
	if strictAfter.Status != "outcome_unknown" {
		t.Fatalf("expected outcome_unknown for never_auto_retry crash, got %s", strictAfter.Status)
	}
	if strictAdapterCalls.Load() != 1 {
		t.Fatalf("never_auto_retry adapter must not be re-invoked! calls=%d", strictAdapterCalls.Load())
	}

	// 2. reconcile operation was reconciled via Reconcile handler -> did NOT re-invoke Run adapter!
	recAfter, _ := rt2.GetRun(rRec.RunID)
	if reconcileCalls.Load() != 1 {
		t.Fatalf("expected 1 reconcile call on recovery, got %d", reconcileCalls.Load())
	}
	if recAdapterCalls.Load() != 1 {
		t.Fatalf("reconciled write adapter must not be blindly re-invoked! calls=%d", recAdapterCalls.Load())
	}
	// Run recovery a second time to verify idempotency (WF-FAULT-002)
	if err := rt2.RecoverAll(context.Background()); err != nil {
		t.Fatalf("second RecoverAll failed: %v", err)
	}
	if recAfter.Status == "suspended" {
		resumed, err := rt2.ResumeRun(context.Background(), rRec.RunID)
		if err != nil {
			t.Fatalf("ResumeRun reconciled run: %v", err)
		}
		if resumed.Status != "succeeded" {
			t.Fatalf("expected succeeded after resuming reconciled run, got %s", resumed.Status)
		}
		if recAdapterCalls.Load() != 1 {
			t.Fatalf("expected reconciled outcome reused without re-invoking adapter, got %d calls", recAdapterCalls.Load())
		}
	}
}
