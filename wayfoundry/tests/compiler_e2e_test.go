package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/prompt"
)

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func repoRootDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(wd)
}

func createGoldenSampleRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))

	writeTestFile(t, dir, "go.mod", "module example.com/sampleapp\n\ngo 1.26.0\n\nrequire github.com/dustinnoe/wayfoundry/wayfoundry v0.0.0\n\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")
	writeTestFile(t, dir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: acme
runtime_spec_version: "0.1.0-alpha"
durability: L2
`)
	writeTestFile(t, dir, "config/models.yaml", `schema_version: "0.1.0-alpha"
profiles:
  ranker:
    provider: local_llm
    model: local-model-v1
    parameters:
      temperature: 0
      max_output_tokens: 512
    timeout: 30s
    retry_ceiling: 2
    token_ceiling: 4096
    cost_ceiling_microunits: 10000
    response_contract: required
`)
	writeTestFile(t, dir, "config/policies.yaml", `schema_version: "0.1.0-alpha"
authorization:
  default: deny
  grants:
    - rule_id: allow_read
      principal_class: operator
      graphs:
        - acme/context/evidence-search/v1
      tools:
        - acme/tool/search/code/v1
      effects:
        - read
      scopes:
        - repository:acme/*
      environments:
        - development
      actions:
        - invoke
approval:
  default: required
  rules: []
`)
	// Conforming app/core package
	writeTestFile(t, dir, "app/core/scoring/scoring.go", `package scoring

func NormalizeQuery(q string) string {
	return q
}
`)
	// Read tool
	writeTestFile(t, dir, "app/tools/search/code/v1/contract.go", `package code

type Input struct {
	Repository string `+"`json:\"repository\" validate:\"required,resource_name\"`"+`
	Query      string `+"`json:\"query\" validate:\"required\"`"+`
}

type Output struct {
	Hits []string `+"`json:\"hits\" validate:\"max=32\"`"+`
}
`)
	writeTestFile(t, dir, "app/tools/search/code/v1/tool.go", `package code

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

type Adapter interface {
	Search(tool.Context, Input) (Output, *tool.AdapterError)
}

// Searches repository code safely.
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("repository:{repository}"),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	out, prob := tool.Adapter[Adapter](ctx).Search(ctx, in)
	if prob != nil {
		return tool.Fail[Output](prob.Failure())
	}
	return tool.OK(out)
}
`)
	writeTestFile(t, dir, "app/tools/search/code/v1/tool_test.go", `package code
import "testing"
func TestStub(t *testing.T) {}
`)

	// Context graph using tool + model + prompt template
	writeTestFile(t, dir, "app/contexts/evidence_search/v1/contract.go", `package evidencesearch

type Input struct {
	Repository string `+"`json:\"repository\" validate:\"required,resource_name\"`"+`
	Query      string `+"`json:\"query\" validate:\"required\"`"+`
}

type State struct {
	Input
	Hits   []string `+"`json:\"hits\"`"+`
	Ranked []string `+"`json:\"ranked\"`"+`
}

type Output struct {
	Ranked []string `+"`json:\"ranked\"`"+`
}
`)
	writeTestFile(t, dir, "app/contexts/evidence_search/v1/graph.go", `package evidencesearch

import (
	searchcode "example.com/sampleapp/internal/wayfoundrygen/bindings/tools/search/code/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Gathers and ranks code evidence.
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Uses(searchcode.V1),
	flow.Models("ranker"),
	flow.Chain(SearchCode, RankEvidence, flow.Finish(ProjectEvidence)),
)
`)
	writeTestFile(t, dir, "app/contexts/evidence_search/v1/nodes.go", `package evidencesearch

import (
	"example.com/sampleapp/app/core/scoring"
	searchcode "example.com/sampleapp/internal/wayfoundrygen/bindings/tools/search/code/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func SearchCode(ctx flow.NodeContext, state State) (State, error) {
	res := tool.Call(ctx, searchcode.V1, searchcode.Input{
		Repository: state.Repository,
		Query:      scoring.NormalizeQuery(state.Query),
	})
	if res.Status() != tool.StatusOK {
		return state, res.Err()
	}
	out, _ := res.Output()
	state.Hits = out.Hits
	return state, nil
}

type RankPrompt struct {
	Query string   `+"`json:\"query\" validate:\"required\"`"+`
	Hits  []string `+"`json:\"hits\" validate:\"max=32\"`"+`
}

type RankResponse struct {
	Ranked []string `+"`json:\"ranked\" validate:\"max=32\"`"+`
}

func RankEvidence(ctx flow.NodeContext, state State) (State, error) {
	resp, err := model.Structured[RankPrompt, RankResponse](ctx, "ranker", RankPrompt{
		Query: state.Query,
		Hits:  state.Hits,
	})
	if err != nil {
		return state, err
	}
	state.Ranked = resp.Ranked
	return state, nil
}

func ProjectEvidence(_ flow.NodeContext, state State) (Output, error) {
	return Output{Ranked: state.Ranked}, nil
}
`)
	writeTestFile(t, dir, "app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl", "Rank hits for query: {{ view.query }}\n")
	writeTestFile(t, dir, "app/contexts/evidence_search/v1/graph_test.go", `package evidencesearch
import "testing"
func TestStub(t *testing.T) {}
`)

	// Orchestrator calling ContextGraph
	writeTestFile(t, dir, "app/orchestrators/issue_triage/v1/contract.go", `package issuetriage

type Input struct {
	Repository string `+"`json:\"repository\" validate:\"required,resource_name\"`"+`
	Query      string `+"`json:\"query\" validate:\"required\"`"+`
}

type State struct {
	Input
	Ranked []string `+"`json:\"ranked\"`"+`
}

type Output struct {
	Ranked []string `+"`json:\"ranked\"`"+`
}
`)
	writeTestFile(t, dir, "app/orchestrators/issue_triage/v1/graph.go", `package issuetriage

import (
	evidencesearch "example.com/sampleapp/internal/wayfoundrygen/bindings/contexts/evidence_search/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Coordinates issue triage.
var Graph = flow.Orchestrator[Input, State, Output](
	flow.Chain(
		flow.Call(GatherEvidence, evidencesearch.V1).Reduce(MergeEvidence),
		flow.Finish(Summarize),
	),
)
`)
	writeTestFile(t, dir, "app/orchestrators/issue_triage/v1/nodes.go", `package issuetriage

import (
	evidencesearch "example.com/sampleapp/internal/wayfoundrygen/bindings/contexts/evidence_search/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

func GatherEvidence(st State) (evidencesearch.Input, error) {
	return evidencesearch.Input{Repository: st.Repository, Query: st.Query}, nil
}

func MergeEvidence(_ flow.NodeContext, st State, out evidencesearch.Output) (State, error) {
	st.Ranked = out.Ranked
	return st, nil
}

func Summarize(_ flow.NodeContext, st State) (Output, error) {
	return Output{Ranked: st.Ranked}, nil
}
`)
	writeTestFile(t, dir, "app/orchestrators/issue_triage/v1/graph_test.go", `package issuetriage
import "testing"
func TestStub(t *testing.T) {}
`)

	return dir
}

func TestCompiler_GoldenAppDeterminismAndCommentInvariance(t *testing.T) {
	dir := createGoldenSampleRepo(t)

	if err := compiler.BootstrapBindings(dir); err != nil {
		t.Fatalf("BootstrapBindings: %v", err)
	}
	unit1, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("Compile 1: %v", err)
	}
	if err := compiler.WriteGenerated(dir, unit1); err != nil {
		t.Fatalf("WriteGenerated: %v", err)
	}

	// Second independent compilation must produce byte-identical manifest and generated code (WF-CONFORMANCE-003)
	unit2, stale, err := compiler.Check(compiler.CompileOptions{RepoRoot: dir, Release: true})
	if err != nil {
		t.Fatalf("Check --release: %v", err)
	}
	if len(stale) > 0 {
		t.Fatalf("expected fresh generated files, got stale: %v", stale)
	}
	if unit1.Manifest.DefinitionDigest != unit2.Manifest.DefinitionDigest {
		t.Fatalf("definition_digest not deterministic: %s != %s", unit1.Manifest.DefinitionDigest, unit2.Manifest.DefinitionDigest)
	}
	if !bytes.Equal(unit1.GeneratedFiles["internal/wayfoundrygen/manifest.gen.json"], unit2.GeneratedFiles["internal/wayfoundrygen/manifest.gen.json"]) {
		t.Fatalf("manifest.gen.json not byte-identical across compilations")
	}

	// Verify editing a Go doc comment does NOT change definition_digest (WF-MANIFEST-029)
	origDigest := unit1.Manifest.DefinitionDigest
	gPath := filepath.Join(dir, "app/orchestrators/issue_triage/v1/graph.go")
	gBytes, _ := os.ReadFile(gPath)
	updated := strings.Replace(string(gBytes), "// Coordinates issue triage.", "// Updated human prose comment only.", 1)
	_ = os.WriteFile(gPath, []byte(updated), 0o644)

	unit3, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("Compile after comment edit: %v", err)
	}
	if unit3.Manifest.DefinitionDigest != origDigest {
		t.Fatalf("WF-MANIFEST-029 violation: doc comment edit changed definition_digest (%s -> %s)", origDigest, unit3.Manifest.DefinitionDigest)
	}
}

func TestCompiler_NegativeRules(t *testing.T) {
	// 1. Prompt variable referencing nonexistent view field (WF-FILE-018)
	t.Run("missing_prompt_variable", func(t *testing.T) {
		dir := createGoldenSampleRepo(t)
		_ = compiler.BootstrapBindings(dir)
		writeTestFile(t, dir, "app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl", "Missing: {{ view.does_not_exist }}\n")
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-FILE-018") {
			t.Fatalf("expected WF-FILE-018 error, got %v", err)
		}
	})

	// 2. Forbidden net/http import in graph package (WF-FILE-013)
	t.Run("forbidden_graph_import", func(t *testing.T) {
		dir := createGoldenSampleRepo(t)
		_ = compiler.BootstrapBindings(dir)
		writeTestFile(t, dir, "app/orchestrators/issue_triage/v1/extra.go", `package issuetriage
import _ "net/http"
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-FILE-013") {
			t.Fatalf("expected WF-FILE-013 error, got %v", err)
		}
	})

	// 3. Orchestrator declaring a tool (WF-CATEGORY-001)
	t.Run("orchestrator_declares_tool", func(t *testing.T) {
		dir := createGoldenSampleRepo(t)
		_ = compiler.BootstrapBindings(dir)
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
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-CATEGORY-001") {
			t.Fatalf("expected WF-CATEGORY-001 error, got %v", err)
		}
	})

	// 4. app/core importing flow (WF-CONVENTION-006)
	t.Run("core_imports_flow", func(t *testing.T) {
		dir := createGoldenSampleRepo(t)
		_ = compiler.BootstrapBindings(dir)
		writeTestFile(t, dir, "app/core/scoring/scoring.go", `package scoring
import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"
func NormalizeQuery(q string) string { _ = flow.Route("x"); return q }
`)
		_, err := compiler.Compile(compiler.CompileOptions{RepoRoot: dir})
		if err == nil || !strings.Contains(err.Error(), "WF-CONVENTION-006") {
			t.Fatalf("expected WF-CONVENTION-006 error, got %v", err)
		}
	})

	// 5. Strict YAML rejects duplicate keys and anchors (WF-CONFIG-003)
	t.Run("strict_yaml_rejects_dup_and_anchor", func(t *testing.T) {
		var app config.ApplicationConfig
		if err := config.DecodeStrictYAML([]byte("schema_version: \"0.1.0-alpha\"\nschema_version: \"0.1.0-alpha\"\n"), &app); err == nil {
			t.Fatalf("expected duplicate YAML key error")
		}
		if err := config.DecodeStrictYAML([]byte("a: &x 1\nb: *x\n"), &app); err == nil {
			t.Fatalf("expected YAML anchor/alias error")
		}
	})

	// 6. Prompt template language tests (#if bool, #if enum, #each, forbidden syntax)
	t.Run("prompt_template_features", func(t *testing.T) {
		src := `Title: {{ view.title }}
{{#if view.urgent}}URGENT{{else}}normal{{/if}}
{{#if view.level == "high"}}HIGH{{/if}}
{{#each view.items as it}}- {{ it.name }}
{{/each}}`
		tmpl, err := prompt.Parse([]byte(src))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		out, err := tmpl.Render(map[string]any{
			"title":  "Fix Bug",
			"urgent": true,
			"level":  "high",
			"items":  []any{map[string]any{"name": "one"}, map[string]any{"name": "two"}},
		})
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		if !strings.Contains(out, "Title: Fix Bug") || !strings.Contains(out, "URGENT") || !strings.Contains(out, "HIGH") || !strings.Contains(out, "- two") {
			t.Fatalf("unexpected rendered prompt:\n%s", out)
		}
		// Disallowed arbitrary function call expression
		if _, err := prompt.Parse([]byte(`{{ os.Getenv("HOME") }}`)); err == nil {
			t.Fatalf("expected error on forbidden function call in prompt")
		}
	})

	// 7. Scaffolder pretend + create + destroy
	t.Run("scaffolder_lifecycle", func(t *testing.T) {
		dir := t.TempDir()
		pNew, err := compiler.ScaffoldNewApp("my_app", dir, "example.com/myapp", false)
		if err != nil || len(pNew.Actions) < 3 {
			t.Fatalf("ScaffoldNewApp: %v %+v", err, pNew)
		}
		pGraph, err := compiler.ScaffoldGraph(dir, "task", "sync_data", 1, false, false)
		if err != nil || len(pGraph.Actions) != 4 {
			t.Fatalf("ScaffoldGraph: %v %+v", err, pGraph)
		}
		pTool, err := compiler.ScaffoldTool(dir, "github", "delete_repo", "destroy", 1, false, false)
		if err != nil || len(pTool.Actions) != 3 {
			t.Fatalf("ScaffoldTool destroy: %v %+v", err, pTool)
		}
		// Destroy without --yes must fail (WF-CLI-003)
		if _, err := compiler.DestroyDefinition(dir, "app/tasks/sync_data/v1", false, false); err == nil {
			t.Fatalf("expected error on destroy without --yes")
		}
		// Destroy with --pretend succeeds without removing
		if _, err := compiler.DestroyDefinition(dir, "app/tasks/sync_data/v1", true, false); err != nil {
			t.Fatalf("destroy --pretend failed: %v", err)
		}
		// Destroy with --yes quarantines cleanly
		if _, err := compiler.DestroyDefinition(dir, "app/tasks/sync_data/v1", false, true); err != nil {
			t.Fatalf("destroy --yes failed: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "var/wayfoundry/_quarantine/app/tasks/sync_data/v1")); err != nil {
			t.Fatalf("expected quarantined directory: %v", err)
		}
	})

	t.Run("scaffolder_semver_pinning", func(t *testing.T) {
		dirRel := t.TempDir()
		if _, err := compiler.ScaffoldNewAppWithVersion("alpha_app", dirRel, "example.com/alpha", "v0.1.0-alpha.1", false); err != nil {
			t.Fatalf("ScaffoldNewAppWithVersion release: %v", err)
		}
		gotRel, err := os.ReadFile(filepath.Join(dirRel, "go.mod"))
		if err != nil {
			t.Fatalf("read go.mod: %v", err)
		}
		if !strings.Contains(string(gotRel), "require github.com/dustinnoe/wayfoundry/wayfoundry v0.1.0-alpha.1") {
			t.Fatalf("expected SemVer pin in go.mod, got:\n%s", string(gotRel))
		}

		dirDev := t.TempDir()
		if _, err := compiler.ScaffoldNewAppWithVersion("dev_app", dirDev, "example.com/dev", "dev", false); err != nil {
			t.Fatalf("ScaffoldNewAppWithVersion dev: %v", err)
		}
		gotDev, err := os.ReadFile(filepath.Join(dirDev, "go.mod"))
		if err != nil {
			t.Fatalf("read dev go.mod: %v", err)
		}
		if !strings.Contains(string(gotDev), "require github.com/dustinnoe/wayfoundry/wayfoundry v0.0.0") {
			t.Fatalf("expected v0.0.0 fallback for dev build, got:\n%s", string(gotDev))
		}
	})
}
