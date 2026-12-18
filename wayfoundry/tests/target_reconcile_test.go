package tests

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/engine"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func createTargetTestRepo(t *testing.T, targetGo, payoutToolGo, reportToolGo string) string {
	t.Helper()
	dir := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))

	writeTestFile(t, dir, "go.mod", "module example.com/targetapp\n\ngo 1.26.0\n\nrequire github.com/dustinnoe/wayfoundry/wayfoundry v0.0.0\n\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
	writeTestFile(t, dir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: payco
runtime_spec_version: "0.1.0-alpha"
durability: L2
`)
	writeTestFile(t, dir, "app/targets/stripe/target.go", targetGo)

	writeTestFile(t, dir, "app/tools/payouts/create/v1/contract.go", `package create

type Input struct {
	Account  string `+"`json:\"account\" validate:\"required,resource_name\"`"+`
	PayoutID string `+"`json:\"payout_id\" validate:\"required\"`"+`
}

type Output struct {
	Ref string `+"`json:\"ref\"`"+`
}
`)
	writeTestFile(t, dir, "app/tools/payouts/create/v1/tool.go", payoutToolGo)

	writeTestFile(t, dir, "app/tools/billing/export_report/v1/contract.go", `package exportreport

type Input struct {
	Account  string `+"`json:\"account\" validate:\"required,resource_name\"`"+`
	ReportID string `+"`json:\"report_id\" validate:\"required\"`"+`
}

type Output struct {
	URL string `+"`json:\"url\"`"+`
}
`)
	writeTestFile(t, dir, "app/tools/billing/export_report/v1/tool.go", reportToolGo)

	writeTestFile(t, dir, "app/tasks/run_payout/v1/contract.go", `package runpayout

type Input struct {
	Account  string `+"`json:\"account\" validate:\"required,resource_name\"`"+`
	PayoutID string `+"`json:\"payout_id\" validate:\"required\"`"+`
}

type State struct {
	Input
	Ref *string `+"`json:\"ref,omitempty\"`"+`
}

type Output struct {
	Ref string `+"`json:\"ref\"`"+`
}
`)
	writeTestFile(t, dir, "app/tasks/run_payout/v1/graph.go", `package runpayout

import (
	payouttool "example.com/targetapp/internal/wayfoundrygen/bindings/tools/payouts/create/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.Task[Input, State, Output](
	flow.Uses(payouttool.V1),
	flow.Chain(Send, flow.Finish(Done)),
)
`)
	writeTestFile(t, dir, "app/tasks/run_payout/v1/nodes.go", `package runpayout

import (
	payouttool "example.com/targetapp/internal/wayfoundrygen/bindings/tools/payouts/create/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func Send(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, payouttool.V1, payouttool.Input{Account: st.Account, PayoutID: st.PayoutID})
	out, ok := res.Output()
	if !ok {
		return st, res.Err()
	}
	ref := out.Ref
	st.Ref = &ref
	return st, nil
}

func Done(_ flow.NodeContext, st State) (Output, error) {
	if st.Ref == nil {
		return Output{}, nil
	}
	return Output{Ref: *st.Ref}, nil
}
`)
	return dir
}

func TestTargetCompiler_ReusableProfileAndOverrides(t *testing.T) {
	stripeTarget := `package stripe

import (
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Stripe Core API defaults.
var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.SupportsIdempotencyKeys(tool.Retention(24*time.Hour)),
)
`
	payoutTool := `package create

import (
	"example.com/targetapp/app/targets/stripe"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("stripe:account/{account}/payouts"),
	tool.Target(
		stripe.Target,
		tool.IdempotencyKey(func(in Input) string { return in.Account + ":" + in.PayoutID }),
	),
)

func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	return tool.OK(Output{Ref: in.PayoutID})
}
`
	reportTool := `package exportreport

import (
	"time"

	"example.com/targetapp/app/targets/stripe"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("stripe:account/{account}/reports"),
	tool.Target(
		stripe.Target,
		tool.NoIdempotencyKeys(),
		tool.EventualConsistency(15*time.Second, tool.MaxProbes(4)),
		tool.VerifyWith(Reconcile),
	),
)

func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	return tool.OK(Output{URL: "https://example.com/" + in.ReportID})
}

func Reconcile(_ tool.Context, req tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	return tool.ReconcilePending[Output]("still indexing")
}
`

	dir := createTargetTestRepo(t, stripeTarget, payoutTool, reportTool)
	if err := compiler.BootstrapBindings(dir); err != nil {
		t.Fatalf("BootstrapBindings: %v", err)
	}
	unit, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	if len(unit.Manifest.Targets) != 1 || unit.Manifest.Targets[0].TargetID != "payco/target/stripe" {
		t.Fatalf("expected 1 target payco/target/stripe, got %+v", unit.Manifest.Targets)
	}
	if unit.Manifest.Targets[0].Consistency != "strong" || unit.Manifest.Targets[0].IdempotencyKeys == nil || !unit.Manifest.Targets[0].IdempotencyKeys.Supported || unit.Manifest.Targets[0].IdempotencyKeys.RetentionMS != 86400000 {
		t.Fatalf("unexpected target record: %+v", unit.Manifest.Targets[0])
	}

	payoutRec, ok := unit.Manifest.FindTool("payco/tool/payouts/create/v1")
	if !ok || payoutRec.Target == nil {
		t.Fatalf("missing payout tool target metadata: %+v", payoutRec)
	}
	if payoutRec.RetryPolicy != "idempotency_key" ||
		payoutRec.Target.BaseTargetID != "payco/target/stripe" ||
		len(payoutRec.Target.Overrides) != 0 ||
		payoutRec.Target.Consistency != "strong" ||
		payoutRec.Target.IdempotencyKeys == nil ||
		payoutRec.Target.IdempotencyKeys.RetentionMS != 86400000 {
		t.Fatalf("unexpected payout resolved target: policy=%s target=%+v", payoutRec.RetryPolicy, payoutRec.Target)
	}

	reportRec, ok := unit.Manifest.FindTool("payco/tool/billing/export-report/v1")
	if !ok || reportRec.Target == nil {
		t.Fatalf("missing report tool target metadata: %+v", reportRec)
	}
	wantOverrides := []string{"consistency", "idempotency_keys"}
	if reportRec.RetryPolicy != "reconcile" ||
		reportRec.Target.BaseTargetID != "payco/target/stripe" ||
		!reflect.DeepEqual(reportRec.Target.Overrides, wantOverrides) ||
		reportRec.Target.Consistency != "eventual" ||
		reportRec.Target.SettleWindowMS != 15000 ||
		reportRec.Target.MaxReconcileAttempts != 4 ||
		reportRec.Target.IdempotencyKeys == nil ||
		reportRec.Target.IdempotencyKeys.Supported ||
		!reportRec.Target.Reconcilable {
		t.Fatalf("unexpected report resolved target: policy=%s target=%+v", reportRec.RetryPolicy, reportRec.Target)
	}

	// Verify modifying shared app/targets/stripe/target.go updates ToolDefinitionDigest of inheriting tools.
	origPayoutDigest := payoutRec.ToolDefinitionDigest
	origDefDigest := unit.Manifest.DefinitionDigest

	updatedStripe := strings.Replace(stripeTarget, "24*time.Hour", "12*time.Hour", 1)
	writeTestFile(t, dir, "app/targets/stripe/target.go", updatedStripe)

	unit2, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("Compile after target edit: %v", err)
	}
	payoutRec2, _ := unit2.Manifest.FindTool("payco/tool/payouts/create/v1")
	if payoutRec2.ToolDefinitionDigest == origPayoutDigest {
		t.Fatalf("expected payout ToolDefinitionDigest to change when shared target retention changed")
	}
	if unit2.Manifest.DefinitionDigest == origDefDigest {
		t.Fatalf("expected DefinitionDigest to change when shared target changed")
	}
}

func TestTargetCompiler_RejectsSafetyViolations(t *testing.T) {
	stripeTarget := `package stripe

import (
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.SupportsIdempotencyKeys(tool.Retention(24*time.Hour)),
)
`
	goodPayout := `package create

import (
	"example.com/targetapp/app/targets/stripe"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("stripe:account/{account}/payouts"),
	tool.Target(stripe.Target, tool.IdempotencyKey(func(in Input) string { return in.PayoutID })),
)

func Run(_ tool.Context, in Input) tool.Outcome[Output] { return tool.OK(Output{Ref: in.PayoutID}) }
`

	t.Run("missing IdempotencyKey on idempotent target", func(t *testing.T) {
		badPayout := `package create

import (
	"example.com/targetapp/app/targets/stripe"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("stripe:account/{account}/payouts"),
	tool.Target(stripe.Target),
)

func Run(_ tool.Context, in Input) tool.Outcome[Output] { return tool.OK(Output{Ref: in.PayoutID}) }
`
		goodReport := `package exportreport

import (
	"example.com/targetapp/app/targets/stripe"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("stripe:account/{account}/reports"),
	tool.Target(stripe.Target, tool.NoIdempotencyKeys()),
)

func Run(_ tool.Context, in Input) tool.Outcome[Output] { return tool.OK(Output{URL: in.ReportID}) }
`
		dir := createTargetTestRepo(t, stripeTarget, badPayout, goodReport)
		_ = compiler.BootstrapBindings(dir)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "supports idempotency keys") {
			t.Fatalf("expected missing IdempotencyKey error, got: %v", err)
		}
	})

	t.Run("tool.Absent forbidden in eventual reconcile handler", func(t *testing.T) {
		badReport := `package exportreport

import (
	"time"

	"example.com/targetapp/app/targets/stripe"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("stripe:account/{account}/reports"),
	tool.Target(
		stripe.Target,
		tool.NoIdempotencyKeys(),
		tool.EventualConsistency(15*time.Second, tool.MaxProbes(3)),
		tool.VerifyWith(Reconcile),
	),
)

func Run(_ tool.Context, in Input) tool.Outcome[Output] { return tool.OK(Output{URL: in.ReportID}) }

func Reconcile(_ tool.Context, _ tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	return tool.Absent[Output]()
}
`
		dir := createTargetTestRepo(t, stripeTarget, goodPayout, badReport)
		_ = compiler.BootstrapBindings(dir)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "must not return tool.Absent()") {
			t.Fatalf("expected WF-AUTHOR-043 eventual Absent compile error, got: %v", err)
		}
	})

	t.Run("ScaffoldTarget generates valid target file", func(t *testing.T) {
		dir := t.TempDir()
		plan, err := compiler.ScaffoldTarget(dir, "payments_api", "eventual", true, false, false)
		if err != nil {
			t.Fatalf("ScaffoldTarget: %v", err)
		}
		if len(plan.Actions) != 1 || plan.Actions[0].Path != "app/targets/payments_api/target.go" {
			t.Fatalf("unexpected scaffold plan: %+v", plan)
		}
	})
}

type testFixedClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testFixedClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testFixedClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type targetTestIn struct {
	Account string `json:"account"`
	ID      string `json:"id"`
}

type targetTestOut struct {
	Ref string `json:"ref"`
}

type targetTestState struct {
	Account string `json:"account"`
	ID      string `json:"id"`
	Ref     string `json:"ref,omitempty"`
}

var targetTestToolRef = generated.ToolReference[targetTestIn, targetTestOut]("payco/tool/ledger/payout/v1")

func buildTargetEngineFixture(
	t *testing.T,
	toolDef tool.Definition[targetTestIn, targetTestOut],
	retryPolicy string,
	targetMeta *manifest.ToolTargetSpec,
	clk engine.Clock,
	dbDir string,
	faultHook engine.FaultHook,
	skipRecovery bool,
) (*engine.Engine, store.Store) {
	t.Helper()

	stepNode := func(ctx flow.NodeContext, st targetTestState) (targetTestState, error) {
		res := tool.Call(ctx, targetTestToolRef, targetTestIn{Account: st.Account, ID: st.ID})
		out, ok := res.Output()
		if !ok {
			return st, res.Err()
		}
		st.Ref = out.Ref
		return st, nil
	}
	finishNode := func(_ flow.NodeContext, st targetTestState) (targetTestOut, error) {
		return targetTestOut{Ref: st.Ref}, nil
	}
	graphDef := flow.Task[targetTestIn, targetTestState, targetTestOut](
		flow.Uses(targetTestToolRef),
		flow.Chain(stepNode, flow.Finish(finishNode)),
	)

	m := &manifest.ApplicationManifest{
		SchemaVersion:       wayfoundry.SpecVersion,
		RuntimeSpecVersion:  wayfoundry.SpecVersion,
		CoreSpecVersion:     wayfoundry.CoreSpecVersion,
		CoreSourceCommit:    wayfoundry.CoreSourceCommit,
		ApplicationID:       "payco",
		ConfigurationDigest: "sha256:0000000000000000000000000000000000000000000000000000000000000001",
		Graphs: []manifest.GraphRecord{
			{
				GraphID:      "payco/task/payout/v1",
				Category:     "task",
				MajorVersion: 1,
				PublicContract: manifest.BuildGraphPublicContract(1, map[string]bool{
					"succeeded": true, "failed": true, "outcome_unknown": true, "partially_completed": true,
				}),
				Source:         manifest.SourceLocation{Path: "graph.go", StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 1, Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000001"},
				InputSchema:    "payco/contract/task/payout/input/v1",
				StateSchema:    "payco/contract/task/payout/state/v1",
				OutputSchema:   "payco/contract/task/payout/output/v1",
				EntryNode:      "payco/task/payout/v1#step",
				TerminalNodes:  []string{"payco/task/payout/v1#finish"},
				Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "account", StateField: "account"}, {InputField: "id", StateField: "id"}}},
				Nodes: []manifest.NodeRecord{
					{NodeID: "payco/task/payout/v1#step", Kind: "tool", UsesTool: "payco/tool/ledger/payout/v1", Source: manifest.SourceLocation{Path: "nodes.go", StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 1, Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000001"}},
					{NodeID: "payco/task/payout/v1#finish", Kind: "finish", Source: manifest.SourceLocation{Path: "nodes.go", StartLine: 2, StartColumn: 1, EndLine: 2, EndColumn: 1, Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000001"}},
				},
				Edges: []manifest.EdgeRecord{
					{EdgeID: "payco/task/payout/v1#edge/step_to_finish", From: "payco/task/payout/v1#step", To: "payco/task/payout/v1#finish", On: "succeeded"},
				},
				DeclaredTools: []string{"payco/tool/ledger/payout/v1"},
				Limits: manifest.GraphLimits{
					WallClockMS: 12 * 60 * 60 * 1000, // 12h so retention-expiry tests don't hit wall clock first
					Transitions: 32,
					ToolCalls:   32,
					Retries:     16,
					Concurrency: 2,
				},
				Recovery: manifest.RecoveryPolicy{CheckpointPolicy: "node_boundaries", ResumePolicy: "pinned_definition"},
			},
		},
		Tools: []manifest.ToolRecord{
			{
				ToolID:           "payco/tool/ledger/payout/v1",
				MajorVersion:     1,
				PublicContract:   manifest.BuildToolPublicContract(1, []string{"write"}),
				Source:           manifest.SourceLocation{Path: "tool.go", StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 1, Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000001"},
				InputSchema:      "payco/contract/tool/ledger/payout/input/v1",
				OutputSchema:     "payco/contract/tool/ledger/payout/output/v1",
				Effects:          []string{"write"},
				ResourceScopes:   []string{"account:{account}"},
				ApprovalRequired: true,
				RetryPolicy:      retryPolicy,
				Target:           targetMeta,
			},
		},
		Contracts: []manifest.ContractRecord{
			{ContractID: "payco/contract/task/payout/input/v1", Kind: "graph_input", SchemaRef: "urn:1", Version: "1.0.0", Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000001"},
		},
	}
	m.Canonicalize()
	_ = m.PopulateToolDefinitionDigests()
	dig, err := m.ComputeDefinitionDigest()
	if err != nil {
		t.Fatalf("ComputeDefinitionDigest: %v", err)
	}
	m.DefinitionDigest = dig

	graphRef := generated.GraphReference[targetTestIn, targetTestOut]("payco/task/payout/v1")
	reg, err := generated.NewRegistry(
		generated.BindGraph(graphRef, graphDef),
		generated.BindTool(targetTestToolRef, toolDef, nil),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	reg.DefinitionDigest = dig
	// Key anonymous closures by their manifest short names ("step", "finish").
	bg := reg.Graphs["payco/task/payout/v1"]
	for _, n := range bg.Spec.Nodes {
		if n.Kind == "finish" {
			bg.Spec.Nodes["finish"] = n
		} else {
			bg.Spec.Nodes["step"] = n
		}
	}
	reg.Graphs["payco/task/payout/v1"] = bg

	cfg := &config.Resolved{
		Environment:         "test",
		Durability:          "L2",
		ConfigurationDigest: "sha256:0000000000000000000000000000000000000000000000000000000000000001",
		PolicyDigest:        "sha256:0000000000000000000000000000000000000000000000000000000000000002",
		Limits:              config.ResolvedLimits{StateBytes: config.DefaultStateBytes},
		Policies: &config.PoliciesConfig{
			SchemaVersion: wayfoundry.SpecVersion,
			Authorization: config.AuthorizationPolicy{
				Default: "deny",
				Grants: []config.AuthorizationGrant{
					{
						RuleID:         "allow_payout",
						PrincipalClass: "operator",
						Graphs:         []string{"payco/task/payout/v1"},
						Tools:          []string{"payco/tool/ledger/payout/v1"},
						Effects:        []string{"write"},
						Scopes:         []string{"account:acme/treasury"},
						Environments:   []string{"test"},
						Actions:        []string{"invoke"},
					},
				},
			},
			Approval: config.ApprovalPolicy{
				Default: "required",
				Rules: []config.ApprovalRule{
					{
						RuleID:                  "waive_payout",
						RequesterPrincipalClass: "operator",
						Graph:                   "payco/task/payout/v1",
						Tool:                    "payco/tool/ledger/payout/v1",
						Effects:                 []string{"write"},
						Scope:                   "account:acme/treasury",
						Environment:             "test",
						Action:                  "invoke",
						Definition:              "current",
						Decision:                "trusted_waiver",
						Validity:                "24h",
					},
				},
			},
		},
	}

	st, err := store.OpenSQLite(filepath.Join(dbDir, "runtime.db"), filepath.Join(dbDir, "artifacts"), false)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}

	eng, err := engine.New(engine.Options{
		Config:              cfg,
		Manifest:            m,
		Registry:            reg,
		Store:               st,
		Clock:               clk,
		FaultHook:           faultHook,
		SkipStartupRecovery: skipRecovery,
		RetrySleepFn:        func(context.Context, time.Duration) error { return nil },
	})
	if err != nil {
		_ = st.Close()
		t.Fatalf("engine.New: %v", err)
	}
	return eng, st
}

func TestRuntime_EventualConsistencyReconcilePendingAcrossL2Crash(t *testing.T) {
	dbDir := t.TempDir()
	clk := &testFixedClock{now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}

	writeCalls := 0
	reconcileProbes := 0

	toolDef := tool.Write[targetTestIn, targetTestOut](
		func(_ tool.Context, in targetTestIn) tool.Outcome[targetTestOut] {
			writeCalls++
			return tool.OK(targetTestOut{Ref: "REF-" + in.ID})
		},
		tool.Scope("account:{account}"),
		tool.Target(
			tool.EventualConsistency(30*time.Second, tool.MaxProbes(4)),
			tool.VerifyWith(func(_ tool.Context, req tool.ReconcileRequest[targetTestIn]) tool.ReconcileResult[targetTestOut] {
				reconcileProbes++
				if reconcileProbes < 3 {
					return tool.ReconcilePending[targetTestOut]("read replica catching up")
				}
				return tool.Reconciled(tool.OK(targetTestOut{Ref: "REF-" + req.Input.ID}))
			}),
		),
	)
	targetMeta := &manifest.ToolTargetSpec{
		Consistency:          "eventual",
		SettleWindowMS:       30000,
		MaxReconcileAttempts: 4,
		Reconcilable:         true,
	}

	// Process 1: writes remotely, then crashes before committing local outcome.
	crashed := false
	eng1, st1 := buildTargetEngineFixture(t, toolDef, "reconcile", targetMeta, clk, dbDir, func(boundary string) error {
		if boundary == "after_adapter_before_commit" && !crashed {
			crashed = true
			return errors.New("simulated crash after remote write")
		}
		return nil
	}, true)

	resp, _ := eng1.StartRun(context.Background(), engine.StartRunRequest{
		GraphID:   "payco/task/payout/v1",
		InputJSON: []byte(`{"account":"acme/treasury","id":"EV-01"}`),
		Principal: config.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
		Wait:      true,
	})
	_ = st1.Close()

	if writeCalls != 1 || reconcileProbes != 0 {
		t.Fatalf("pre-recovery: expected 1 write / 0 probes, got %d/%d", writeCalls, reconcileProbes)
	}

	// Process 2: RecoverAll runs immediate probe #1 -> pending -> run stays suspended without blocking startup.
	eng2, st2 := buildTargetEngineFixture(t, toolDef, "reconcile", targetMeta, clk, dbDir, nil, false)
	defer st2.Close()

	if reconcileProbes != 1 {
		t.Fatalf("after RecoverAll #1: expected 1 immediate probe, got %d", reconcileProbes)
	}
	runAfterRec, err := eng2.GetRun(resp.RunID)
	if err != nil {
		t.Fatalf("GetRun: %v", err)
	}
	if runAfterRec.Status != "suspended" {
		t.Fatalf("expected run suspended after pending probe #1, got %s", runAfterRec.Status)
	}

	// Idempotency check (WF-RECOVERY-007): second RecoverAll does not duplicate probes while suspended.
	if err := eng2.RecoverAll(context.Background()); err != nil {
		t.Fatalf("RecoverAll #2: %v", err)
	}
	if reconcileProbes != 1 {
		t.Fatalf("after RecoverAll #2: expected idempotent 1 probe, got %d", reconcileProbes)
	}

	// ResumeRun runs probe #2 (pending) and probe #3 (reconciled) with zero duplicate writes!
	finalRec, err := eng2.ResumeRun(context.Background(), resp.RunID)
	if err != nil {
		t.Fatalf("ResumeRun: %v", err)
	}
	if finalRec.Status != "succeeded" {
		t.Fatalf("expected succeeded after eventual convergence, got %s (fail=%+v)", finalRec.Status, finalRec.Failure)
	}
	if writeCalls != 1 || reconcileProbes != 3 {
		t.Fatalf("expected 1 write and 3 reconcile probes, got writes=%d probes=%d", writeCalls, reconcileProbes)
	}
	var out targetTestOut
	if err := json.Unmarshal(finalRec.OutputJSON, &out); err != nil || out.Ref != "REF-EV-01" {
		t.Fatalf("unexpected output: %s (err=%v)", string(finalRec.OutputJSON), err)
	}
}

func TestRuntime_EventualConsistencyExhaustedAndAbsentForbidden(t *testing.T) {
	t.Run("exhausted max probes becomes outcome_unknown with zero duplicate writes", func(t *testing.T) {
		dbDir := t.TempDir()
		clk := &testFixedClock{now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
		writes := 0
		probes := 0

		toolDef := tool.Write[targetTestIn, targetTestOut](
			func(_ tool.Context, in targetTestIn) tool.Outcome[targetTestOut] {
				writes++
				return tool.Unknown[targetTestOut](tool.NewFailure("NET_DROP", tool.FailureTimeout, "dropped"))
			},
			tool.Scope("account:{account}"),
			tool.Target(
				tool.EventualConsistency(30*time.Second, tool.MaxProbes(2)),
				tool.VerifyWith(func(_ tool.Context, _ tool.ReconcileRequest[targetTestIn]) tool.ReconcileResult[targetTestOut] {
					probes++
					return tool.ReconcilePending[targetTestOut]("not visible yet")
				}),
			),
		)
		targetMeta := &manifest.ToolTargetSpec{
			Consistency:          "eventual",
			SettleWindowMS:       30000,
			MaxReconcileAttempts: 2,
			Reconcilable:         true,
		}
		eng, st := buildTargetEngineFixture(t, toolDef, "reconcile", targetMeta, clk, dbDir, nil, true)
		defer st.Close()

		resp, _ := eng.StartRun(context.Background(), engine.StartRunRequest{
			GraphID:   "payco/task/payout/v1",
			InputJSON: []byte(`{"account":"acme/treasury","id":"EV-EXHAUST"}`),
			Principal: config.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
			Wait:      true,
		})
		rec, _ := eng.GetRun(resp.RunID)
		if rec.Status != "outcome_unknown" {
			t.Fatalf("expected outcome_unknown, got %s", rec.Status)
		}
		if writes != 1 || probes != 2 {
			t.Fatalf("expected 1 write / 2 probes, got writes=%d probes=%d", writes, probes)
		}
	})

	t.Run("runtime hard guard forbids Absent from retrying write on eventual target", func(t *testing.T) {
		dbDir := t.TempDir()
		clk := &testFixedClock{now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
		writes := 0

		toolDef := tool.Write[targetTestIn, targetTestOut](
			func(_ tool.Context, in targetTestIn) tool.Outcome[targetTestOut] {
				writes++
				return tool.Unknown[targetTestOut](tool.NewFailure("NET_DROP", tool.FailureTimeout, "dropped"))
			},
			tool.Scope("account:{account}"),
			tool.Target(
				tool.EventualConsistency(30*time.Second, tool.MaxProbes(3)),
				tool.VerifyWith(func(_ tool.Context, _ tool.ReconcileRequest[targetTestIn]) tool.ReconcileResult[targetTestOut] {
					return tool.Absent[targetTestOut]()
				}),
			),
		)
		targetMeta := &manifest.ToolTargetSpec{
			Consistency:          "eventual",
			SettleWindowMS:       30000,
			MaxReconcileAttempts: 3,
			Reconcilable:         true,
		}
		eng, st := buildTargetEngineFixture(t, toolDef, "reconcile", targetMeta, clk, dbDir, nil, true)
		defer st.Close()

		resp, _ := eng.StartRun(context.Background(), engine.StartRunRequest{
			GraphID:   "payco/task/payout/v1",
			InputJSON: []byte(`{"account":"acme/treasury","id":"EV-ABSENT"}`),
			Principal: config.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
			Wait:      true,
		})
		rec, _ := eng.GetRun(resp.RunID)
		if rec.Status != "outcome_unknown" {
			t.Fatalf("expected outcome_unknown when eventual reconcile returns Absent, got %s", rec.Status)
		}
		if writes != 1 {
			t.Fatalf("expected runtime guard to prevent duplicate write (writes=1), got %d", writes)
		}
	})
}

func TestRuntime_IdempotencyRetentionExpiredFallback(t *testing.T) {
	t.Run("within retention replays with same idempotency key", func(t *testing.T) {
		dbDir := t.TempDir()
		clk := &testFixedClock{now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
		writes := 0
		reconciles := 0
		var seenKeys []string

		toolDef := tool.Write[targetTestIn, targetTestOut](
			func(ctx tool.Context, in targetTestIn) tool.Outcome[targetTestOut] {
				writes++
				k, _ := ctx.IdempotencyKey()
				seenKeys = append(seenKeys, k)
				return tool.OK(targetTestOut{Ref: "REF-" + in.ID})
			},
			tool.Scope("account:{account}"),
			tool.Target(
				tool.StrongConsistency(),
				tool.SupportsIdempotencyKeys(tool.Retention(1*time.Hour)),
				tool.IdempotencyKey(func(in targetTestIn) string { return "idem:" + in.ID }),
				tool.VerifyWith(func(_ tool.Context, req tool.ReconcileRequest[targetTestIn]) tool.ReconcileResult[targetTestOut] {
					reconciles++
					return tool.Reconciled(tool.OK(targetTestOut{Ref: "REC-" + req.Input.ID}))
				}),
			),
		)
		targetMeta := &manifest.ToolTargetSpec{
			Consistency:     "strong",
			IdempotencyKeys: &manifest.IdempotencyCapability{Supported: true, RetentionMS: int64(time.Hour / time.Millisecond)},
			Reconcilable:    true,
		}

		crashed := false
		eng1, st1 := buildTargetEngineFixture(t, toolDef, "idempotency_key", targetMeta, clk, dbDir, func(boundary string) error {
			if boundary == "after_adapter_before_commit" && !crashed {
				crashed = true
				return errors.New("crash after write")
			}
			return nil
		}, true)
		resp, _ := eng1.StartRun(context.Background(), engine.StartRunRequest{
			GraphID:   "payco/task/payout/v1",
			InputJSON: []byte(`{"account":"acme/treasury","id":"IDEM-IN"}`),
			Principal: config.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
			Wait:      true,
		})
		_ = st1.Close()

		// Advance 30 minutes (within 1h retention)
		clk.Advance(30 * time.Minute)
		eng2, st2 := buildTargetEngineFixture(t, toolDef, "idempotency_key", targetMeta, clk, dbDir, nil, false)
		defer st2.Close()

		finalRec, err := eng2.ResumeRun(context.Background(), resp.RunID)
		if err != nil || finalRec.Status != "succeeded" {
			t.Fatalf("expected succeeded via idempotent replay, got status=%s err=%v", finalRec.Status, err)
		}
		if writes != 2 || reconciles != 0 || len(seenKeys) != 2 || seenKeys[0] != seenKeys[1] {
			t.Fatalf("expected 2 idempotent writes with identical key and 0 reconciles, got writes=%d rec=%d keys=%v", writes, reconciles, seenKeys)
		}
	})

	t.Run("expired retention falls back to VerifyWith reconcile without blind replay", func(t *testing.T) {
		dbDir := t.TempDir()
		clk := &testFixedClock{now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
		writes := 0
		reconciles := 0

		toolDef := tool.Write[targetTestIn, targetTestOut](
			func(_ tool.Context, in targetTestIn) tool.Outcome[targetTestOut] {
				writes++
				return tool.OK(targetTestOut{Ref: "REF-" + in.ID})
			},
			tool.Scope("account:{account}"),
			tool.Target(
				tool.StrongConsistency(),
				tool.SupportsIdempotencyKeys(tool.Retention(1*time.Hour)),
				tool.IdempotencyKey(func(in targetTestIn) string { return "idem:" + in.ID }),
				tool.VerifyWith(func(_ tool.Context, req tool.ReconcileRequest[targetTestIn]) tool.ReconcileResult[targetTestOut] {
					reconciles++
					return tool.Reconciled(tool.OK(targetTestOut{Ref: "REC-" + req.Input.ID}))
				}),
			),
		)
		targetMeta := &manifest.ToolTargetSpec{
			Consistency:     "strong",
			IdempotencyKeys: &manifest.IdempotencyCapability{Supported: true, RetentionMS: int64(time.Hour / time.Millisecond)},
			Reconcilable:    true,
		}

		crashed := false
		eng1, st1 := buildTargetEngineFixture(t, toolDef, "idempotency_key", targetMeta, clk, dbDir, func(boundary string) error {
			if boundary == "after_adapter_before_commit" && !crashed {
				crashed = true
				return errors.New("crash after write")
			}
			return nil
		}, true)
		resp, _ := eng1.StartRun(context.Background(), engine.StartRunRequest{
			GraphID:   "payco/task/payout/v1",
			InputJSON: []byte(`{"account":"acme/treasury","id":"IDEM-EXP"}`),
			Principal: config.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
			Wait:      true,
		})
		_ = st1.Close()

		// Advance 2 hours (past 1h retention!)
		clk.Advance(2 * time.Hour)
		eng2, st2 := buildTargetEngineFixture(t, toolDef, "idempotency_key", targetMeta, clk, dbDir, nil, false)
		defer st2.Close()

		finalRec, err := eng2.ResumeRun(context.Background(), resp.RunID)
		if err != nil || finalRec.Status != "succeeded" {
			t.Fatalf("expected succeeded via reconcile fallback after retention expiry, got status=%s err=%v", finalRec.Status, err)
		}
		if writes != 1 || reconciles != 1 {
			t.Fatalf("expected 1 write (no blind replay!) and 1 reconcile fallback, got writes=%d reconciles=%d", writes, reconciles)
		}
	})

	t.Run("expired retention without VerifyWith fails closed to outcome_unknown", func(t *testing.T) {
		dbDir := t.TempDir()
		clk := &testFixedClock{now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
		writes := 0

		toolDef := tool.Write[targetTestIn, targetTestOut](
			func(_ tool.Context, in targetTestIn) tool.Outcome[targetTestOut] {
				writes++
				return tool.OK(targetTestOut{Ref: "REF-" + in.ID})
			},
			tool.Scope("account:{account}"),
			tool.Target(
				tool.SupportsIdempotencyKeys(tool.Retention(1*time.Hour)),
				tool.IdempotencyKey(func(in targetTestIn) string { return "idem:" + in.ID }),
			),
		)
		targetMeta := &manifest.ToolTargetSpec{
			IdempotencyKeys: &manifest.IdempotencyCapability{Supported: true, RetentionMS: int64(time.Hour / time.Millisecond)},
		}

		crashed := false
		eng1, st1 := buildTargetEngineFixture(t, toolDef, "idempotency_key", targetMeta, clk, dbDir, func(boundary string) error {
			if boundary == "after_adapter_before_commit" && !crashed {
				crashed = true
				return errors.New("crash after write")
			}
			return nil
		}, true)
		resp, _ := eng1.StartRun(context.Background(), engine.StartRunRequest{
			GraphID:   "payco/task/payout/v1",
			InputJSON: []byte(`{"account":"acme/treasury","id":"IDEM-EXP-NO-REC"}`),
			Principal: config.Principal{PrincipalID: "user:op", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
			Wait:      true,
		})
		_ = st1.Close()

		// Advance 2 hours (past 1h retention!)
		clk.Advance(2 * time.Hour)
		eng2, st2 := buildTargetEngineFixture(t, toolDef, "idempotency_key", targetMeta, clk, dbDir, nil, false)
		defer st2.Close()

		rec, _ := eng2.GetRun(resp.RunID)
		if rec.Status != "outcome_unknown" {
			t.Fatalf("expected outcome_unknown when retention expired without VerifyWith, got %s", rec.Status)
		}
		if writes != 1 {
			t.Fatalf("expected 1 write (zero blind replay after retention expired), got %d", writes)
		}
	})
}
