package tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
)

// =============================================================================
// Stage 1 (P0): Parallel OnBranchOutcomes, Concurrent Same-Child flow.Call with
// Nested flow.Parallel, and Concurrency=1 Semaphore Deadlock Elimination.
// =============================================================================

func TestAlphaRound2_P0_ParallelOnBranchOutcomesEnforced(t *testing.T) {
	// Use real compiled app via CLI to exercise compiler + runtime end-to-end (exact alpha-tester repro).
	bin := buildTestCLI(t)
	appDir := filepath.Join(t.TempDir(), "par-app")
	wfRoot := filepath.ToSlash(repoRootDir(t))
	if out, code := runCLI(t, bin, filepath.Dir(appDir), nil, "new", "r2par", appDir, "--module", "example.com/r2par"); code != 0 {
		t.Fatalf("new exit=%d\n%s", code, out)
	}
	goMod, _ := os.ReadFile(filepath.Join(appDir, "go.mod"))
	writeTestFile(t, appDir, "go.mod", string(goMod)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
	if out, code := runCLI(t, bin, appDir, nil, "generate", "tool", "ops", "partial_tool", "--effect", "read"); code != 0 {
		t.Fatalf("gen tool exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tools/ops/partial_tool/v1/contract.go", `package partialtool
type Input struct { Label string `+"`json:\"label\" validate:\"required\"`"+` }
type Output struct { Info string `+"`json:\"info\"`"+` }
`)
	writeTestFile(t, appDir, "app/tools/ops/partial_tool/v1/tool.go", `package partialtool
import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"
var Tool = tool.Read[Input, Output](
	func(_ tool.Context, in Input) tool.Outcome[Output] {
		return tool.Partial(Output{Info: in.Label}, tool.NewFailure("PARTIAL_HIT", tool.FailureDependency, "partial result"))
	},
	tool.Scope("item:{label}"),
)
`)
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "task", "par_check"); code != 0 {
		t.Fatalf("gen graph exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tasks/par_check/v1/contract.go", `package parcheck
type Input struct {
	Label string `+"`json:\"label\" validate:\"required\"`"+`
	Mode  string `+"`json:\"mode\" validate:\"required\"`"+`
}
type State struct {
	Input
	Res string `+"`json:\"res\"`"+`
}
type Output struct {
	Res string `+"`json:\"res\"`"+`
}
`)
	writeTestFile(t, appDir, "app/tasks/par_check/v1/nodes.go", `package parcheck
import (
	"example.com/r2par/internal/wayfoundrygen/bindings/tools/ops/partial_tool/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)
func Fork(_ flow.NodeContext, st State) (State, error) { return st, nil }
func BranchOK(_ flow.NodeContext, st State) (State, error) { st.Res = "ok"; return st, nil }
func BranchBad(ctx flow.NodeContext, st State) (State, error) {
	if st.Mode == "fail" {
		return st, flow.Fail(tool.NewFailure("BRANCH_FAIL", tool.FailureDependency, "boom"))
	}
	out := tool.Call(ctx, partialtool.V1, partialtool.Input{Label: st.Label})
	return st, out.Err()
}
func Join(_ flow.NodeContext, br flow.Branches[State]) (State, error) {
	st := br.Base()
	st.Res = "JOIN_RAN"
	return st, nil
}
func Finish(_ flow.NodeContext, st State) (Output, error) { return Output{Res: st.Res}, nil }
`)
	writeTestFile(t, appDir, "app/tasks/par_check/v1/graph.go", `package parcheck
import (
	"example.com/r2par/internal/wayfoundrygen/bindings/tools/ops/partial_tool/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)
var Graph = flow.Task[Input, State, Output](
	flow.Uses(partialtool.V1),
	flow.Edges(
		flow.StartAt(Fork),
		flow.Edge(Join, flow.Finish(Finish)),
	),
	flow.Parallel("p", Fork, BranchOK, BranchBad).Join(Join),
)
`)
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("compile exit=%d\n%s", code, out)
	}

	// Case 1: BranchBad returns flow.Fail -> MUST NOT invoke Join, MUST exit 6 with status=failed.
	writeTestFile(t, appDir, "in_fail.json", `{"label":"x","mode":"fail"}`)
	outFail, codeFail := runCLI(t, bin, appDir, nil, "run", "r2par/task/par-check/v1", "--input", "in_fail.json", "--wait")
	if codeFail != 6 || !strings.Contains(outFail, `"status": "failed"`) || strings.Contains(outFail, "JOIN_RAN") {
		t.Fatalf("expected failed without Join on flow.Fail, got code=%d\n%s", codeFail, outFail)
	}

	// Case 2: BranchBad returns sealed tool.Partial -> MUST NOT invoke Join, MUST preserve partially_completed.
	writeTestFile(t, appDir, "in_partial.json", `{"label":"x","mode":"partial"}`)
	outPart, codePart := runCLI(t, bin, appDir, nil, "run", "r2par/task/par-check/v1", "--input", "in_partial.json", "--wait")
	if codePart != 6 || !strings.Contains(outPart, `"status": "partially_completed"`) || strings.Contains(outPart, "JOIN_RAN") {
		t.Fatalf("expected partially_completed without Join on tool.Partial, got code=%d\n%s", codePart, outPart)
	}
}

func TestAlphaRound2_P0_ConcurrentSameChildNestedParallelAndConcurrency1(t *testing.T) {
	bin := buildTestCLI(t)
	appDir := filepath.Join(t.TempDir(), "nested-par")
	wfRoot := filepath.ToSlash(repoRootDir(t))
	if out, code := runCLI(t, bin, filepath.Dir(appDir), nil, "new", "nestapp", appDir, "--module", "example.com/nestapp"); code != 0 {
		t.Fatalf("new exit=%d\n%s", code, out)
	}
	goMod, _ := os.ReadFile(filepath.Join(appDir, "go.mod"))
	writeTestFile(t, appDir, "go.mod", string(goMod)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "task", "child_par"); code != 0 {
		t.Fatalf("gen child exit=%d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "orchestrator", "fanout_orch"); code != 0 {
		t.Fatalf("gen orch exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tasks/child_par/v1/contract.go", `package childpar
type Input struct { Tag string `+"`json:\"tag\" validate:\"required\"`"+` }
type State struct { Input; A string `+"`json:\"a\"`"+`; B string `+"`json:\"b\"`"+` }
type Output struct { Joined string `+"`json:\"joined\"`"+` }
`)
	writeTestFile(t, appDir, "app/tasks/child_par/v1/nodes.go", `package childpar
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
func Prepare(_ flow.NodeContext, st State) (State, error) { return st, nil }
func LeafA(_ flow.NodeContext, st State) (State, error) { st.A = st.Tag + ":A"; return st, nil }
func LeafB(_ flow.NodeContext, st State) (State, error) { st.B = st.Tag + ":B"; return st, nil }
func JoinLeaves(_ flow.NodeContext, br flow.Branches[State]) (State, error) {
	st := br.Base()
	if s0, ok := br.At(0).State(); ok { st.A = s0.A }
	if s1, ok := br.At(1).State(); ok { st.B = s1.B }
	return st, nil
}
func Present(_ flow.NodeContext, st State) (Output, error) { return Output{Joined: st.A + "+" + st.B}, nil }
`)
	writeTestFile(t, appDir, "app/tasks/child_par/v1/graph.go", `package childpar
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
var Graph = flow.Task[Input, State, Output](
	flow.Edges(
		flow.StartAt(Prepare),
		flow.Edge(JoinLeaves, flow.Finish(Present)),
	),
	flow.Parallel("inner", Prepare, LeafA, LeafB).Join(JoinLeaves),
)
`)
	writeTestFile(t, appDir, "app/orchestrators/fanout_orch/v1/contract.go", `package fanoutorch
type Input struct { Seed string `+"`json:\"seed\" validate:\"required\"`"+` }
type State struct { Input; OutA string `+"`json:\"out_a\"`"+`; OutB string `+"`json:\"out_b\"`"+` }
type Output struct { Combined string `+"`json:\"combined\"`"+` }
`)
	writeTestFile(t, appDir, "app/orchestrators/fanout_orch/v1/nodes.go", `package fanoutorch
import (
	childpar "example.com/nestapp/internal/wayfoundrygen/bindings/tasks/child_par/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)
func Start(_ flow.NodeContext, st State) (State, error) { return st, nil }
func MapA(st State) (childpar.Input, error) { return childpar.Input{Tag: st.Seed + "-1"}, nil }
func RedA(_ flow.NodeContext, st State, out childpar.Output) (State, error) { st.OutA = out.Joined; return st, nil }
func MapB(st State) (childpar.Input, error) { return childpar.Input{Tag: st.Seed + "-2"}, nil }
func RedB(_ flow.NodeContext, st State, out childpar.Output) (State, error) { st.OutB = out.Joined; return st, nil }
func JoinOrch(_ flow.NodeContext, br flow.Branches[State]) (State, error) {
	st := br.Base()
	if s0, ok := br.At(0).State(); ok { st.OutA = s0.OutA }
	if s1, ok := br.At(1).State(); ok { st.OutB = s1.OutB }
	return st, nil
}
func Done(_ flow.NodeContext, st State) (Output, error) { return Output{Combined: st.OutA + "|" + st.OutB}, nil }
`)
	writeTestFile(t, appDir, "app/orchestrators/fanout_orch/v1/graph.go", `package fanoutorch
import (
	childpar "example.com/nestapp/internal/wayfoundrygen/bindings/tasks/child_par/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)
var Graph = flow.Orchestrator[Input, State, Output](
	flow.Edges(
		flow.StartAt(Start),
		flow.Edge(JoinOrch, flow.Finish(Done)),
	),
	flow.Parallel("outer", Start,
		flow.Call(MapA, childpar.V1).Reduce(RedA),
		flow.Call(MapB, childpar.V1).Reduce(RedB),
	).Join(JoinOrch),
)
`)
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("compile exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "in.json", `{"seed":"go"}`)

	// P0 #2: Two concurrent flow.Call branches invoking the SAME child graph with nested flow.Parallel.
	outConc, codeConc := runCLI(t, bin, appDir, []string{"WAYFOUNDRY_LIMITS_CONCURRENCY=8"}, "run", "nestapp/orchestrator/fanout-orch/v1", "--input", "in.json", "--wait", "--events")
	if codeConc != 0 || !strings.Contains(outConc, `"status": "succeeded"`) || !strings.Contains(outConc, `go-1:A+go-1:B|go-2:A+go-2:B`) {
		t.Fatalf("concurrent same-child nested parallel failed (code=%d):\n%s", codeConc, outConc)
	}
	// Verify two distinct child graph_instance_ids emitted graph.started.
	var runResp struct {
		Events []struct {
			Type      string `json:"type"`
			Execution struct {
				GraphID         string `json:"graph_id"`
				GraphInstanceID string `json:"graph_instance_id"`
			} `json:"execution"`
		} `json:"events"`
	}
	if err := json.Unmarshal([]byte(outConc), &runResp); err != nil {
		t.Fatalf("parse events: %v", err)
	}
	childStarts := make(map[string]bool)
	for _, ev := range runResp.Events {
		if ev.Type == "graph.started" && ev.Execution.GraphID == "nestapp/task/child-par/v1" {
			childStarts[ev.Execution.GraphInstanceID] = true
		}
	}
	if len(childStarts) != 2 {
		t.Fatalf("expected 2 distinct child graph_instance_ids, got %d: %v", len(childStarts), childStarts)
	}

	// P0 #3: WAYFOUNDRY_LIMITS_CONCURRENCY=1 MUST complete without deadlocking!
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "run", "nestapp/orchestrator/fanout-orch/v1", "--input", "in.json", "--wait")
	cmd.Dir = appDir
	cmd.Env = append(os.Environ(), "WAYFOUNDRY_LIMITS_CONCURRENCY=1")
	outC1, errC1 := cmd.CombinedOutput()
	if errC1 != nil || !strings.Contains(string(outC1), `"status": "succeeded"`) {
		t.Fatalf("concurrency=1 nested flow.Call failed/deadlocked (err=%v):\n%s", errC1, string(outC1))
	}
}

// =============================================================================
// Stages 2–4: Digests, Atomic Compile, --build-id, Compiler Soundness, Config,
// L2 Store Doctor/Exit Codes, Cancel without Adapters, Provenance across Resume,
// CLI Ergonomics (--version, BOM, Restricted Artifacts, Visual Collection/Loop).
// =============================================================================

func TestAlphaRound2_Stages2To4_CompilerConfigStoreAndCLI(t *testing.T) {
	bin := buildTestCLI(t)
	work := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))

	// Stage 3: --version and -v flags exit 0.
	for _, flag := range []string{"--version", "-v"} {
		if out, code := runCLI(t, bin, work, nil, flag); code != 0 || !strings.Contains(out, `"name": "wayfoundry"`) {
			t.Fatalf("wayfoundry %s expected exit 0, got %d\n%s", flag, code, out)
		}
	}

	// Stage 4 P2: wayfoundry new --module rejects invalid Go module paths.
	if out, code := runCLI(t, bin, work, nil, "new", "okapp", filepath.Join(work, "badmod"), "--module", "not a valid module!"); code != 2 {
		t.Fatalf("expected exit 2 on invalid --module, got %d\n%s", code, out)
	}

	// Stage 3: approvals <unknown> --unknown-flag rejects unknown subcommand first.
	if out, code := runCLI(t, bin, work, nil, "approvals", "decide", "fake-id", "--decision", "approve"); code != 2 || !strings.Contains(out, `unknown approvals subcommand "decide"`) {
		t.Fatalf("expected unknown approvals subcommand error, got code=%d\n%s", code, out)
	}

	// Scaffold test app.
	appDir := filepath.Join(work, "r2-app")
	if out, code := runCLI(t, bin, work, nil, "new", "r2app", appDir, "--module", "example.com/r2app"); code != 0 {
		t.Fatalf("new exit=%d\n%s", code, out)
	}
	goMod, _ := os.ReadFile(filepath.Join(appDir, "go.mod"))
	writeTestFile(t, appDir, "go.mod", string(goMod)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "task", "demo"); code != 0 {
		t.Fatalf("generate graph exit=%d\n%s", code, out)
	}

	// Stage 2 P1: Underscore numeric literals (120_000) compile cleanly.
	writeTestFile(t, appDir, "app/tasks/demo/v1/graph.go", `package demo
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
var Graph = flow.Task[Input, State, Output](
	flow.Limits(flow.LimitSet{WallClockMS: 120_000, Transitions: 32}),
	flow.Chain(Prepare, flow.Finish(Present)),
)
`)
	// Stage 2 P1: compile --build-id works with check --release, doctor, conformance AND configuration_digest matches across all!
	outComp, code := runCLI(t, bin, appDir, nil, "compile", "--environment", "development", "--build-id", "rel-v1-001")
	if code != 0 {
		t.Fatalf("compile --build-id exit=%d\n%s", code, outComp)
	}
	outCheck, code := runCLI(t, bin, appDir, nil, "check", "--release")
	if code != 0 {
		t.Fatalf("check --release after --build-id exit=%d\n%s", code, outCheck)
	}
	outDoc, code := runCLI(t, bin, appDir, nil, "doctor", "--environment", "development")
	if code != 0 {
		t.Fatalf("doctor exit=%d\n%s", code, outDoc)
	}
	outConf, code := runCLI(t, bin, appDir, nil, "conformance", "--environment", "development")
	if code != 0 {
		t.Fatalf("conformance exit=%d\n%s", code, outConf)
	}
	var compJSON, docJSON, confJSON map[string]any
	_ = json.Unmarshal([]byte(outComp), &compJSON)
	_ = json.Unmarshal([]byte(outDoc), &docJSON)
	_ = json.Unmarshal([]byte(outConf), &confJSON)
	if compJSON["configuration_digest"] != docJSON["configuration_digest"] || compJSON["configuration_digest"] != confJSON["configuration_digest"] {
		t.Fatalf("configuration_digest mismatch: compile=%v doctor=%v conformance=%v",
			compJSON["configuration_digest"], docJSON["configuration_digest"], confJSON["configuration_digest"])
	}

	// Stage 3: Missing --input names the missing flag; UTF-8 BOM JSON succeeds; broken JSON reports line/col.
	if out, code := runCLI(t, bin, appDir, nil, "run", "r2app/task/demo/v1", "--wait"); code != 2 || !strings.Contains(out, "missing required flag --input") {
		t.Fatalf("expected missing --input message, got code=%d\n%s", code, out)
	}
	bomPath := filepath.Join(appDir, "bom.json")
	if err := os.WriteFile(bomPath, append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"message":"bom-ok"}`)...), 0o644); err != nil {
		t.Fatal(err)
	}
	outRun1, code := runCLI(t, bin, appDir, nil, "run", "r2app/task/demo/v1", "--input", bomPath, "--wait")
	if code != 0 || !strings.Contains(outRun1, `"result": "bom-ok"`) {
		t.Fatalf("UTF-8 BOM --input failed (code=%d):\n%s", code, outRun1)
	}
	var r1 struct {
		RunID string `json:"run_id"`
	}
	_ = json.Unmarshal([]byte(outRun1), &r1)
	writeTestFile(t, appDir, "broken.json", "{\n  \"message\": \"hi\",\n}")
	if out, code := runCLI(t, bin, appDir, nil, "run", "r2app/task/demo/v1", "--input", "broken.json", "--wait"); code != 2 || !strings.Contains(out, "line ") {
		t.Fatalf("expected line/col JSON error, got code=%d\n%s", code, out)
	}

	// Stage 2 P1: Queued run MUST NOT accumulate spurious recovery.started/recovery.completed on unrelated CLI calls.
	outQ, code := runCLI(t, bin, appDir, nil, "run", "r2app/task/demo/v1", "--input", bomPath)
	if code != 0 {
		t.Fatalf("queued run exit=%d\n%s", code, outQ)
	}
	var rq struct {
		RunID string `json:"run_id"`
	}
	_ = json.Unmarshal([]byte(outQ), &rq)
	// Run two unrelated runs.
	_, _ = runCLI(t, bin, appDir, nil, "run", "r2app/task/demo/v1", "--input", bomPath, "--wait")
	_, _ = runCLI(t, bin, appDir, nil, "run", "r2app/task/demo/v1", "--input", bomPath, "--wait")
	outEvs, code := runCLI(t, bin, appDir, nil, "events", rq.RunID)
	if code != 0 || strings.Contains(outEvs, `"recovery.started"`) {
		t.Fatalf("queued run should not accumulate spurious recovery events (code=%d):\n%s", code, outEvs)
	}

	// Stage 2 P1: Adding side-by-side --major 2 keeps unchanged v1 export & graph --run passing (exit 0)!
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "task", "demo", "--major", "2"); code != 0 {
		t.Fatalf("generate --major 2 exit=%d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("compile v1+v2 exit=%d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "graph", "r2app/task/demo/v1", "--run", r1.RunID, "--format", "mermaid"); code != 0 {
		t.Fatalf("graph --run for unchanged v1 after --major 2 failed (code=%d):\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "export", r1.RunID, "--out", filepath.Join(work, "exp-v1")); code != 0 {
		t.Fatalf("export for unchanged v1 after --major 2 failed (code=%d):\n%s", code, out)
	}

	// Stage 2 P1: wayfoundry worker on L2 exits 4 (WF-PROFILE-005).
	if out, code := runCLI(t, bin, appDir, nil, "worker"); code != 4 || !strings.Contains(out, "WF-PROFILE-005") {
		t.Fatalf("expected worker on L2 to exit 4 with WF-PROFILE-005, got %d\n%s", code, out)
	}

	// Stage 2 P1: cancel on terminal run exits 2; cancel with --fixed-clock succeeds on queued run.
	if out, code := runCLI(t, bin, appDir, nil, "cancel", r1.RunID); code != 2 {
		t.Fatalf("expected exit 2 cancelling already-terminal run, got %d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "cancel", rq.RunID, "--fixed-clock", "2026-12-24T12:00:00Z", "--reason", "test"); code != 0 || !strings.Contains(out, `"status": "cancelled"`) {
		t.Fatalf("cancel queued run with --fixed-clock failed (code=%d):\n%s", code, out)
	}

	// Stage 2 P1: Non-atomic compile rollback on failure (new broken graph leaves zero partial binding.gen.go).
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "task", "broken_atomic"); code != 0 {
		t.Fatalf("gen broken_atomic exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tasks/broken_atomic/v1/contract.go", `package brokenatomic
type Input struct { Flag bool `+"`json:\"flag,omitempty\"`"+` }
type State struct { Input }
type Output struct { OK bool `+"`json:\"ok\"`"+` }
`)
	if _, code := runCLI(t, bin, appDir, nil, "compile"); code == 0 {
		t.Fatalf("expected compile failure on WF-CONTRACT-005")
	}
	tornBinding := filepath.Join(appDir, "internal", "wayfoundrygen", "bindings", "tasks", "broken_atomic", "v1", "binding.gen.go")
	if _, err := os.Stat(tornBinding); err == nil {
		t.Fatalf("failed compile left torn binding file on disk: %s", tornBinding)
	}
	_ = os.RemoveAll(filepath.Join(appDir, "app", "tasks", "broken_atomic"))

	// Stage 2 P1: Multi-document YAML rejected, negative models.yaml parameters rejected, trusted_waiver skips WF-RECOVERY-012.
	appCfgPath := filepath.Join(appDir, "config", "application.yaml")
	origAppCfg, _ := os.ReadFile(appCfgPath)
	writeTestFile(t, appDir, "config/application.yaml", string(origAppCfg)+"\n---\nbogus: true\n")
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 2 || !strings.Contains(out, "multi-document YAML") {
		t.Fatalf("expected multi-document YAML rejection, got code=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "config/application.yaml", string(origAppCfg))

	writeTestFile(t, appDir, "config/models.yaml", `schema_version: "0.1.0-alpha"
profiles:
  bad:
    provider: openai
    model: gpt-4o-mini
    timeout: 10s
    retry_ceiling: 0
    token_ceiling: 1024
    cost_ceiling_microunits: 0
    response_contract: required
    parameters:
      temperature: -5
      max_output_tokens: -10
`)
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 2 || !strings.Contains(out, "temperature") {
		t.Fatalf("expected negative temperature rejection, got code=%d\n%s", code, out)
	}
	_ = os.Remove(filepath.Join(appDir, "config", "models.yaml"))

	// Stage 2 P1: doctor detects future store_meta.schema_version = 99 (exit 4) AND corrupt runtime.db (exit 5).
	dbPath := filepath.Join(appDir, "var", "wayfoundry", "runtime.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE store_meta SET value = 99 WHERE key = 'schema_version'`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if out, code := runCLI(t, bin, appDir, nil, "doctor"); code != 4 {
		t.Fatalf("expected doctor exit 4 on schema_version=99, got %d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "runs", "list"); code != 4 {
		t.Fatalf("expected runs list exit 4 on schema_version=99, got %d\n%s", code, out)
	}
	if err := os.WriteFile(dbPath, []byte("NOT A SQLITE DATABASE"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := runCLI(t, bin, appDir, nil, "doctor"); code != 5 {
		t.Fatalf("expected doctor exit 5 on corrupt runtime.db, got %d\n%s", code, out)
	}
}

func TestAlphaRound2_CompilerTopologyHelperAndProvenanceChecks(t *testing.T) {
	// Direct compiler unit tests for ambiguous edges, parallel branch edges, duplicate branches,
	// Finish/acyclic loop headers, and inter-procedural helper analysis.
	bin := buildTestCLI(t)
	wfRoot := filepath.ToSlash(repoRootDir(t))

	mkApp := func(t *testing.T) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "app")
		if out, code := runCLI(t, bin, filepath.Dir(dir), nil, "new", "chk", dir, "--module", "example.com/chk"); code != 0 {
			t.Fatalf("new exit=%d\n%s", code, out)
		}
		gm, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
		writeTestFile(t, dir, "go.mod", string(gm)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
		if out, code := runCLI(t, bin, dir, nil, "generate", "graph", "task", "g"); code != 0 {
			t.Fatalf("gen graph exit=%d\n%s", code, out)
		}
		return dir
	}

	t.Run("AmbiguousPlainNodeEdgesRejected", func(t *testing.T) {
		dir := mkApp(t)
		writeTestFile(t, dir, "app/tasks/g/v1/nodes.go", `package g
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
func Prepare(_ flow.NodeContext, st State) (State, error) { return st, nil }
func A(_ flow.NodeContext, st State) (State, error) { return st, nil }
func B(_ flow.NodeContext, st State) (State, error) { return st, nil }
func Present(_ flow.NodeContext, st State) (Output, error) { return Output{Result: st.Result}, nil }
`)
		writeTestFile(t, dir, "app/tasks/g/v1/graph.go", `package g
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
var Graph = flow.Task[Input, State, Output](
	flow.Edges(
		flow.StartAt(Prepare),
		flow.Edge(Prepare, A),
		flow.Edge(Prepare, B),
		flow.Edge(A, flow.Finish(Present)),
		flow.Edge(B, Present),
	),
)
`)
		if _, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir}); err == nil || !strings.Contains(err.Error(), "WF-AUTHOR-046") {
			t.Fatalf("expected WF-AUTHOR-046 on ambiguous plain edges, got: %v", err)
		}
	})

	t.Run("DuplicateParallelBranchAndFinishLoopHeaderRejected", func(t *testing.T) {
		dir := mkApp(t)
		writeTestFile(t, dir, "app/tasks/g/v1/nodes.go", `package g
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
func Prepare(_ flow.NodeContext, st State) (State, error) { return st, nil }
func A(_ flow.NodeContext, st State) (State, error) { return st, nil }
func J(_ flow.NodeContext, br flow.Branches[State]) (State, error) { return br.Base(), nil }
func Present(_ flow.NodeContext, st State) (Output, error) { return Output{Result: st.Result}, nil }
`)
		writeTestFile(t, dir, "app/tasks/g/v1/graph.go", `package g
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
var Graph = flow.Task[Input, State, Output](
	flow.Edges(
		flow.StartAt(Prepare),
		flow.Edge(J, flow.Finish(Present)),
	),
	flow.Parallel("dup", Prepare, A, A).Join(J),
	flow.Loop("bad_finish").Header(Present).MaxVisits(3),
)
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-FLOW-002") || !strings.Contains(err.Error(), "WF-FLOW-006") {
			t.Fatalf("expected WF-FLOW-002 + WF-FLOW-006, got: %v", err)
		}
	})

	t.Run("InterProceduralHelperRouterClockRejected", func(t *testing.T) {
		dir := mkApp(t)
		writeTestFile(t, dir, "app/tasks/g/v1/nodes.go", `package g
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
func hiddenClock(ctx flow.NodeContext) error {
	_, err := ctx.Now("sneaky")
	return err
}
func Prepare(_ flow.NodeContext, st State) (State, error) { return st, nil }
func Decide(ctx flow.NodeContext, st State) (flow.Route, error) {
	if err := hiddenClock(ctx); err != nil {
		return "", err
	}
	return "ok", nil
}
func Present(_ flow.NodeContext, st State) (Output, error) { return Output{Result: st.Result}, nil }
`)
		writeTestFile(t, dir, "app/tasks/g/v1/graph.go", `package g
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
var Graph = flow.Task[Input, State, Output](
	flow.Edges(
		flow.StartAt(Prepare),
		flow.Edge(Prepare, flow.Router(Decide)),
		flow.Edge(Decide, flow.Finish(Present)).Default(),
	),
)
`)
		if _, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir}); err == nil || !strings.Contains(err.Error(), "WF-AUTHOR-017") {
			t.Fatalf("expected WF-AUTHOR-017 for helper ctx.Now inside router, got: %v", err)
		}
	})
}

func TestAlphaRound2_ProvenanceRestrictedArtifactPanicAndVisual(t *testing.T) {
	bin := buildTestCLI(t)
	work := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))
	appDir := filepath.Join(work, "prov-app")

	if out, code := runCLI(t, bin, work, nil, "new", "prov", appDir, "--module", "example.com/prov"); code != 0 {
		t.Fatalf("new exit=%d\n%s", code, out)
	}
	gm, _ := os.ReadFile(filepath.Join(appDir, "go.mod"))
	writeTestFile(t, appDir, "go.mod", string(gm)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")

	// Tool 1: read tool (records upstream operation_id before approval gate).
	if out, code := runCLI(t, bin, appDir, nil, "generate", "tool", "sec", "lookup", "--effect", "read"); code != 0 {
		t.Fatalf("gen lookup exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tools/sec/lookup/v1/contract.go", `package lookup
type Input struct { Key string `+"`json:\"key\" validate:\"required\"`"+` }
type Output struct { Val string `+"`json:\"val\"`"+` }
`)
	writeTestFile(t, appDir, "app/tools/sec/lookup/v1/tool.go", `package lookup
import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"
var Tool = tool.Read[Input, Output](
	func(_ tool.Context, in Input) tool.Outcome[Output] {
		return tool.OK(Output{Val: "enriched:" + in.Key})
	},
	tool.Scope("ioc:{key}"),
)
`)

	// Tool 2: write tool (triggers waiting_approval).
	if out, code := runCLI(t, bin, appDir, nil, "generate", "tool", "sec", "escalate", "--effect", "write"); code != 0 {
		t.Fatalf("gen escalate exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tools/sec/escalate/v1/contract.go", `package escalate
type Input struct { Key string `+"`json:\"key\" validate:\"required\"`"+` }
type Output struct { Ticket string `+"`json:\"ticket\"`"+` }
`)
	writeTestFile(t, appDir, "app/tools/sec/escalate/v1/tool.go", `package escalate
import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"
var Tool = tool.Write[Input, Output](
	func(_ tool.Context, in Input) tool.Outcome[Output] {
		return tool.OK(Output{Ticket: "INC-" + in.Key})
	},
	tool.Scope("incident:{key}"),
	tool.Idempotency(func(in Input) string { return "inc-" + in.Key }),
)
`)

	// Graph 1: lookup -> escalate (pauses waiting_approval) -> commit Restricted artifact -> finish.
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "task", "triage"); code != 0 {
		t.Fatalf("gen triage exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tasks/triage/v1/contract.go", `package triage
import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
type Input struct {
	Key   string `+"`json:\"key\" validate:\"required\"`"+`
	Panic bool   `+"`json:\"panic\"`"+`
}
type State struct {
	Input
	Val    string        `+"`json:\"val\"`"+`
	Ticket string        `+"`json:\"ticket\"`"+`
	Ref    *artifact.Ref `+"`json:\"ref,omitempty\"`"+`
}
type Output struct {
	Ticket string        `+"`json:\"ticket\"`"+`
	Ref    *artifact.Ref `+"`json:\"ref,omitempty\"`"+`
}
`)
	writeTestFile(t, appDir, "app/tasks/triage/v1/nodes.go", `package triage
import (
	"example.com/prov/internal/wayfoundrygen/bindings/tools/sec/escalate/v1"
	"example.com/prov/internal/wayfoundrygen/bindings/tools/sec/lookup/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)
func Enrich(ctx flow.NodeContext, st State) (State, error) {
	if st.Panic {
		panic("CHAOS_ROUND2_BOOM")
	}
	res := tool.Call(ctx, lookup.V1, lookup.Input{Key: st.Key})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.Val = out.Val
	return st, nil
}
func Escalate(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, escalate.V1, escalate.Input{Key: st.Key})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.Ticket = out.Ticket
	return st, nil
}
func SaveReport(ctx flow.NodeContext, st State) (State, error) {
	ref, err := artifact.CommitJSON(ctx, "restricted_triage", artifact.Restricted, map[string]string{"val": st.Val, "ticket": st.Ticket})
	if err != nil {
		return st, err
	}
	st.Ref = &ref
	return st, nil
}
func Done(_ flow.NodeContext, st State) (Output, error) {
	return Output{Ticket: st.Ticket, Ref: st.Ref}, nil
}
`)
	writeTestFile(t, appDir, "app/tasks/triage/v1/graph.go", `package triage
import (
	"example.com/prov/internal/wayfoundrygen/bindings/tools/sec/escalate/v1"
	"example.com/prov/internal/wayfoundrygen/bindings/tools/sec/lookup/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)
var Graph = flow.Task[Input, State, Output](
	flow.Uses(lookup.V1, escalate.V1),
	flow.Chain(Enrich, Escalate, SaveReport, flow.Finish(Done)),
)
`)

	// Graph 2: Collection + Loop for Mermaid visualization check.
	if out, code := runCLI(t, bin, appDir, nil, "generate", "graph", "context", "scan"); code != 0 {
		t.Fatalf("gen scan exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/contexts/scan/v1/contract.go", `package scan
type Input struct { Hosts []string `+"`json:\"hosts\" validate:\"required\"`"+` }
type State struct { Input; Done bool `+"`json:\"done\"`"+` }
type Output struct { Done bool `+"`json:\"done\"`"+` }
`)
	writeTestFile(t, appDir, "app/contexts/scan/v1/nodes.go", `package scan
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
func SelectHosts(_ flow.NodeContext, st State) ([]string, error) { return st.Hosts, nil }
func HostKey(h string) string { return h }
func ScanHost(_ flow.ItemContext[string], st State) (State, error) { return st, nil }
func MergeHosts(_ flow.NodeContext, br flow.Branches[State]) (State, error) { st := br.Base(); st.Done = true; return st, nil }
func RouteCheck(_ flow.NodeContext, st State) (flow.Route, error) { return "finish", nil }
func Present(_ flow.NodeContext, st State) (Output, error) { return Output{Done: st.Done}, nil }
`)
	writeTestFile(t, appDir, "app/contexts/scan/v1/graph.go", `package scan
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Edges(
		flow.StartAt(SelectHosts),
		flow.Edge(MergeHosts, flow.Router(RouteCheck)),
		flow.Edge(RouteCheck, flow.Finish(Present)).Route("finish"),
		flow.Edge(RouteCheck, MergeHosts).Default(),
	),
	flow.Collection[State, string]("scan_hosts", SelectHosts, HostKey, ScanHost).Max(16).Join(MergeHosts),
	flow.Loop("retry_merge").Header(MergeHosts).MaxVisits(3),
)
`)

	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("compile exit=%d\n%s", code, out)
	}

	// Verify Mermaid renders flow.Collection edges and flow.Loop bounds.
	merm, code := runCLI(t, bin, appDir, nil, "graph", "prov/context/scan/v1", "--format", "mermaid")
	if code != 0 || !strings.Contains(merm, "collection:scan_hosts") || !strings.Contains(merm, "loop:retry_merge max=3") {
		t.Fatalf("expected collection edges and loop header in Mermaid (code=%d):\n%s", code, merm)
	}

	// 1. Run triage -> pauses at waiting_approval; check approval.definition_digest == run.definition_digest.
	writeTestFile(t, appDir, "in.json", `{"key":"abc","panic":false}`)
	outPause, code := runCLI(t, bin, appDir, nil, "run", "prov/task/triage/v1", "--input", "in.json", "--wait")
	if code != 0 {
		t.Fatalf("triage pause exit=%d\n%s", code, outPause)
	}
	var pauseResp struct {
		RunID            string `json:"run_id"`
		DefinitionDigest string `json:"definition_digest"`
		Status           string `json:"status"`
		PendingApprovals []struct {
			ApprovalID       string `json:"approval_id"`
			DefinitionDigest string `json:"definition_digest"`
		} `json:"pending_approvals"`
	}
	if err := json.Unmarshal([]byte(outPause), &pauseResp); err != nil || pauseResp.Status != "waiting_approval" || len(pauseResp.PendingApprovals) != 1 {
		t.Fatalf("unexpected pause response: err=%v out=%s", err, outPause)
	}
	if pauseResp.PendingApprovals[0].DefinitionDigest != pauseResp.DefinitionDigest {
		t.Fatalf("approval.definition_digest (%s) != run.definition_digest (%s)",
			pauseResp.PendingApprovals[0].DefinitionDigest, pauseResp.DefinitionDigest)
	}

	// 2. Approve and resume -> verify artifact provenance.operation_ids is NON-EMPTY across L2 resume!
	outApp, code := runCLI(t, bin, appDir, nil, "approvals", "approve", pauseResp.PendingApprovals[0].ApprovalID,
		"--principal", "user:lead", "--principal-class", "approver", "--reason", "approved", "--resume")
	if code != 0 {
		t.Fatalf("approve --resume exit=%d\n%s", code, outApp)
	}
	var appResp struct {
		Run struct {
			Status string `json:"status"`
			Output struct {
				Ref struct {
					ArtifactID string `json:"artifact_id"`
					Provenance struct {
						OperationIDs []string `json:"operation_ids"`
					} `json:"provenance"`
				} `json:"ref"`
			} `json:"output"`
		} `json:"run"`
	}
	if err := json.Unmarshal([]byte(outApp), &appResp); err != nil || appResp.Run.Status != "succeeded" {
		t.Fatalf("unexpected approve resume response: err=%v out=%s", err, outApp)
	}
	if len(appResp.Run.Output.Ref.Provenance.OperationIDs) < 2 {
		t.Fatalf("expected >=2 operation_ids in provenance after resume, got %v", appResp.Run.Output.Ref.Provenance.OperationIDs)
	}

	// 3. Restricted artifact download denied without authorized principal (exit 3), allowed with auditor (exit 0).
	artID := appResp.Run.Output.Ref.ArtifactID
	if out, code := runCLI(t, bin, appDir, nil, "artifacts", "get", artID); code != 3 || !strings.Contains(out, "WF-ARTIFACT-005") {
		t.Fatalf("expected exit 3 WF-ARTIFACT-005 on restricted artifact without principal, got %d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "artifacts", "get", artID, "--principal", "user:sec", "--principal-class", "auditor"); code != 0 || !strings.Contains(out, "INC-abc") {
		t.Fatalf("expected authorized auditor download to succeed, got %d\n%s", code, out)
	}

	// 4. Recovered panic preserves redacted panic detail + file:line.
	writeTestFile(t, appDir, "in_panic.json", `{"key":"abc","panic":true}`)
	outPanic, code := runCLI(t, bin, appDir, nil, "run", "prov/task/triage/v1", "--input", "in_panic.json", "--wait")
	if code != 6 || !strings.Contains(outPanic, "CHAOS_ROUND2_BOOM") {
		t.Fatalf("expected exit 6 with panic message CHAOS_ROUND2_BOOM, got code=%d\n%s", code, outPanic)
	}
}
