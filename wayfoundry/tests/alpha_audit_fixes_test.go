package tests

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/schema"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/visual"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func buildTestCLI(t *testing.T) string {
	t.Helper()
	binDir := t.TempDir()
	binPath := filepath.Join(binDir, "wayfoundry.exe")
	cmd := exec.Command("go", "build", "-o", binPath, "./cmd/wayfoundry")
	cmd.Dir = repoRootDir(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build wayfoundry CLI: %v\n%s", err, string(out))
	}
	return binPath
}

func runCLI(t *testing.T, binPath, cwd string, extraEnv []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode()
	}
	t.Fatalf("exec %v failed unexpectedly: %v\n%s", args, err, string(out))
	return string(out), 1
}

// Covers P0-1, P0-2, P0-3, P0-4, P1-1, P1-3, P1-7, P1-8, P2-1, P2-3, P2-4, P2-5, P2-11, P2-15.
func TestAlphaAudit_CLIContractSecurityAndLifecycle(t *testing.T) {
	bin := buildTestCLI(t)
	work := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))

	// P0-2: Trailing flags after positional args must be honored (--pretend must NOT mutate disk).
	pretendDir := filepath.Join(work, "pretend-app")
	out, code := runCLI(t, bin, work, nil, "new", "demo", pretendDir, "--module", "example.com/demo", "--pretend")
	if code != 0 {
		t.Fatalf("new --pretend exit=%d\n%s", code, out)
	}
	if !strings.Contains(out, `"pretend": true`) {
		t.Fatalf("expected pretend: true in output:\n%s", out)
	}
	if _, err := os.Stat(pretendDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected --pretend not to create %s", pretendDir)
	}

	// P2-4: Deterministic action ordering across two --pretend runs.
	out2, _ := runCLI(t, bin, work, nil, "new", "demo", pretendDir, "--module", "example.com/demo", "--pretend")
	if out != out2 {
		t.Fatalf("expected deterministic new --pretend output:\n1:\n%s\n2:\n%s", out, out2)
	}

	// P0-1: Create real app with trailing --module, verify runtime blank-import in cmd/demo/main.go.
	appDir := filepath.Join(work, "demo-app")
	out, code = runCLI(t, bin, work, nil, "new", "demo", appDir, "--module", "example.com/demo")
	if code != 0 {
		t.Fatalf("new exit=%d\n%s", code, out)
	}
	goModBytes, err := os.ReadFile(filepath.Join(appDir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goModBytes), "module example.com/demo") {
		t.Fatalf("expected module example.com/demo in go.mod, got:\n%s", string(goModBytes))
	}
	mainBytes, err := os.ReadFile(filepath.Join(appDir, "cmd", "demo", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainBytes), "github.com/dustinnoe/wayfoundry/wayfoundry/runtime") {
		t.Fatalf("expected cmd/demo/main.go to anchor wayfoundry/runtime, got:\n%s", string(mainBytes))
	}
	// Point go.mod to local checkout for offline test execution.
	writeTestFile(t, appDir, "go.mod", string(goModBytes)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")

	// P0-2: generate graph & tool with trailing flags (--pretend must not write, --major/--effect/--repo honored).
	out, code = runCLI(t, bin, work, nil, "generate", "graph", "task", "sample_job", "--major", "1", "--repo", appDir, "--pretend")
	if code != 0 || !strings.Contains(out, `"pretend": true`) {
		t.Fatalf("generate graph --pretend exit=%d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(appDir, "app", "tasks", "sample_job", "v1")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("generate graph --pretend should not write files")
	}
	out, code = runCLI(t, bin, work, nil, "generate", "graph", "task", "sample_job", "--major", "1", "--repo", appDir)
	if code != 0 {
		t.Fatalf("generate graph exit=%d\n%s", code, out)
	}
	out, code = runCLI(t, bin, work, nil, "generate", "tool", "acme", "ping", "--effect", "read", "--major", "1", "--repo", appDir, "--pretend")
	if code != 0 || !strings.Contains(out, `"pretend": true`) {
		t.Fatalf("generate tool trailing flags exit=%d\n%s", code, out)
	}

	// P0-4: Path traversal in wayfoundry destroy must fail with exit 2 and never touch sibling dir.
	victimDir := filepath.Join(work, "victim_outside")
	writeTestFile(t, victimDir, "important.txt", "do not move")
	out, code = runCLI(t, bin, work, nil, "destroy", "--repo", appDir, "--yes", "../victim_outside")
	if code != 2 {
		t.Fatalf("expected exit 2 on destroy path traversal, got %d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(victimDir, "important.txt")); err != nil {
		t.Fatalf("victim_outside was moved/deleted! %v", err)
	}

	// P2-5: Valid destroy moves into var/wayfoundry/_quarantine/ (ignored by go test ./...).
	out, code = runCLI(t, bin, work, nil, "generate", "graph", "task", "disposable", "--major", "1", "--repo", appDir)
	if code != 0 {
		t.Fatalf("generate disposable exit=%d\n%s", code, out)
	}
	out, code = runCLI(t, bin, work, nil, "destroy", "app/tasks/disposable/v1", "--repo", appDir, "--yes")
	if code != 0 {
		t.Fatalf("destroy valid dir exit=%d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(appDir, "var", "wayfoundry", "_quarantine", "app", "tasks", "disposable", "v1")); err != nil {
		t.Fatalf("expected quarantine under var/wayfoundry/_quarantine: %v", err)
	}

	// P1-8: Multi-environment production.yaml overriding limits + explicit policies.yaml.
	writeTestFile(t, appDir, "config/policies.yaml", `schema_version: "0.1.0-alpha"
authorization:
  default: deny
  grants: []
approval:
  default: required
  rules: []
`)
	writeTestFile(t, appDir, "config/environments/production.yaml", `schema_version: "0.1.0-alpha"
limits:
  transitions: 32
`)

	// Compile once (default development) and check BOTH development and production --release!
	out, code = runCLI(t, bin, appDir, nil, "compile")
	if code != 0 {
		t.Fatalf("compile exit=%d\n%s", code, out)
	}
	if out, code = runCLI(t, bin, appDir, nil, "check", "--release"); code != 0 {
		t.Fatalf("check --release (development) exit=%d\n%s", code, out)
	}
	if out, code = runCLI(t, bin, appDir, nil, "check", "--environment", "production", "--release"); code != 0 {
		t.Fatalf("check --environment production --release exit=%d (expected 0 under base-config compile)\n%s", code, out)
	}

	// P2-1 & P2-15: Subcommand --help exits 0; invalid flags/args exit 2.
	for _, helpCmd := range [][]string{
		{"new", "--help"}, {"generate", "--help"}, {"generate", "graph", "--help"},
		{"compile", "--help"}, {"check", "--help"}, {"graph", "--help"}, {"doctor", "--help"}, {"version", "--help"},
	} {
		if out, code := runCLI(t, bin, appDir, nil, helpCmd...); code != 0 {
			t.Fatalf("expected exit 0 for %v, got %d\n%s", helpCmd, code, out)
		}
	}
	for _, badCmd := range [][]string{
		{"generate"}, {"approvals"}, {"version", "--bogus"},
		{"events", "019b76db-9262-7002-8000-000000000002", "--after", "-1"},
		{"inspect", "019b76db-9262-7002-8000-000000000002", "--format", "bogus"},
	} {
		if out, code := runCLI(t, bin, appDir, nil, badCmd...); code != 2 {
			t.Fatalf("expected exit 2 for %v, got %d\n%s", badCmd, code, out)
		}
	}

	// P2-3 & P0-2: Trailing --format dot on graph outputs single-escaped \n (not \\n).
	dotOut, code := runCLI(t, bin, appDir, nil, "graph", "demo/task/sample-job/v1", "--format", "dot")
	if code != 0 || !strings.Contains(dotOut, "digraph wayfoundry") {
		t.Fatalf("graph --format dot exit=%d\n%s", code, dotOut)
	}
	if strings.Contains(dotOut, `\\n`) {
		t.Fatalf("expected single-escaped \\n in DOT labels, got:\n%s", dotOut)
	}

	// P0-3: Input contract violation exits 2 (not 1!).
	writeTestFile(t, appDir, "bad_input.json", `{}`)
	out, code = runCLI(t, bin, appDir, nil, "run", "demo/task/sample-job/v1", "--input", "bad_input.json", "--wait")
	if code != 2 {
		t.Fatalf("expected exit 2 on INPUT_CONTRACT_VIOLATION, got %d\n%s", code, out)
	}

	// P1-1: Running twice with the same --fixed-clock on L2 SQLite succeeds without UNIQUE crash.
	writeTestFile(t, appDir, "good_input.json", `{"message":"hello"}`)
	out1, code1 := runCLI(t, bin, appDir, nil, "run", "demo/task/sample-job/v1", "--input", "good_input.json", "--wait", "--fixed-clock", "2026-06-01T12:00:00Z")
	if code1 != 0 {
		t.Fatalf("L2 fixed-clock run 1 exit=%d\n%s", code1, out1)
	}
	out2, code2 := runCLI(t, bin, appDir, nil, "run", "demo/task/sample-job/v1", "--input", "good_input.json", "--wait", "--fixed-clock", "2026-06-01T12:00:00Z")
	if code2 != 0 {
		t.Fatalf("L2 fixed-clock run 2 exit=%d\n%s", code2, out2)
	}
	var run1Summary struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal([]byte(out1), &run1Summary); err != nil || run1Summary.RunID == "" {
		t.Fatalf("parse run 1 summary: %v\n%s", err, out1)
	}

	// P2-11: approvals list returns [] (not null) when empty.
	appsOut, code := runCLI(t, bin, appDir, nil, "approvals", "list")
	if code != 0 || strings.TrimSpace(appsOut) != "[]" {
		t.Fatalf("expected [] from approvals list, got exit=%d out=%q", code, appsOut)
	}

	// P1-3: Editing nodes.go without recompiling must fail wayfoundry run with exit 4 (WF-GENERATOR-006).
	nodesPath := filepath.Join(appDir, "app", "tasks", "sample_job", "v1", "nodes.go")
	origNodes, _ := os.ReadFile(nodesPath)
	writeTestFile(t, appDir, "app/tasks/sample_job/v1/nodes.go", strings.Replace(string(origNodes), "state.Message", `state.Message + "!"`, 1))
	out, code = runCLI(t, bin, appDir, nil, "run", "demo/task/sample-job/v1", "--input", "good_input.json", "--wait")
	if code != 4 || !strings.Contains(out, "WF-GENERATOR-006") {
		t.Fatalf("expected exit 4 WF-GENERATOR-006 on stale run, got exit=%d\n%s", code, out)
	}

	// P1-7: After changing limits and recompiling to a new definition_digest, exporting or
	// graph-overlaying run 1 fails closed with exit 4 unless --allow-manifest-mismatch is supplied.
	appCfgPath := filepath.Join(appDir, "config", "application.yaml")
	appCfgBytes, _ := os.ReadFile(appCfgPath)
	writeTestFile(t, appDir, "config/application.yaml", string(appCfgBytes)+"\nlimits:\n  transitions: 123\n")
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("recompile exit=%d\n%s", code, out)
	}
	expOut := filepath.Join(work, "bundle")
	if out, code := runCLI(t, bin, appDir, nil, "export", run1Summary.RunID, "--out", expOut); code != 4 {
		t.Fatalf("expected exit 4 on digest-mismatched export, got %d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "export", run1Summary.RunID, "--out", expOut, "--allow-manifest-mismatch"); code != 0 {
		t.Fatalf("expected exit 0 on export --allow-manifest-mismatch, got %d\n%s", code, out)
	}
	if out, code := runCLI(t, bin, appDir, nil, "graph", "demo/task/sample-job/v1", "--run", run1Summary.RunID); code != 4 {
		t.Fatalf("expected exit 4 on digest-mismatched graph --run, got %d\n%s", code, out)
	}
}

// Covers P1-4, P1-5, P1-6, P1-12, P1-14, P1-2b, P2-10a, P2-16, P2-17.
func TestAlphaAudit_ConfigAndCompilerValidationHardening(t *testing.T) {
	wfRoot := filepath.ToSlash(repoRootDir(t))

	makeBaseApp := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		writeTestFile(t, dir, "go.mod", "module example.com/valtest\n\ngo 1.26.0\n\nrequire github.com/dustinnoe/wayfoundry/wayfoundry v0.0.0\n\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
		writeTestFile(t, dir, "config/application.yaml", "schema_version: \"0.1.0-alpha\"\napplication_id: valtest\nruntime_spec_version: \"0.1.0-alpha\"\ndurability: L2\n")
		writeTestFile(t, dir, "app/tasks/base/v1/contract.go", `package base

type Status string

const StatusReady Status = "ready"

type SubItem struct {
	Label string `+"`json:\"label\"`"+`
}

type Input struct {
	Items []SubItem `+"`json:\"items\"`"+`
}

type State struct {
	Input
	Tags []string `+"`json:\"tags\"`"+`
}

type Output struct {
	Done bool `+"`json:\"done\"`"+`
}
`)
		writeTestFile(t, dir, "app/tasks/base/v1/graph.go", `package base

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

var Graph = flow.Task[Input, State, Output](
	flow.Chain(StepOne, flow.Finish(Done)),
)
`)
		writeTestFile(t, dir, "app/tasks/base/v1/nodes.go", `package base

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

func StepOne(_ flow.NodeContext, st State) (State, error) { return st, nil }
func Done(_ flow.NodeContext, st State) (Output, error)   { return Output{Done: true}, nil }
`)
		writeTestFile(t, dir, "app/tasks/base/v1/graph_test.go", `package base

import "testing"

func TestBase(t *testing.T) {}
`)
		return dir
	}

	// P1-14 & P1-2: Supporting types/consts re-exported in binding.gen.go; []string on State passes compile.
	t.Run("BindingReExportsAndSliceAutoInit", func(t *testing.T) {
		dir := makeBaseApp(t)
		unit, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err != nil {
			t.Fatalf("Compile failed: %v", err)
		}
		bindSrc := string(unit.GeneratedFiles["internal/wayfoundrygen/bindings/tasks/base/v1/binding.gen.go"])
		if !strings.Contains(bindSrc, "type SubItem = implementation.SubItem") ||
			!strings.Contains(bindSrc, "type Status = implementation.Status") ||
			!strings.Contains(bindSrc, "StatusReady = implementation.StatusReady") {
			t.Fatalf("expected supporting types & consts in binding.gen.go, got:\n%s", bindSrc)
		}
	})

	// P1-2b: Non-pointer artifact.Ref on auto-init State is rejected statically at compile time.
	t.Run("AutoInitRejectsNonPointerArtifactRef", func(t *testing.T) {
		dir := makeBaseApp(t)
		writeTestFile(t, dir, "app/tasks/base/v1/contract.go", `package base

import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

type Input struct {
	Name string `+"`json:\"name\"`"+`
}
type State struct {
	Input
	Ref artifact.Ref `+"`json:\"ref\"`"+`
}
type Output struct {
	Done bool `+"`json:\"done\"`"+`
}
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-AUTHOR-059") {
			t.Fatalf("expected WF-AUTHOR-059 for non-pointer artifact.Ref, got: %v", err)
		}
	})

	// P1-6: Wrong handler signature is rejected statically at compile time.
	t.Run("WrongHandlerSignatureRejected", func(t *testing.T) {
		dir := makeBaseApp(t)
		writeTestFile(t, dir, "app/tasks/base/v1/nodes.go", `package base

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

func StepOne(st State) State                             { return st }
func Done(_ flow.NodeContext, st State) (Output, error) { return Output{Done: true}, nil }
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-AUTHOR-011") {
			t.Fatalf("expected WF-AUTHOR-011 for wrong handler signature, got: %v", err)
		}
	})

	// P1-12: Duplicate flow.Loop IDs rejected statically.
	t.Run("DuplicateLoopIDRejected", func(t *testing.T) {
		dir := makeBaseApp(t)
		writeTestFile(t, dir, "app/tasks/base/v1/graph.go", `package base

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

var Graph = flow.Task[Input, State, Output](
	flow.Edges(
		flow.StartAt(StepOne),
		flow.Edge(StepOne, flow.Router(Decide)),
		flow.Edge(Decide, StepOne).Route("again"),
		flow.Edge(Decide, flow.Finish(Done)).Default(),
	),
	flow.Loop("dup").Header(StepOne).MaxVisits(3),
	flow.Loop("dup").Header(Decide).MaxVisits(3),
)
`)
		writeTestFile(t, dir, "app/tasks/base/v1/nodes.go", `package base

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

func StepOne(_ flow.NodeContext, st State) (State, error) { return st, nil }
func Decide(_ flow.NodeContext, st State) (flow.Route, error) { return flow.Route("done"), nil }
func Done(_ flow.NodeContext, st State) (Output, error)   { return Output{Done: true}, nil }
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-FLOW-002") {
			t.Fatalf("expected WF-FLOW-002 for duplicate loop_id, got: %v", err)
		}
	})

	// P2-16: Package-level var in nodes.go and direct time.Now() rejected statically.
	t.Run("PackageVarAndTimeNowRejected", func(t *testing.T) {
		dir := makeBaseApp(t)
		writeTestFile(t, dir, "app/tasks/base/v1/nodes.go", `package base

import (
	"time"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var globalCounter int

func StepOne(_ flow.NodeContext, st State) (State, error) {
	globalCounter++
	_ = time.Now()
	return st, nil
}
func Done(_ flow.NodeContext, st State) (Output, error) { return Output{Done: true}, nil }
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-COMPILER-004") || !strings.Contains(err.Error(), "WF-STATE-003") {
			t.Fatalf("expected WF-COMPILER-004 and WF-STATE-003, got: %v", err)
		}
	})

	// P2-10a: Broken graph_test.go fails --release check.
	t.Run("BrokenTestFailsReleaseCheck", func(t *testing.T) {
		dir := makeBaseApp(t)
		writeTestFile(t, dir, "app/tasks/base/v1/graph_test.go", `package base
import "testing"
func TestBroken(t *testing.T) { _ = UndefinedSymbol }
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir, Release: true})
		if err == nil || !strings.Contains(err.Error(), "WF-CONVENTION-022") {
			t.Fatalf("expected WF-CONVENTION-022 on broken test file, got: %v", err)
		}
	})

	// P1-4: policies.yaml rejects invalid effects, bogus actions, and ../ scope traversal.
	t.Run("PoliciesGrantStrictValidation", func(t *testing.T) {
		dir := makeBaseApp(t)
		writeTestFile(t, dir, "config/policies.yaml", `schema_version: "0.1.0-alpha"
authorization:
  default: deny
  grants:
    - rule_id: bad_grant
      principal_class: operator
      graphs: ["valtest/task/base/v1"]
      tools: ["valtest/tool/acme/ping/v1"]
      effects: ["read"]
      scopes: ["issues:../escape"]
      environments: ["development"]
      actions: ["invoke"]
approval:
  default: required
  rules: []
`)
		if _, err := config.Load(config.LoadOptions{RepoRoot: dir}); err == nil || !strings.Contains(err.Error(), "..") {
			t.Fatalf("expected scope traversal error, got: %v", err)
		}
	})

	// P1-5: L1 env overlay inheriting storage fails; unknown WAYFOUNDRY_* fails.
	t.Run("L1OverlayAndEnvVarValidation", func(t *testing.T) {
		dir := makeBaseApp(t)
		writeTestFile(t, dir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: valtest
runtime_spec_version: "0.1.0-alpha"
durability: L2
storage:
  metadata:
    kind: sqlite
    path: var/wayfoundry/runtime.db
  artifacts:
    kind: filesystem
    root: var/wayfoundry/artifacts
`)
		writeTestFile(t, dir, "config/environments/staging.yaml", `schema_version: "0.1.0-alpha"
durability: L1
`)
		if _, err := config.Load(config.LoadOptions{RepoRoot: dir, Environment: "staging"}); err == nil {
			t.Fatalf("expected L1 overlay + inherited storage to fail validation")
		}

		t.Setenv("WAYFOUNDRY_FOOBAR", "1")
		if _, err := config.Load(config.LoadOptions{RepoRoot: dir}); err == nil || !strings.Contains(err.Error(), "WAYFOUNDRY_FOOBAR") {
			t.Fatalf("expected unknown WAYFOUNDRY_FOOBAR rejection, got: %v", err)
		}
	})

	// P2-17: Unbounded cycle hint uses Go symbol (StepOne), not snake_case (step_one).
	t.Run("UnboundedCycleHintUsesGoSymbol", func(t *testing.T) {
		m := &manifest.ApplicationManifest{
			SchemaVersion:      "0.1.0-alpha",
			RuntimeSpecVersion: "0.1.0-alpha",
			CoreSpecVersion:    "1.0.0",
			CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
			ApplicationID:      "demo",
			Graphs: []manifest.GraphRecord{{
				GraphID:       "demo/task/cyc/v1",
				Category:      "task",
				MajorVersion:  1,
				EntryNode:     "demo/task/cyc/v1#step_one",
				TerminalNodes: []string{"demo/task/cyc/v1#done"},
				Nodes: []manifest.NodeRecord{
					{NodeID: "demo/task/cyc/v1#step_one", Kind: "deterministic"},
					{NodeID: "demo/task/cyc/v1#done", Kind: "finish"},
				},
				Edges: []manifest.EdgeRecord{
					{EdgeID: "e1", From: "demo/task/cyc/v1#step_one", To: "demo/task/cyc/v1#step_one", On: "succeeded"},
					{EdgeID: "e2", From: "demo/task/cyc/v1#step_one", To: "demo/task/cyc/v1#done", On: "failed"},
				},
			}},
		}
		issues := m.ValidateAll()
		foundHint := false
		for _, iss := range issues {
			if iss.RequirementID == "WF-FLOW-006" && strings.Contains(iss.Hint, "Header(StepOne)") {
				foundHint = true
			}
		}
		if !foundHint {
			t.Fatalf("expected WF-FLOW-006 hint with Header(StepOne), got: %+v", issues)
		}
	})

	// P2-13: Exported flow.NewSucceededBranchResult / flow.NewFailedBranchResult constructors.
	t.Run("BranchResultConstructors", func(t *testing.T) {
		type st struct{ Val int }
		b1 := flow.NewSucceededBranchResult(0, "left", st{Val: 42})
		b2 := flow.NewFailedBranchResult[st](1, "right", flow.BranchFailed, tool.NewFailure("DOWN", tool.FailureDependency, "down"))
		brs := flow.NewBranches(st{}, []flow.BranchResult[st]{b1, b2})
		if brs.Len() != 2 {
			t.Fatalf("expected 2 branches, got %d", brs.Len())
		}
		if v, ok := brs.At(0).State(); !ok || v.Val != 42 || brs.At(0).Err() != nil {
			t.Fatalf("unexpected branch 0: %+v", brs.At(0))
		}
		if brs.At(1).Status() != flow.BranchFailed || brs.At(1).Err() == nil {
			t.Fatalf("unexpected branch 1: %+v", brs.At(1))
		}
	})
}

type alphaSlowIn struct {
	Target string `json:"target"`
}
type alphaSlowOut struct {
	OK bool `json:"ok"`
}
type alphaSlowState struct {
	Target string `json:"target"`
	OK     bool   `json:"ok"`
}

var (
	alphaSlowToolRef  = generated.ToolReference[alphaSlowIn, alphaSlowOut]("demo/tool/slow/call/v1")
	alphaFlakyToolRef = generated.ToolReference[alphaSlowIn, alphaSlowOut]("demo/tool/flaky/slow/v1")
)

func alphaCallSlowNode(ctx flow.NodeContext, s alphaSlowState) (alphaSlowState, error) {
	res := tool.Call(ctx, alphaSlowToolRef, alphaSlowIn{Target: s.Target})
	if res.Status() != tool.StatusOK {
		return s, flow.Fail(tool.NewFailure("CALL_TIMEOUT", tool.FailureTimeout, "tool timed out"))
	}
	s.OK = true
	return s, nil
}

func alphaCallFlakyNode(ctx flow.NodeContext, s alphaSlowState) (alphaSlowState, error) {
	res := tool.Call(ctx, alphaFlakyToolRef, alphaSlowIn{Target: s.Target})
	if res.Status() != tool.StatusOK {
		return s, res.Err()
	}
	s.OK = true
	return s, nil
}

func alphaFinishSlowNode(_ flow.NodeContext, s alphaSlowState) (alphaSlowOut, error) {
	return alphaSlowOut{OK: s.OK}, nil
}

type alphaApproveIO struct {
	X string `json:"x"`
}
type alphaApprovePreview struct {
	Note string `json:"note"`
}

func alphaApproveGate(_ flow.NodeContext, s alphaApproveIO) (flow.ApprovalRequest[alphaApprovePreview], error) {
	return flow.ApprovalRequest[alphaApprovePreview]{Summary: "review", Preview: alphaApprovePreview{Note: s.X}, ExpiresAfterMS: 600000}, nil
}

func alphaApproveFinish(_ flow.NodeContext, s alphaApproveIO) (alphaApproveIO, error) {
	return alphaApproveIO{X: s.X}, nil
}

type alphaParIn struct {
	Seed string `json:"seed"`
}
type alphaParState struct {
	Seed string `json:"seed"`
	A    string `json:"a"`
	B    string `json:"b"`
}
type alphaParOut struct {
	Joined string `json:"joined"`
}

func alphaParFork(_ flow.NodeContext, s alphaParState) (alphaParState, error) { return s, nil }
func alphaParBranchA(_ flow.NodeContext, s alphaParState) (alphaParState, error) {
	s.A = s.Seed + "-A"
	return s, nil
}
func alphaParBranchB(_ flow.NodeContext, s alphaParState) (alphaParState, error) {
	s.B = s.Seed + "-B"
	return s, nil
}
func alphaParJoin(_ flow.NodeContext, br flow.Branches[alphaParState]) (alphaParState, error) {
	s := br.Base()
	for i := 0; i < br.Len(); i++ {
		if bs, ok := br.At(i).State(); ok {
			if bs.A != "" {
				s.A = bs.A
			}
			if bs.B != "" {
				s.B = bs.B
			}
		}
	}
	return s, nil
}
func alphaParFinish(_ flow.NodeContext, s alphaParState) (alphaParOut, error) {
	return alphaParOut{Joined: s.A + "|" + s.B}, nil
}

// Covers P1-9 (adapter timeout), P1-10 (wall-clock retry cleanup), P1-13 (parallel causation), P2-6 (waiting_approval node), P2-7 (recovery bloat + approval pre-check), P2-12 (join node.ready), P2-14a (projection budgets/retry_count).
func TestAlphaAudit_RuntimeTimeoutCausationAndProjection(t *testing.T) {
	// P1-9: adapters.<ns>/<name>/v<N>.timeout bounds tool.Context deadline.
	t.Run("AdapterTimeoutEnforcedOnToolContext", func(t *testing.T) {
		toolID := "demo/tool/slow/call/v1"
		gid := "demo/task/run-slow/v1"
		timedOut := false
		slowTool := tool.Read[alphaSlowIn, alphaSlowOut](
			func(ctx tool.Context, in alphaSlowIn) tool.Outcome[alphaSlowOut] {
				select {
				case <-ctx.Cancellation().Done():
					timedOut = true
					return tool.Fail[alphaSlowOut](tool.NewFailure("ADAPTER_TIMEOUT", tool.FailureTimeout, ctx.Cancellation().Err().Error()))
				case <-time.After(2 * time.Second):
					return tool.OK(alphaSlowOut{OK: true})
				}
			},
			tool.Scope("slow:{target}"),
		)
		gDef := flow.Task[alphaSlowIn, alphaSlowState, alphaSlowOut](flow.Uses(alphaSlowToolRef), flow.Chain(alphaCallSlowNode, flow.Finish(alphaFinishSlowNode)))
		reg, _ := generated.NewRegistry(
			generated.BindTool(alphaSlowToolRef, slowTool, nil),
			generated.BindGraph(generated.GraphReference[alphaSlowIn, alphaSlowOut](gid), gDef),
		)
		m := makeManifest("demo", "L1", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#alpha_call_slow_node",
			TerminalNodes:  []string{gid + "#alpha_finish_slow_node"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			DeclaredTools:  []string{toolID},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#alpha_call_slow_node", Kind: "tool", UsesTool: toolID},
				{NodeID: gid + "#alpha_finish_slow_node", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#alpha_call_slow_node", To: gid + "#alpha_finish_slow_node", On: "succeeded"}},
		}}, []manifest.ToolRecord{{
			ToolID:         toolID,
			Effects:        []string{"read"},
			RetryPolicy:    "safe_retry",
			ResourceScopes: []string{"slow:{target}"},
		}})
		cfg := config.DefaultL1("demo")
		cfg.Application.Adapters = map[string]config.AdapterConfig{
			"slow/call/v1": {Timeout: "80ms"},
		}
		rt, err := runtime.Open(runtime.OpenOptions{
			Config: cfg, Manifest: m, Registry: reg, AcknowledgeL1DataLoss: true,
			RetrySleepFn: func(context.Context, time.Duration) error { return nil },
		})
		if err != nil {
			t.Fatalf("runtime.Open: %v", err)
		}
		defer func() { _ = rt.Shutdown(context.Background()) }()
		start := time.Now()
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(`{"target":"api"}`),
			Principal: runtime.Principal{PrincipalID: "u1", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			Wait:      true,
		})
		elapsed := time.Since(start)
		if err != nil && resp.RunID == "" {
			t.Fatalf("StartRun error: %v", err)
		}
		if !timedOut {
			t.Fatalf("expected tool.Context to time out under adapters.slow/call/v1.timeout=80ms (elapsed=%v)", elapsed)
		}
		if elapsed > 1500*time.Millisecond {
			t.Fatalf("expected fast adapter timeout, took %v", elapsed)
		}
	})

	// P1-10: Wall-clock timeout during retryable tool call emits NO spurious node.retry_scheduled,
	// DOES emit effect.completed, and transitions operation out of "started".
	t.Run("WallClockExpiryCleansUpOperationAndSkipsSpuriousRetry", func(t *testing.T) {
		toolID := "demo/tool/flaky/slow/v1"
		gid := "demo/task/tight-wall/v1"
		flakyTool := tool.Read[alphaSlowIn, alphaSlowOut](
			func(ctx tool.Context, in alphaSlowIn) tool.Outcome[alphaSlowOut] {
				<-ctx.Cancellation().Done()
				return tool.Fail[alphaSlowOut](tool.NewFailure("UPSTREAM_TIMEOUT", tool.FailureTimeout, "slow", tool.Retryable(true)))
			},
			tool.Scope("flaky:{target}"),
		)
		gDef := flow.Task[alphaSlowIn, alphaSlowState, alphaSlowOut](flow.Uses(alphaFlakyToolRef), flow.Chain(alphaCallFlakyNode, flow.Finish(alphaFinishSlowNode)))
		reg, _ := generated.NewRegistry(
			generated.BindTool(alphaFlakyToolRef, flakyTool, nil),
			generated.BindGraph(generated.GraphReference[alphaSlowIn, alphaSlowOut](gid), gDef),
		)
		m := makeManifest("demo", "L1", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#alpha_call_flaky_node",
			TerminalNodes:  []string{gid + "#alpha_finish_slow_node"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			DeclaredTools:  []string{toolID},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#alpha_call_flaky_node", Kind: "tool", UsesTool: toolID},
				{NodeID: gid + "#alpha_finish_slow_node", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#alpha_call_flaky_node", To: gid + "#alpha_finish_slow_node", On: "succeeded"}},
		}}, []manifest.ToolRecord{{
			ToolID:         toolID,
			Effects:        []string{"read"},
			RetryPolicy:    "safe_retry",
			ResourceScopes: []string{"flaky:{target}"},
		}})
		m.Graphs[0].Limits.WallClockMS = 120
		if dig, derr := m.ComputeDefinitionDigest(); derr == nil {
			m.DefinitionDigest = dig
		}
		cfg := config.DefaultL1("demo")
		cfg.Limits.WallClockMS = 120
		rt, err := runtime.Open(runtime.OpenOptions{
			Config: cfg, Manifest: m, Registry: reg, AcknowledgeL1DataLoss: true,
			RetrySleepFn: func(context.Context, time.Duration) error { return nil },
		})
		if err != nil {
			t.Fatalf("runtime.Open: %v", err)
		}
		defer func() { _ = rt.Shutdown(context.Background()) }()
		resp, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(`{"target":"slow"}`),
			Principal: runtime.Principal{PrincipalID: "u1", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			Wait:      true,
		})
		evs, err := rt.StreamEvents(resp.RunID, 0)
		if err != nil {
			t.Fatalf("StreamEvents: %v", err)
		}
		hasRetryScheduled := false
		hasEffectCompleted := false
		for _, ev := range evs {
			if ev.Type == "node.retry_scheduled" {
				hasRetryScheduled = true
			}
			if ev.Type == "effect.completed" {
				hasEffectCompleted = true
			}
		}
		if hasRetryScheduled {
			t.Fatalf("expected NO spurious node.retry_scheduled after wall-clock expiry")
		}
		if !hasEffectCompleted {
			t.Fatalf("expected effect.completed to be emitted on wall-clock timeout")
		}
	})

	// P2-6 & P2-14a: Waiting approval node reports status="waiting_approval" and RunProjection includes budgets.
	t.Run("WaitingApprovalProjectionAndBudgets", func(t *testing.T) {
		gid := "demo/task/app-proj/v1"
		gDef := flow.Task[alphaApproveIO, alphaApproveIO, alphaApproveIO](flow.Chain(flow.Approve(alphaApproveGate), flow.Finish(alphaApproveFinish)))
		reg, _ := generated.NewRegistry(generated.BindGraph(generated.GraphReference[alphaApproveIO, alphaApproveIO](gid), gDef))
		m := makeManifest("demo", "L1", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#alpha_approve_gate",
			TerminalNodes:  []string{gid + "#alpha_approve_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "x", StateField: "x"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#alpha_approve_gate", Kind: "approval"},
				{NodeID: gid + "#alpha_approve_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#alpha_approve_gate", To: gid + "#alpha_approve_finish", On: "succeeded"}},
		}}, nil)
		rt, err := runtime.Open(runtime.OpenOptions{
			Config: config.DefaultL1("demo"), Manifest: m, Registry: reg, AcknowledgeL1DataLoss: true,
		})
		if err != nil {
			t.Fatalf("runtime.Open: %v", err)
		}
		defer func() { _ = rt.Shutdown(context.Background()) }()
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(`{"x":"ok"}`),
			Principal: runtime.Principal{PrincipalID: "u1", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			Wait:      true,
		})
		if err != nil {
			t.Fatalf("StartRun: %v", err)
		}
		proj, err := rt.InspectRun(resp.RunID)
		if err != nil {
			t.Fatalf("InspectRun: %v", err)
		}
		if proj.Budgets == nil || proj.Budgets.TransitionsUsed < 1 {
			t.Fatalf("expected non-nil Budgets in RunProjection, got %+v", proj.Budgets)
		}
		if len(proj.NodeVisits) == 0 || proj.NodeVisits[0].Status != "waiting_approval" {
			t.Fatalf("expected waiting_approval on paused approval node, got %+v", proj.NodeVisits)
		}
		if len(proj.GraphInstances) == 0 || proj.GraphInstances[0].Status != "waiting_approval" {
			t.Fatalf("expected waiting_approval on paused graph instance, got %+v", proj.GraphInstances)
		}
		// Verify DOT renderer shows waiting_approval and single \n.
		dot, err := visual.RenderDOT(m, gid, proj)
		if err != nil {
			t.Fatalf("RenderDOT: %v", err)
		}
		if !strings.Contains(dot, "status=waiting_approval") || strings.Contains(dot, `\\n`) {
			t.Fatalf("unexpected DOT output:\n%s", dot)
		}
		// Verify schema.ValidateZeroValue works on required string with minLength vs empty slice.
		if err := schema.ValidateZeroValue(map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "$.tags"); err != nil {
			t.Fatalf("expected empty array to be zero-valid, got: %v", err)
		}
		if err := schema.ValidateZeroValue(map[string]any{"type": "string", "minLength": 1}, "$.req"); err == nil {
			t.Fatalf("expected minLength=1 string to fail zero-value validation")
		}
	})

	// P1-13 & P2-12: Parallel branch events preserve causal parent and Join emits node.ready before node.started.
	t.Run("ParallelCausationAndJoinNodeReady", func(t *testing.T) {
		gid := "demo/task/par-cause/v1"
		joinNode := flow.Join(alphaParJoin)
		gDef := flow.Task[alphaParIn, alphaParState, alphaParOut](
			flow.Parallel("pg1", alphaParFork, alphaParBranchA, alphaParBranchB).Join(joinNode),
			flow.Chain(joinNode, flow.Finish(alphaParFinish)),
		)
		reg, _ := generated.NewRegistry(generated.BindGraph(generated.GraphReference[alphaParIn, alphaParOut](gid), gDef))
		m := makeManifest("demo", "L1", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#alpha_par_fork",
			TerminalNodes:  []string{gid + "#alpha_par_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "seed", StateField: "seed"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#alpha_par_fork", Kind: "deterministic"},
				{NodeID: gid + "#alpha_par_branch_a", Kind: "deterministic"},
				{NodeID: gid + "#alpha_par_branch_b", Kind: "deterministic"},
				{NodeID: gid + "#alpha_par_join", Kind: "join"},
				{NodeID: gid + "#alpha_par_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: "e1", From: gid + "#alpha_par_fork", To: gid + "#alpha_par_branch_a", On: "succeeded"},
				{EdgeID: "e2", From: gid + "#alpha_par_fork", To: gid + "#alpha_par_branch_b", On: "succeeded"},
				{EdgeID: "e3", From: gid + "#alpha_par_branch_a", To: gid + "#alpha_par_join", On: "succeeded"},
				{EdgeID: "e4", From: gid + "#alpha_par_branch_b", To: gid + "#alpha_par_join", On: "succeeded"},
				{EdgeID: "e5", From: gid + "#alpha_par_join", To: gid + "#alpha_par_finish", On: "succeeded"},
			},
			ParallelGroups: []manifest.ParallelGroupRecord{{
				GroupID:          "pg1",
				ForkNode:         gid + "#alpha_par_fork",
				BranchEntryNodes: []string{gid + "#alpha_par_branch_a", gid + "#alpha_par_branch_b"},
				JoinNode:         gid + "#alpha_par_join",
				EffectMode:       "isolated",
			}},
		}}, nil)
		rt, err := runtime.Open(runtime.OpenOptions{
			Config: config.DefaultL1("demo"), Manifest: m, Registry: reg, AcknowledgeL1DataLoss: true,
		})
		if err != nil {
			t.Fatalf("runtime.Open: %v", err)
		}
		defer func() { _ = rt.Shutdown(context.Background()) }()
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(`{"seed":"x"}`),
			Principal: runtime.Principal{PrincipalID: "u1", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			Wait:      true,
		})
		if err != nil {
			t.Fatalf("StartRun: %v", err)
		}
		evs, err := rt.StreamEvents(resp.RunID, 0)
		if err != nil {
			t.Fatalf("StreamEvents: %v", err)
		}
		byID := make(map[string]int, len(evs))
		joinReadyIdx, joinStartedIdx := -1, -1
		for idx, ev := range evs {
			byID[ev.EventID] = idx
			if ev.Execution.NodeID == gid+"#alpha_par_join" {
				if ev.Type == "node.ready" {
					joinReadyIdx = idx
				}
				if ev.Type == "node.started" {
					joinStartedIdx = idx
				}
			}
			// P1-13: Every node.started/node.completed must point to a causal parent for the same node_attempt_id.
			if ev.Type == "node.started" || ev.Type == "node.completed" {
				if ev.CausationEventID == nil || *ev.CausationEventID == "" {
					t.Fatalf("event %s (seq %d) missing causation_event_id", ev.Type, ev.Sequence)
				}
				parentIdx, ok := byID[*ev.CausationEventID]
				if !ok {
					t.Fatalf("event %s (seq %d) references unknown causation_event_id %s", ev.Type, ev.Sequence, *ev.CausationEventID)
				}
				parent := evs[parentIdx]
				if parent.Execution.NodeAttemptID != ev.Execution.NodeAttemptID {
					t.Fatalf("cross-branch causation leak on %s (node=%s attempt=%s): parent was %s (node=%s attempt=%s)",
						ev.Type, ev.Execution.NodeID, ev.Execution.NodeAttemptID,
						parent.Type, parent.Execution.NodeID, parent.Execution.NodeAttemptID)
				}
			}
		}
		if joinReadyIdx < 0 || joinStartedIdx < 0 || joinReadyIdx >= joinStartedIdx {
			t.Fatalf("expected join node.ready (%d) before node.started (%d)", joinReadyIdx, joinStartedIdx)
		}
	})

	// P2-7a & P2-7b: L2 RecoverAll does not bloat settled waiting_approval runs,
	// and DecideApproval(ResumeNow: true) pre-checks definition_digest before recording decision.
	t.Run("RecoveryNoBloatAndApprovalResumePreChecksDigest", func(t *testing.T) {
		gid := "demo/task/app-l2/v1"
		gDef := flow.Task[alphaApproveIO, alphaApproveIO, alphaApproveIO](flow.Chain(flow.Approve(alphaApproveGate), flow.Finish(alphaApproveFinish)))
		reg, _ := generated.NewRegistry(generated.BindGraph(generated.GraphReference[alphaApproveIO, alphaApproveIO](gid), gDef))
		m := makeManifest("demo", "L2", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#alpha_approve_gate",
			TerminalNodes:  []string{gid + "#alpha_approve_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "x", StateField: "x"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#alpha_approve_gate", Kind: "approval"},
				{NodeID: gid + "#alpha_approve_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#alpha_approve_gate", To: gid + "#alpha_approve_finish", On: "succeeded"}},
		}}, nil)

		dir := t.TempDir()
		cfg := config.DefaultL1("demo")
		cfg.Durability = "L2"
		cfg.Application.Durability = "L2"
		cfg.Storage = &config.StorageConfig{
			Metadata:  config.MetadataStorageConfig{Kind: "sqlite", Path: "runtime.db"},
			Artifacts: config.ArtifactsStorageConfig{Kind: "filesystem", Root: "artifacts"},
		}
		cfg.Application.Storage = cfg.Storage
		rt1, err := runtime.Open(runtime.OpenOptions{RepoRoot: dir, Config: cfg, Manifest: m, Registry: reg})
		if err != nil {
			t.Fatalf("runtime.Open 1: %v", err)
		}
		resp, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:   gid,
			InputJSON: []byte(`{"x":"ok"}`),
			Principal: runtime.Principal{PrincipalID: "u1", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			Wait:      true,
		})
		if err != nil {
			t.Fatalf("StartRun: %v", err)
		}
		evsBefore, err := rt1.StreamEvents(resp.RunID, 0)
		if err != nil {
			t.Fatalf("StreamEvents before: %v", err)
		}
		_ = rt1.Shutdown(context.Background())

		// Re-open L2 runtime twice: parked waiting_approval run should NOT accumulate recovery.* bloat.
		for i := 0; i < 2; i++ {
			rtReopen, err := runtime.Open(runtime.OpenOptions{RepoRoot: dir, Config: cfg, Manifest: m, Registry: reg})
			if err != nil {
				t.Fatalf("runtime.Open reopen %d: %v", i, err)
			}
			_ = rtReopen.Shutdown(context.Background())
		}
		rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: dir, Config: cfg, Manifest: m, Registry: reg})
		if err != nil {
			t.Fatalf("runtime.Open 2: %v", err)
		}
		evsAfter, err := rt2.StreamEvents(resp.RunID, 0)
		if err != nil {
			t.Fatalf("StreamEvents after: %v", err)
		}
		if len(evsAfter) != len(evsBefore) {
			t.Fatalf("expected no recovery event bloat on parked waiting_approval run: before=%d after=%d", len(evsBefore), len(evsAfter))
		}
		apps, err := rt2.ListReadyApprovals(resp.RunID)
		if err != nil || len(apps) != 1 {
			t.Fatalf("expected 1 pending approval, got %v (err=%v)", apps, err)
		}
		_ = rt2.Shutdown(context.Background())

		// P2-7b: Mutate manifest definition_digest (recomputed cleanly) and call DecideApproval(ResumeNow: true).
		mChanged := *m
		mChanged.Graphs = append([]manifest.GraphRecord(nil), m.Graphs...)
		mChanged.Graphs[0].Limits.Transitions = 999
		mChanged.DefinitionDigest, _ = mChanged.ComputeDefinitionDigest()

		rt3, err := runtime.Open(runtime.OpenOptions{RepoRoot: dir, Config: cfg, Manifest: &mChanged, Registry: reg})
		if err != nil {
			t.Fatalf("runtime.Open 3: %v", err)
		}
		defer func() { _ = rt3.Shutdown(context.Background()) }()
		_, err = rt3.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
			ApprovalID:     apps[0].ApprovalID,
			Approve:        true,
			BindingDigest:  apps[0].BindingDigest,
			IdempotencyKey: "decide-key-1",
			Reason:         "go",
			Principal:      runtime.Principal{PrincipalID: "approver", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "high"},
			ResumeNow:      true,
		})
		if err == nil || !strings.Contains(err.Error(), "incompatible") {
			t.Fatalf("expected incompatible_definition error on DecideApproval(ResumeNow:true), got: %v", err)
		}
		// Approval must STILL be pending (not mutated to approved before rejecting resume).
		appsAfter, err := rt3.ListReadyApprovals(resp.RunID)
		if err != nil || len(appsAfter) != 1 || appsAfter[0].Status != "pending" {
			t.Fatalf("expected approval to remain pending after incompatible ResumeNow, got %+v (err=%v)", appsAfter, err)
		}
	})
}
