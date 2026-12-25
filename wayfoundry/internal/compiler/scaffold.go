package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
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
	if len(appID) > 63 {
		return nil, fmt.Errorf("WF-NAME-001: application_id %q exceeds maximum length 63", appID)
	}
	if modulePath == "" {
		modulePath = "example.com/" + appID
	}
	if err := module.CheckPath(modulePath); err != nil {
		return nil, fmt.Errorf("WF-GO-001: invalid Go module path %q: %w", modulePath, err)
	}
	// Refuse scaffolding a different application_id into an existing WayFoundry repository.
	existingCfgPath := filepath.Join(targetDir, "config", "application.yaml")
	if raw, err := os.ReadFile(existingCfgPath); err == nil {
		var existingApp config.ApplicationConfig
		if derr := config.DecodeStrictYAML(raw, &existingApp); derr == nil && existingApp.ApplicationID != "" && existingApp.ApplicationID != appID {
			return nil, fmt.Errorf("WF-GENERATOR-012: target directory %q already contains WayFoundry application %q (cannot scaffold %q into an existing project)", targetDir, existingApp.ApplicationID, appID)
		}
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

import (
	"fmt"

	// Anchor wayfoundry/runtime in go.mod/go.sum so "wayfoundry run" and custom
	// application binaries resolve runtime dependencies cleanly after "go mod tidy".
	_ "%s/runtime"
)

func main() {
	fmt.Println("Wayfoundry application %s ready")
}
`, wayfoundryModPath, appID),
	}

	plan := &ScaffoldPlan{
		SchemaVersion: wayfoundry.SpecVersion,
		Command:       "new",
		Pretend:       pretend,
	}
	keys := make([]string, 0, len(files))
	for rel := range files {
		keys = append(keys, rel)
	}
	sort.Strings(keys)
	for _, rel := range keys {
		content := files[rel]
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
		return nil, fmt.Errorf("WF-GENERATOR-013: invalid --effect %q (expected one of: pure, read, write, communicate, destroy)", effect)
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

// validateDestroyRelDir verifies that defRelDir is a safe, relative definition
// directory strictly inside app/{orchestrators,tasks,contexts,tools,targets}/.
func validateDestroyRelDir(defRelDir string) (string, error) {
	trimmed := strings.TrimSpace(defRelDir)
	if trimmed == "" {
		return "", fmt.Errorf("WF-GENERATOR-016: definition directory path must not be empty")
	}
	slash := strings.TrimRight(strings.ReplaceAll(trimmed, "\\", "/"), "/")
	if err := config.ValidateRelativePath(slash); err != nil {
		return "", fmt.Errorf("WF-GENERATOR-016: invalid definition path %q: %w", defRelDir, err)
	}
	parts := strings.Split(slash, "/")
	if len(parts) < 3 || parts[0] != "app" {
		return "", fmt.Errorf("WF-GENERATOR-016: definition path %q must be a definition directory under app/{orchestrators,tasks,contexts,tools,targets}", defRelDir)
	}
	validVersion := func(seg string) bool {
		if len(seg) < 2 || seg[0] != 'v' {
			return false
		}
		for i := 1; i < len(seg); i++ {
			if seg[i] < '0' || seg[i] > '9' {
				return false
			}
		}
		return seg[1] != '0'
	}
	switch parts[1] {
	case "orchestrators", "tasks", "contexts":
		if len(parts) != 4 || validateSegmentName(parts[2]) != nil || !validVersion(parts[3]) {
			return "", fmt.Errorf("WF-GENERATOR-016: definition path %q must match app/%s/<name>/v<major>", defRelDir, parts[1])
		}
	case "tools":
		if len(parts) != 5 || validateSegmentName(parts[2]) != nil || validateSegmentName(parts[3]) != nil || !validVersion(parts[4]) {
			return "", fmt.Errorf("WF-GENERATOR-016: definition path %q must match app/tools/<namespace>/<name>/v<major>", defRelDir)
		}
	case "targets":
		if len(parts) != 3 || validateSegmentName(parts[2]) != nil {
			return "", fmt.Errorf("WF-GENERATOR-016: definition path %q must match app/targets/<name>", defRelDir)
		}
	default:
		return "", fmt.Errorf("WF-GENERATOR-016: definition path %q must be under app/{orchestrators,tasks,contexts,tools,targets}", defRelDir)
	}
	return slash, nil
}

// DestroyDefinition plans or quarantines a definition directory reversibly (WF-GENERATOR-016..018).
func DestroyDefinition(repoRoot, defRelDir string, pretend, yes bool) (*ScaffoldPlan, error) {
	normRel, err := validateDestroyRelDir(defRelDir)
	if err != nil {
		return nil, err
	}
	absRepo, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, err
	}
	absRepoReal := absRepo
	if resolved, rerr := filepath.EvalSymlinks(absRepo); rerr == nil {
		absRepoReal = resolved
	}
	absTarget := filepath.Join(absRepo, filepath.FromSlash(normRel))
	info, err := os.Stat(absTarget)
	if err != nil {
		return nil, fmt.Errorf("definition directory %s does not exist", normRel)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("WF-GENERATOR-016: %s is not a directory", normRel)
	}
	if resolvedTarget, rerr := filepath.EvalSymlinks(absTarget); rerr == nil {
		relCheck, relErr := filepath.Rel(absRepoReal, resolvedTarget)
		if relErr != nil || relCheck == "." || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("WF-GENERATOR-016: definition directory %s escapes repository root", defRelDir)
		}
	}

	plan := &ScaffoldPlan{
		SchemaVersion: wayfoundry.SpecVersion,
		Command:       "destroy",
		Pretend:       pretend,
	}
	quarantineRoot := filepath.Join(absRepo, "var", "wayfoundry", "_quarantine")
	quarantineDir := filepath.Join(quarantineRoot, filepath.FromSlash(normRel))
	if relQ, qerr := filepath.Rel(quarantineRoot, quarantineDir); qerr != nil || relQ == "." || relQ == ".." || strings.HasPrefix(relQ, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("WF-GENERATOR-016: quarantine path escapes quarantine root")
	}
	plan.Actions = append(plan.Actions, PlanAction{
		Action: "quarantine",
		Path:   normRel,
		Reason: "recoverable quarantine under var/wayfoundry/_quarantine",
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
	keys := make([]string, 0, len(files))
	for rel := range files {
		keys = append(keys, rel)
	}
	sort.Strings(keys)
	for _, rel := range keys {
		content := files[rel]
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
