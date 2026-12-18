package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
)

// PlanAction describes one planned filesystem action for --pretend or execution (WF-GENERATOR-009).
type PlanAction struct {
	Action string `json:"action"` // "create" | "overwrite" | "quarantine" | "retain"
	Path   string `json:"path"`
	Reason string `json:"reason,omitempty"`
}

// ScaffoldPlan holds the deterministic plan emitted by new/generate/destroy.
type ScaffoldPlan struct {
	SchemaVersion string       `json:"schema_version"`
	Command       string       `json:"command"`
	Pretend       bool         `json:"pretend"`
	Actions       []PlanAction `json:"actions"`
}

// ScaffoldNewApp plans or creates a new Wayfoundry application skeleton (WF-GENERATOR-009..012).
func ScaffoldNewApp(appID, targetDir, modulePath string, pretend bool) (*ScaffoldPlan, error) {
	return ScaffoldNewAppWithVersion(appID, targetDir, modulePath, "v0.0.0", pretend)
}

// ScaffoldNewAppWithVersion plans or creates a new Wayfoundry application skeleton,
// pinning the generated go.mod dependency on wayfoundry to wfVersion when it is a
// valid SemVer version (falling back to "v0.0.0" for local dev builds).
func ScaffoldNewAppWithVersion(appID, targetDir, modulePath, wfVersion string, pretend bool) (*ScaffoldPlan, error) {
	if err := validateSegmentName(appID); err != nil {
		return nil, fmt.Errorf("WF-NAME-001: %w", err)
	}
	if modulePath == "" {
		modulePath = appID
	}
	modVer := "v0.0.0"
	if semver.IsValid(wfVersion) {
		modVer = wfVersion
	}
	files := map[string]string{
		"go.mod": fmt.Sprintf("module %s\n\ngo 1.26.0\n\nrequire %s %s\n", modulePath, wayfoundryModPath, modVer),
		"config/application.yaml": fmt.Sprintf(
			"schema_version: %q\napplication_id: %s\nruntime_spec_version: %q\ndurability: L2\n",
			wayfoundry.SpecVersion, appID, wayfoundry.SpecVersion,
		),
		"cmd/" + appID + "/main.go": fmt.Sprintf(`package main

import "fmt"

func main() {
	fmt.Println("Wayfoundry application %s ready")
}
`, appID),
	}

	plan := &ScaffoldPlan{
		SchemaVersion: wayfoundry.SpecVersion,
		Command:       "new",
		Pretend:       pretend,
	}
	for rel, content := range files {
		abs := filepath.Join(targetDir, filepath.FromSlash(rel))
		action := "create"
		if _, err := os.Stat(abs); err == nil {
			action = "retain"
		}
		plan.Actions = append(plan.Actions, PlanAction{Action: action, Path: rel})
		if !pretend && action == "create" {
			if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
				return nil, err
			}
		}
	}
	return plan, nil
}

// ScaffoldGraph plans or generates a conventional graph directory (WF-GENERATOR-009..012).
func ScaffoldGraph(repoRoot, category, name string, major int, pretend, force bool) (*ScaffoldPlan, error) {
	if err := validateSegmentName(name); err != nil {
		return nil, fmt.Errorf("WF-NAME-002: %w", err)
	}
	if major < 1 || major > 65535 {
		return nil, fmt.Errorf("WF-NAME-003: major must be 1..65535")
	}
	var catDir, ctor string
	switch category {
	case "orchestrator":
		catDir, ctor = "orchestrators", "Orchestrator"
	case "task":
		catDir, ctor = "tasks", "Task"
	case "context":
		catDir, ctor = "contexts", "ContextGraph"
	default:
		return nil, fmt.Errorf("WF-GRAPH-004: invalid category %q (must be orchestrator, task, or context)", category)
	}

	pkgName := strings.ReplaceAll(name, "_", "")
	relDir := fmt.Sprintf("app/%s/%s/v%d", catDir, name, major)

	files := map[string]string{
		relDir + "/graph.go": fmt.Sprintf(`package %s

import "%s/flow"

// %s runs one bounded step and projects a typed result.
var Graph = flow.%s[Input, State, Output](
	flow.Chain(Prepare, flow.Finish(Present)),
)
`, pkgName, wayfoundryModPath, snakeToCamel(name), ctor),

		relDir + "/contract.go": fmt.Sprintf(`package %s

type Input struct {
	Message string `+"`json:\"message\" validate:\"required\"`"+`
}

type State struct {
	Input
	Result string `+"`json:\"result\"`"+`
}

type Output struct {
	Result string `+"`json:\"result\"`"+`
}
`, pkgName),

		relDir + "/nodes.go": fmt.Sprintf(`package %s

import "%s/flow"

// Prepare transforms validated input into next state.
func Prepare(_ flow.NodeContext, state State) (State, error) {
	state.Result = state.Message
	return state, nil
}

// Present projects state to public Output.
func Present(_ flow.NodeContext, state State) (Output, error) {
	return Output{Result: state.Result}, nil
}
`, pkgName, wayfoundryModPath),

		relDir + "/graph_test.go": fmt.Sprintf(`package %s

import "testing"

func TestPrepareAndPresent(t *testing.T) {
	st, err := Prepare(nil, State{Input: Input{Message: "hello"}})
	if err != nil {
		t.Fatalf("Prepare failed: %%v", err)
	}
	out, err := Present(nil, st)
	if err != nil {
		t.Fatalf("Present failed: %%v", err)
	}
	if out.Result != "hello" {
		t.Fatalf("expected hello, got %%q", out.Result)
	}
}
`, pkgName),
	}

	return applyScaffoldFiles(repoRoot, "generate graph", files, pretend, force)
}

// ScaffoldTool plans or generates a typed tool directory (WF-GENERATOR-013..015).
func ScaffoldTool(repoRoot, namespace, name, effect string, major int, pretend, force bool) (*ScaffoldPlan, error) {
	if err := validateSegmentName(namespace); err != nil {
		return nil, fmt.Errorf("WF-NAME-002: %w", err)
	}
	if err := validateSegmentName(name); err != nil {
		return nil, fmt.Errorf("WF-NAME-002: %w", err)
	}
	if major < 1 || major > 65535 {
		return nil, fmt.Errorf("WF-NAME-003: major must be 1..65535")
	}
	var ctor string
	switch effect {
	case "pure":
		ctor = "Pure"
	case "read":
		ctor = "Read"
	case "write":
		ctor = "Write"
	case "communicate":
		ctor = "Communicate"
	case "destroy":
		ctor = "Destroy"
	default:
		return nil, fmt.Errorf("WF-GENERATOR-013: invalid --effect %q", effect)
	}

	pkgName := strings.ReplaceAll(name, "_", "")
	relDir := fmt.Sprintf("app/tools/%s/%s/v%d", namespace, name, major)

	extraOpts := ""
	previewFn := ""
	if effect == "write" || effect == "communicate" || effect == "destroy" {
		extraOpts += "\n\ttool.NeverAutoRetry(),"
	}
	if effect == "destroy" || effect == "communicate" {
		extraOpts += "\n\ttool.Preview(BuildPreview),"
		previewFn = `
type PreviewSummary struct {
	Target string ` + "`json:\"target\" validate:\"required\"`" + `
}

// BuildPreview returns a bounded preview before approval.
func BuildPreview(_ tool.PreviewContext, in Input) (PreviewSummary, error) {
	return PreviewSummary{Target: in.Target}, nil
}
`
	}

	files := map[string]string{
		relDir + "/contract.go": fmt.Sprintf(`package %s

type Input struct {
	Target string `+"`json:\"target\" validate:\"required,resource_name\"`"+`
}

type Output struct {
	Result string `+"`json:\"result\"`"+`
}
`, pkgName),

		relDir + "/tool.go": fmt.Sprintf(`package %s

import "%s/tool"

// %s executes the %s tool operation.
var Tool = tool.%s[Input, Output](
	Run,
	tool.Scope("placeholder:{target}"),%s
)

// Run executes the tool handler.
func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	return tool.OK(Output{Result: in.Target})
}
%s`, pkgName, wayfoundryModPath, snakeToCamel(name), effect, ctor, extraOpts, previewFn),

		relDir + "/tool_test.go": fmt.Sprintf(`package %s

import (
	"testing"

	"%s/tool"
)

func TestRun(t *testing.T) {
	out := Run(nil, Input{Target: "example/item"})
	if out.Status() != tool.StatusOK {
		t.Fatalf("expected ok, got %%s", out.Status())
	}
}
`, pkgName, wayfoundryModPath),
	}

	return applyScaffoldFiles(repoRoot, "generate tool", files, pretend, force)
}

// ScaffoldTarget plans or generates a reusable external-system target profile under app/targets/<name>/target.go.
func ScaffoldTarget(repoRoot, name, consistency string, idempotency bool, pretend, force bool) (*ScaffoldPlan, error) {
	if err := validateSegmentName(name); err != nil {
		return nil, fmt.Errorf("WF-NAME-002: %w", err)
	}
	if consistency == "" {
		consistency = "strong"
	}
	var opts []string
	needsTime := false
	switch consistency {
	case "strong":
		opts = append(opts, "\ttool.StrongConsistency(),")
	case "eventual":
		needsTime = true
		opts = append(opts, "\ttool.EventualConsistency(15*time.Second, tool.MaxProbes(3)),")
	default:
		return nil, fmt.Errorf("WF-TOOL-012: invalid --consistency %q (expected strong|eventual)", consistency)
	}
	if idempotency {
		needsTime = true
		opts = append(opts, "\ttool.SupportsIdempotencyKeys(tool.Retention(24*time.Hour)),")
	} else {
		opts = append(opts, "\ttool.NoIdempotencyKeys(),")
	}

	pkgName := strings.ReplaceAll(name, "_", "")
	relDir := fmt.Sprintf("app/targets/%s", name)
	imports := fmt.Sprintf("\"%s/tool\"", wayfoundryModPath)
	if needsTime {
		imports = fmt.Sprintf("\"time\"\n\n\t\"%s/tool\"", wayfoundryModPath)
	}

	files := map[string]string{
		relDir + "/target.go": fmt.Sprintf(`// Package %s describes the consistency and reliability capabilities
// of the %s external system.
package %s

import (
	%s
)

// Target declares shared external-system capabilities reused by %s tools.
var Target = tool.DefineTarget(
%s
)
`, pkgName, name, pkgName, imports, name, strings.Join(opts, "\n")),
	}
	return applyScaffoldFiles(repoRoot, "generate target", files, pretend, force)
}

// DestroyDefinition plans or quarantines a definition directory reversibly (WF-GENERATOR-016..018).
func DestroyDefinition(repoRoot, defRelDir string, pretend, yes bool) (*ScaffoldPlan, error) {
	absTarget := filepath.Join(repoRoot, filepath.FromSlash(defRelDir))
	if _, err := os.Stat(absTarget); err != nil {
		return nil, fmt.Errorf("definition directory %s does not exist", defRelDir)
	}
	plan := &ScaffoldPlan{
		SchemaVersion: wayfoundry.SpecVersion,
		Command:       "destroy",
		Pretend:       pretend,
	}
	quarantineDir := filepath.Join(repoRoot, "var", "wayfoundry", "quarantine", filepath.FromSlash(defRelDir))
	plan.Actions = append(plan.Actions, PlanAction{
		Action: "quarantine",
		Path:   defRelDir,
		Reason: "recoverable quarantine under var/wayfoundry/quarantine",
	})
	if pretend {
		return plan, nil
	}
	if !yes {
		return plan, fmt.Errorf("WF-CLI-003: destructive removal requires --yes confirmation")
	}
	if err := os.MkdirAll(filepath.Dir(quarantineDir), 0o755); err != nil {
		return nil, err
	}
	_ = os.RemoveAll(quarantineDir)
	if err := os.Rename(absTarget, quarantineDir); err != nil {
		return nil, err
	}
	return plan, nil
}

func applyScaffoldFiles(repoRoot, cmd string, files map[string]string, pretend, force bool) (*ScaffoldPlan, error) {
	plan := &ScaffoldPlan{
		SchemaVersion: wayfoundry.SpecVersion,
		Command:       cmd,
		Pretend:       pretend,
	}
	for rel, content := range files {
		abs := filepath.Join(repoRoot, filepath.FromSlash(rel))
		_, err := os.Stat(abs)
		exists := err == nil
		if exists && !force {
			plan.Actions = append(plan.Actions, PlanAction{
				Action: "retain",
				Path:   rel,
				Reason: "file exists (use --force to overwrite with backup)",
			})
			continue
		}
		action := "create"
		if exists {
			action = "overwrite"
		}
		plan.Actions = append(plan.Actions, PlanAction{Action: action, Path: rel})
		if !pretend {
			if exists {
				bak := abs + ".bak"
				if prev, rerr := os.ReadFile(abs); rerr == nil {
					_ = os.WriteFile(bak, prev, 0o644)
				}
			}
			if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
				return nil, err
			}
		}
	}
	return plan, nil
}
