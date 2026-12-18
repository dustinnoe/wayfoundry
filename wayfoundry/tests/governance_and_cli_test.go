package tests

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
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

type destroyIn struct {
	Resource string `json:"resource"`
}
type destroyOut struct {
	Deleted bool `json:"deleted"`
}
type destroyPreview struct {
	Targets []string `json:"targets"`
}
type destroyState struct {
	destroyIn
	Deleted bool `json:"deleted"`
}

var destroyToolRef = generated.ToolReference[destroyIn, destroyOut]("demo/tool/cloud/delete_db/v1")

func runDestroyNode(ctx flow.NodeContext, st destroyState) (destroyState, error) {
	res := tool.Call(ctx, destroyToolRef, destroyIn{Resource: st.Resource})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	v, _ := res.Output()
	st.Deleted = v.Deleted
	return st, nil
}
func finishDestroy(_ flow.NodeContext, st destroyState) (destroyOut, error) {
	return destroyOut{Deleted: st.Deleted}, nil
}

func TestGovernance_DestroyApprovalSelfApprovalRejectCancelAndExpiry(t *testing.T) {
	const gid = "demo/task/cleanup/v1"
	const tid = "demo/tool/cloud/delete_db/v1"

	var adapterCalled int
	tDef := tool.Destroy[destroyIn, destroyOut](
		func(_ tool.Context, in destroyIn) tool.Outcome[destroyOut] {
			adapterCalled++
			return tool.OK(destroyOut{Deleted: true})
		},
		tool.Scope("db:{resource}"),
		tool.Preview[destroyIn, destroyPreview](func(_ tool.PreviewContext, in destroyIn) (destroyPreview, error) {
			return destroyPreview{Targets: []string{"db:" + in.Resource}}, nil
		}),
	)
	gRef := generated.GraphReference[destroyIn, destroyOut](gid)
	gDef := flow.Task[destroyIn, destroyState, destroyOut](
		flow.Uses(destroyToolRef),
		flow.Chain(runDestroyNode, flow.Finish(finishDestroy)),
	)
	reg, err := generated.NewRegistry(
		generated.BindGraph(gRef, gDef),
		generated.BindTool(destroyToolRef, tDef),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#run_destroy_node", TerminalNodes: []string{gid + "#finish_destroy"},
		DeclaredTools:  []string{tid},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "resource", StateField: "resource"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#run_destroy_node", Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#finish_destroy", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#run_destroy_node", To: gid + "#finish_destroy", On: "succeeded"}},
	}}, []manifest.ToolRecord{{
		ToolID: tid, MajorVersion: 1,
		Effects:          []string{"write", "destroy"},
		ResourceScopes:   []string{"db:{resource}"},
		ApprovalRequired: true,
		RetryPolicy:      "never_auto_retry",
	}})

	// Verify wildcard scope on destroy is rejected by policy validation (WF-TOOL-010)
	var badPol config.PoliciesConfig
	badPolYAML := `schema_version: "0.1.0-alpha"
authorization:
  default: deny
  grants:
    - rule_id: bad_destroy_wildcard
      principal_class: operator
      graphs: [demo/task/cleanup/v1]
      tools: [demo/tool/cloud/delete_db/v1]
      effects: [write, destroy]
      scopes: ["db:*"]
      environments: [test]
      actions: [invoke]
approval:
  default: required
  rules: []
`
	if err := config.DecodeStrictYAML([]byte(badPolYAML), &badPol); err != nil {
		t.Fatalf("unexpected yaml parse err: %v", err)
	}
	tmpCfgDir := t.TempDir()
	writeTestFile(t, tmpCfgDir, "config/application.yaml", "schema_version: \"0.1.0-alpha\"\napplication_id: demo\nruntime_spec_version: \"0.1.0-alpha\"\ndurability: L1\n")
	writeTestFile(t, tmpCfgDir, "config/policies.yaml", badPolYAML)
	if _, err := config.Load(config.LoadOptions{RepoRoot: tmpCfgDir, Environment: "test"}); err == nil || !strings.Contains(err.Error(), "WF-TOOL-010") {
		t.Fatalf("expected WF-TOOL-010 wildcard destroy policy error, got %v", err)
	}

	// Valid explicit policy requiring authenticated human approver (self_approval: false)
	cfg := config.DefaultL1("demo")
	cfg.HasExplicitPolicies = true
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{
				{
					RuleID: "allow_invoke_db", PrincipalClass: "operator",
					Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"write", "destroy"},
					Scopes: []string{"db:staging"}, Environments: []string{"test"}, Actions: []string{"invoke"},
				},
				{
					RuleID: "allow_approve_db", PrincipalClass: "approver",
					Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"write", "destroy"},
					Scopes: []string{"db:staging"}, Environments: []string{"test"}, Actions: []string{"approve"},
				},
				{
					RuleID: "allow_op_approve_test_self", PrincipalClass: "operator",
					Graphs: []string{gid}, Tools: []string{tid}, Effects: []string{"write", "destroy"},
					Scopes: []string{"db:staging"}, Environments: []string{"test"}, Actions: []string{"approve"},
				},
			},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{{
				RuleID: "destroy_human_review", RequesterPrincipalClass: "operator",
				DeciderPrincipalClasses: []string{"approver"},
				Graph:                   gid, Tool: tid, Effects: []string{"write", "destroy"},
				Scope: "db:staging", Environment: "test", Action: "invoke",
				Definition: "current", Decision: "authenticated_human", Validity: "10m", SelfApproval: false,
			}},
		},
	}

	clk := &runtime.FixedClock{Current: time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)}
	rt, err := runtime.Open(runtime.OpenOptions{Config: cfg, Manifest: m, Registry: reg, Clock: clk})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	// 1. Unauthorized scope ("db:prod") denied before effect intent (WF-SECURITY-001..003)
	rDenied, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"resource":"prod"}`), Principal: opPrincipal, Wait: true,
	})
	if rDenied.Status != "failed" {
		t.Fatalf("expected failed on unauthorized scope, got %s", rDenied.Status)
	}
	deniedRec, _ := rt.GetRun(rDenied.RunID)
	if deniedRec.Failure == nil || deniedRec.Failure.Kind != "authorization" {
		t.Fatalf("expected authorization failure, got %+v", deniedRec.Failure)
	}

	// 2. Authorized scope pauses for approval with preview targets; self-approval denied; rejection fails without calling adapter!
	rRej, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"resource":"staging"}`), Principal: opPrincipal, Wait: true,
	})
	if rRej.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %s", rRej.Status)
	}
	apps, _ := rt.ListReadyApprovals(rRej.RunID)
	if len(apps) != 1 {
		t.Fatalf("expected 1 pending approval, got %d", len(apps))
	}
	// Self-approval MUST be denied (WF-APPROVAL-006)
	if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: apps[0].BindingDigest,
		Principal: opPrincipal, IdempotencyKey: "self-1",
	}); err == nil || !strings.Contains(err.Error(), "SELF_APPROVAL_DENIED") {
		t.Fatalf("expected SELF_APPROVAL_DENIED, got %v", err)
	}
	// Reject by approver -> fails run with approval_required, adapter NEVER called (WF-APPROVAL-012)
	if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: false, BindingDigest: apps[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "rej-1", Reason: "too risky", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval reject: %v", err)
	}
	rejRun, _ := rt.GetRun(rRej.RunID)
	if rejRun.Status != "failed" || rejRun.Failure == nil || rejRun.Failure.Kind != "approval_required" {
		t.Fatalf("expected failed/approval_required after rejection, got %+v", rejRun)
	}
	if adapterCalled != 0 {
		t.Fatalf("adapter must not be called on rejected approval, called %d times", adapterCalled)
	}

	// 3. CancelRun atomically cancels pending approval (WF-APPROVAL-013)
	rCan, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"resource":"staging"}`), Principal: opPrincipal, Wait: true,
	})
	canRec, err := rt.CancelRun(rCan.RunID, opPrincipal, "cancel-1", "aborting")
	if err != nil || canRec.Status != "cancelled" {
		t.Fatalf("expected cancelled run, got %+v err=%v", canRec, err)
	}
	remApps, _ := rt.ListReadyApprovals(rCan.RunID)
	if len(remApps) != 0 {
		t.Fatalf("expected 0 pending approvals after CancelRun, got %d", len(remApps))
	}

	// 4. Approval expiry rejects late decision (WF-APPROVAL-010)
	rExp, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"resource":"staging"}`), Principal: opPrincipal, Wait: true,
	})
	expApps, _ := rt.ListReadyApprovals(rExp.RunID)
	clk.Advance(15 * time.Minute)
	if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: expApps[0].ApprovalID, Approve: true, BindingDigest: expApps[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "late-1",
	}); err == nil || !strings.Contains(err.Error(), "APPROVAL_EXPIRED") {
		t.Fatalf("expected APPROVAL_EXPIRED on overdue approval, got %v", err)
	}
}

func TestGovernance_L1AcknowledgeFlagAndTransitionBudget(t *testing.T) {
	const gid = "demo/task/budget-test/v1"
	ref := generated.GraphReference[chainInput, chainOutput](gid)
	def := flow.Task[chainInput, chainState, chainOutput](
		flow.Chain(chainPrepare, flow.Finish(chainPresent)),
	)
	reg, _ := generated.NewRegistry(generated.BindGraph(ref, def))
	m := makeManifest("demo", "L1", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#chain_prepare", TerminalNodes: []string{gid + "#chain_present"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "mode", StateField: "mode"}, {InputField: "text", StateField: "text"}}},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#chain_prepare", Kind: "deterministic"},
			{NodeID: gid + "#chain_present", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{{EdgeID: gid + "#edge/a", From: gid + "#chain_prepare", To: gid + "#chain_present", On: "succeeded"}},
		Limits: manifest.GraphLimits{
			WallClockMS: 60000, Transitions: 1, ModelCalls: 0, ToolCalls: 0, Retries: 0, Concurrency: 1,
		},
	}}, nil)

	// WF-PERSIST-008: L1 outside "test" without AcknowledgeL1DataLoss must fail startup!
	prodL1 := config.DefaultL1("demo")
	prodL1.Environment = "development"
	if _, err := runtime.Open(runtime.OpenOptions{Config: prodL1, Manifest: m, Registry: reg}); err == nil || !strings.Contains(err.Error(), "WF-PERSIST-008") {
		t.Fatalf("expected WF-PERSIST-008 startup error, got %v", err)
	}

	// With Transitions=1, second node (chain_present) hits TRANSITIONS_EXHAUSTED (WF-LIMIT-002..003)
	rt, err := runtime.Open(runtime.OpenOptions{Config: config.DefaultL1("demo"), Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	resp, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"mode":"ok","text":"hi"}`), Principal: opPrincipal, Wait: true,
	})
	rec, _ := rt.GetRun(resp.RunID)
	if rec.Status != "failed" || rec.Failure == nil || rec.Failure.Kind != "budget_exhausted" || rec.Failure.Code != "TRANSITIONS_EXHAUSTED" {
		t.Fatalf("expected TRANSITIONS_EXHAUSTED, got %+v", rec)
	}
	// Verify capability statement identifies exact profile (WF-SPEC-006, WF-CONFORMANCE-008)
	cs := rt.CapabilityStatement()
	if cs.ProfileIdentity != wayfoundry.ProfileIdentity || cs.DurabilityProfile != "L1" {
		t.Fatalf("unexpected capability statement: %+v", cs)
	}
}

func TestCLI_CompileCheckManifestGraphDoctorConformance(t *testing.T) {
	// Build wayfoundry CLI binary into temp dir and test end-to-end commands!
	binDir := t.TempDir()
	binPath := filepath.Join(binDir, "wayfoundry.exe")
	buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/wayfoundry")
	buildCmd.Dir = repoRootDir(t)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build wayfoundry CLI: %v\n%s", err, string(out))
	}

	// 1. version
	out, err := exec.Command(binPath, "version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), wayfoundry.ProfileIdentity) {
		t.Fatalf("wayfoundry version failed: %v\n%s", err, string(out))
	}

	// 2. compile + check + manifest + graph + doctor + conformance on golden sample repo
	sampleDir := createGoldenSampleRepo(t)
	out, err = exec.Command(binPath, "compile", "--repo", sampleDir).CombinedOutput()
	if err != nil {
		t.Fatalf("wayfoundry compile failed: %v\n%s", err, string(out))
	}
	var compRes map[string]any
	if err := json.Unmarshal(out, &compRes); err != nil || compRes["profile_identity"] != wayfoundry.ProfileIdentity {
		t.Fatalf("unexpected compile JSON: %s", string(out))
	}

	out, err = exec.Command(binPath, "check", "--repo", sampleDir, "--release").CombinedOutput()
	if err != nil {
		t.Fatalf("wayfoundry check --release failed: %v\n%s", err, string(out))
	}

	out, err = exec.Command(binPath, "manifest", "--repo", sampleDir, "--format", "json").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "acme/orchestrator/issue-triage/v1") {
		t.Fatalf("wayfoundry manifest failed: %v\n%s", err, string(out))
	}

	out, err = exec.Command(binPath, "graph", "--repo", sampleDir, "--format", "mermaid", "acme/orchestrator/issue-triage/v1").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "flowchart TD") {
		t.Fatalf("wayfoundry graph mermaid failed: %v\n%s", err, string(out))
	}

	out, err = exec.Command(binPath, "doctor", "--repo", sampleDir).CombinedOutput()
	if err != nil || !strings.Contains(string(out), `"generated": "fresh"`) {
		t.Fatalf("wayfoundry doctor failed: %v\n%s", err, string(out))
	}

	out, err = exec.Command(binPath, "conformance", "--repo", sampleDir).CombinedOutput()
	if err != nil || !strings.Contains(string(out), `"status": "passed"`) {
		t.Fatalf("wayfoundry conformance failed: %v\n%s", err, string(out))
	}
}

func TestCLI_RunDeterministicPureApp(t *testing.T) {
	binDir := t.TempDir()
	binPath := filepath.Join(binDir, "wayfoundry.exe")
	buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/wayfoundry")
	buildCmd.Dir = repoRootDir(t)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build wayfoundry CLI: %v\n%s", err, string(out))
	}

	appDir := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))
	writeTestFile(t, appDir, "go.mod", "module example.com/hellocli\n\ngo 1.26.0\n\nrequire github.com/dustinnoe/wayfoundry/wayfoundry v0.0.0\n\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
	writeTestFile(t, appDir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: hello
runtime_spec_version: "0.1.0-alpha"
durability: L1
`)
	writeTestFile(t, appDir, "input.json", `{"name":"  World  "}`+"\n")
	writeTestFile(t, appDir, "app/tasks/greet/v1/contract.go", `package greet

type Input struct {
	Name string `+"`json:\"name\" validate:\"required,max=100\"`"+`
}

type State struct {
	Input
	Greeting  string `+"`json:\"greeting\" validate:\"max=200\"`"+`
	GreetedAt string `+"`json:\"greeted_at\" validate:\"max=64\"`"+`
}

type Output struct {
	Greeting  string `+"`json:\"greeting\" validate:\"required,max=200\"`"+`
	GreetedAt string `+"`json:\"greeted_at\" validate:\"required,max=64\"`"+`
}
`)
	writeTestFile(t, appDir, "app/tasks/greet/v1/graph.go", `package greet

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

// Deterministic greeting task.
var Graph = flow.Task[Input, State, Output](
	flow.Chain(BuildGreeting, flow.Finish(PresentGreeting)),
)
`)
	writeTestFile(t, appDir, "app/tasks/greet/v1/nodes.go", `package greet

import (
	"fmt"
	"strings"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

func BuildGreeting(ctx flow.NodeContext, st State) (State, error) {
	now, err := ctx.Now("greeted_at")
	if err != nil {
		return st, err
	}
	st.Greeting = fmt.Sprintf("Hello, %s!", strings.TrimSpace(st.Name))
	st.GreetedAt = now.UTC().Format(time.RFC3339)
	return st, nil
}

func PresentGreeting(_ flow.NodeContext, st State) (Output, error) {
	return Output{Greeting: st.Greeting, GreetedAt: st.GreetedAt}, nil
}
`)

	if out, err := exec.Command(binPath, "compile", "--repo", appDir).CombinedOutput(); err != nil {
		t.Fatalf("wayfoundry compile failed: %v\n%s", err, string(out))
	}

	runArgs := []string{
		"run", "hello/task/greet/v1",
		"--repo", appDir,
		"--input", "input.json",
		"--wait",
		"--events",
		"--fixed-clock", "2026-01-01T00:00:00Z",
		"--acknowledge-l1-data-loss",
	}
	out1, err := exec.Command(binPath, runArgs...).CombinedOutput()
	if err != nil {
		t.Fatalf("wayfoundry run 1 failed: %v\n%s", err, string(out1))
	}
	out2, err := exec.Command(binPath, runArgs...).CombinedOutput()
	if err != nil {
		t.Fatalf("wayfoundry run 2 failed: %v\n%s", err, string(out2))
	}
	if string(out1) != string(out2) {
		t.Fatalf("expected byte-identical deterministic runs:\nrun1:\n%s\nrun2:\n%s", string(out1), string(out2))
	}
	if !strings.Contains(string(out1), `"greeting": "Hello, World!"`) || !strings.Contains(string(out1), `"greeted_at": "2026-01-01T00:00:00Z"`) {
		t.Fatalf("unexpected run output:\n%s", string(out1))
	}
}
