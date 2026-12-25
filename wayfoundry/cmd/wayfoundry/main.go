// Command wayfoundry implements the Wayfoundry 0.1 CLI per WF-CLI-001..006.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"text/tabwriter"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/engine"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/visual"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/providers"
)

// Build metadata injected at release build time via -ldflags.
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

func init() {
	if bi, ok := debug.ReadBuildInfo(); ok {
		if Version == "dev" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			Version = bi.Main.Version
		}
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				if Commit == "none" && s.Value != "" {
					Commit = s.Value
				}
			case "vcs.time":
				if BuildDate == "unknown" && s.Value != "" {
					BuildDate = s.Value
				}
			}
		}
	}
}

// Exit codes per WF-CLI-002.
const (
	ExitSuccess       = 0
	ExitInternal      = 1
	ExitValidation    = 2
	ExitAuthorization = 3
	ExitCompatibility = 4
	ExitUnavailable   = 5
	ExitRunFailure    = 6
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printHelp(os.Stdout)
		return ExitSuccess
	}
	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "version", "--version", "-v":
		return cmdVersion(rest)
	case "new":
		return cmdNew(rest)
	case "generate":
		return cmdGenerate(rest)
	case "destroy":
		return cmdDestroy(rest)
	case "compile":
		return cmdCompile(rest)
	case "check":
		return cmdCheck(rest)
	case "manifest":
		return cmdManifest(rest)
	case "graph":
		return cmdGraph(rest)
	case "inspect":
		return cmdInspect(rest)
	case "export":
		return cmdExport(rest)
	case "events":
		return cmdEvents(rest)
	case "approvals":
		return cmdApprovals(rest)
	case "doctor":
		return cmdDoctor(rest)
	case "conformance":
		return cmdConformance(rest)
	case "run":
		return cmdRun(rest)
	case "runs":
		return cmdRuns(rest)
	case "cancel":
		return cmdCancel(rest)
	case "artifacts":
		return cmdArtifacts(rest)
	case "resume":
		return cmdResume(rest)
	case "worker":
		return cmdWorker(rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		printHelp(os.Stderr)
		return ExitValidation
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, `wayfoundry %s (%s)

Usage:
  wayfoundry <command> [flags]

Commands:
  new APP_ID PATH [--pretend] [--module PATH]
  generate graph CATEGORY NAME [--repo PATH] [--major N] [--pretend] [--force]
  generate tool NAMESPACE NAME --effect EFFECT [--repo PATH] [--major N] [--pretend] [--force]
  generate target NAME [--repo PATH] [--consistency strong|eventual] [--idempotency] [--pretend] [--force]
  destroy DEFINITION_DIR [--repo PATH] [--pretend] [--yes]
  compile [--repo PATH] [--environment ENV] [--build-id ID]
  check [--repo PATH] [--environment ENV] [--build-id ID] [--release]
  manifest [--repo PATH] [--environment ENV] [--format json]
  graph GRAPH_ID [--repo PATH] [--environment ENV] [--format json|dot|mermaid] [--run RUN_ID] [--allow-manifest-mismatch]
  run GRAPH_ID (--input FILE | --input-json JSON) [--repo PATH] [--environment ENV] [--principal ID] [--principal-class CLASS] [--wait] [--events] [--fixed-clock RFC3339] [--deterministic-ids] [--random-seed N] [--idempotency-key KEY] [--acknowledge-l1-data-loss]
  runs list [--repo PATH] [--environment ENV] [--status STATUS] [--active] [--graph GRAPH_ID] [--limit N] [--format json|table]
  cancel RUN_ID [--repo PATH] [--environment ENV] [--principal ID] [--principal-class CLASS] [--reason TEXT] [--idempotency-key KEY] [--fixed-clock RFC3339] [--events]
  inspect RUN_ID [--repo PATH] [--environment ENV] [--format table|json] [--checkpoints]
  export RUN_ID --out PATH [--repo PATH] [--environment ENV] [--format dir|zip|tar.gz] [--include-artifacts] [--principal ID] [--principal-class CLASS] [--allow-manifest-mismatch]
  artifacts list|get [--repo PATH] [--environment ENV]
  events RUN_ID [--repo PATH] [--environment ENV] [--after SEQUENCE]
  approvals list|show|approve|reject [--repo PATH] [--environment ENV]
  resume RUN_ID [--repo PATH] [--environment ENV] [--events] [--fixed-clock RFC3339]
  worker [--repo PATH] [--environment ENV] [--worker-id ID] [--concurrency N]
  doctor [--repo PATH] [--environment ENV] [--strict]
  conformance [--repo PATH] [--environment ENV]
  version | --version | -v

Exit Codes:
  0  success
  1  internal error
  2  validation, input, config, or not-found error
  3  authentication, authorization, or approval error
  4  compatibility or stale generated code error
  5  storage or external dependency unavailable
  6  run ended in failed, partially_completed, outcome_unknown, cancelled, or suspended state
`, Version, wayfoundry.ProfileIdentity)
}

func cmdVersion(args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry version")
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil || len(posArgs) > 0 {
		if len(posArgs) > 0 {
			fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
			fs.Usage()
		}
		return ExitValidation
	}
	return writeJSON(map[string]any{
		"name":                 "wayfoundry",
		"version":              Version,
		"commit":               Commit,
		"build_date":           BuildDate,
		"profile_identity":     wayfoundry.ProfileIdentity,
		"runtime_spec_version": wayfoundry.SpecVersion,
		"core_spec_version":    wayfoundry.CoreSpecVersion,
		"core_source_commit":   wayfoundry.CoreSourceCommit,
		"go_version":           runtime.Version(),
	})
}

func cmdNew(args []string) int {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	pretend := fs.Bool("pretend", false, "Emit plan without writing files")
	mod := fs.String("module", "", "Go module path for go.mod (default: example.com/<APP_ID>)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry new APP_ID PATH [--pretend] [--module PATH]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) != 2 {
		fs.Usage()
		return ExitValidation
	}
	plan, err := compiler.ScaffoldNewAppWithVersion(posArgs[0], posArgs[1], *mod, Version, *pretend)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	return writeJSON(plan)
}

func cmdGenerate(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry generate <graph|tool|target> ...")
		return ExitValidation
	}
	if args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry generate <graph|tool|target> ...")
		return ExitSuccess
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "graph":
		fs := flag.NewFlagSet("generate graph", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		repo := fs.String("repo", ".", "Repository root")
		major := fs.Int("major", 1, "Major version (1..65535)")
		pretend := fs.Bool("pretend", false, "Emit plan without writing")
		force := fs.Bool("force", false, "Overwrite existing files with backup")
		fs.Usage = func() {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry generate graph CATEGORY NAME [--repo PATH] [--major N] [--pretend] [--force]")
			fs.PrintDefaults()
		}
		posArgs, helpReq, err := parseFlexibleFlags(fs, rest)
		if helpReq {
			fs.Usage()
			return ExitSuccess
		}
		if err != nil {
			return ExitValidation
		}
		if len(posArgs) != 2 {
			fs.Usage()
			return ExitValidation
		}
		plan, err := compiler.ScaffoldGraph(*repo, posArgs[0], posArgs[1], *major, *pretend, *force)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		return writeJSON(plan)

	case "tool":
		fs := flag.NewFlagSet("generate tool", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		repo := fs.String("repo", ".", "Repository root")
		effect := fs.String("effect", "", "Tool effect: pure|read|write|communicate|destroy")
		major := fs.Int("major", 1, "Major version (1..65535)")
		pretend := fs.Bool("pretend", false, "Emit plan without writing")
		force := fs.Bool("force", false, "Overwrite existing files with backup")
		fs.Usage = func() {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry generate tool NAMESPACE NAME --effect EFFECT [--repo PATH] [--major N] [--pretend] [--force]")
			fs.PrintDefaults()
		}
		posArgs, helpReq, err := parseFlexibleFlags(fs, rest)
		if helpReq {
			fs.Usage()
			return ExitSuccess
		}
		if err != nil {
			return ExitValidation
		}
		if len(posArgs) != 2 || *effect == "" {
			if *effect == "" {
				fmt.Fprintln(os.Stderr, "missing required flag --effect (expected pure|read|write|communicate|destroy)")
			} else {
				fmt.Fprintln(os.Stderr, "expected positional arguments NAMESPACE NAME")
			}
			fs.Usage()
			return ExitValidation
		}
		plan, err := compiler.ScaffoldTool(*repo, posArgs[0], posArgs[1], *effect, *major, *pretend, *force)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		return writeJSON(plan)

	case "target":
		fs := flag.NewFlagSet("generate target", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		repo := fs.String("repo", ".", "Repository root")
		consistency := fs.String("consistency", "strong", "Consistency model: strong|eventual")
		idempotency := fs.Bool("idempotency", false, "Whether the external system supports idempotency keys")
		pretend := fs.Bool("pretend", false, "Emit plan without writing")
		force := fs.Bool("force", false, "Overwrite existing files with backup")
		fs.Usage = func() {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry generate target NAME [--repo PATH] [--consistency strong|eventual] [--idempotency] [--pretend] [--force]")
			fs.PrintDefaults()
		}
		posArgs, helpReq, err := parseFlexibleFlags(fs, rest)
		if helpReq {
			fs.Usage()
			return ExitSuccess
		}
		if err != nil {
			return ExitValidation
		}
		if len(posArgs) != 1 {
			fs.Usage()
			return ExitValidation
		}
		plan, err := compiler.ScaffoldTarget(*repo, posArgs[0], *consistency, *idempotency, *pretend, *force)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		return writeJSON(plan)

	default:
		fmt.Fprintf(os.Stderr, "unknown generate target %q\n", sub)
		return ExitValidation
	}
}

func cmdDestroy(args []string) int {
	fs := flag.NewFlagSet("destroy", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	pretend := fs.Bool("pretend", false, "Show reversible removal plan")
	yes := fs.Bool("yes", false, "Confirm non-interactive quarantine removal")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry destroy DEFINITION_DIR [--repo PATH] [--pretend] [--yes]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) != 1 {
		fs.Usage()
		return ExitValidation
	}
	plan, err := compiler.DestroyDefinition(*repo, posArgs[0], *pretend, *yes)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	return writeJSON(plan)
}

func cmdCompile(args []string) int {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment")
	buildID := fs.String("build-id", "", "Optional release build ID")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry compile [--repo PATH] [--environment ENV] [--build-id ID]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil || len(posArgs) > 0 {
		if len(posArgs) > 0 {
			fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
			fs.Usage()
		}
		return ExitValidation
	}
	// Ensure first-time bindings exist so package loading resolves cleanly; roll back on compile failure for atomicity.
	rollbackBindings, _ := compiler.BootstrapBindingsWithRollback(*repo)
	unit, err := compiler.Compile(compiler.CompileOptions{
		RepoRoot:    *repo,
		Environment: *env,
		BuildID:     *buildID,
	})
	if err != nil {
		rollbackBindings()
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	if err := compiler.WriteGenerated(*repo, unit); err != nil {
		rollbackBindings()
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	cfgDigest := unit.Manifest.ConfigurationDigest
	envName := ""
	graphCfgDigests := make(map[string]string, len(unit.Manifest.Graphs))
	if unit.Config != nil {
		cfgDigest = unit.Config.ConfigurationDigest
		envName = unit.Config.Environment
		for _, g := range unit.Manifest.Graphs {
			closure, cerr := unit.Manifest.TransitiveClosure(g.GraphID)
			if cerr == nil {
				if gc, gerr := unit.Config.GraphConfigurationDigest(closure.GraphIDs, closure.ToolIDs, closure.Models, closure.Effects); gerr == nil {
					graphCfgDigests[g.GraphID] = gc
				}
			}
		}
	}
	out := map[string]any{
		"profile_identity":     wayfoundry.ProfileIdentity,
		"definition_digest":    unit.Manifest.DefinitionDigest,
		"configuration_digest": cfgDigest,
		"graphs":               len(unit.Manifest.Graphs),
		"tools":                len(unit.Manifest.Tools),
		"contracts":            len(unit.Manifest.Contracts),
		"generated_files":      len(unit.GeneratedFiles),
	}
	if envName != "" {
		out["environment"] = envName
	}
	if len(graphCfgDigests) > 0 {
		out["graph_configuration_digests"] = graphCfgDigests
	}
	return writeJSON(out)
}

func cmdCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment (default: development)")
	buildID := fs.String("build-id", "", "Optional expected build_id (defaults to committed manifest build_id)")
	release := fs.Bool("release", false, "Enforce release boundary checks")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry check [--repo PATH] [--environment ENV] [--build-id ID] [--release]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil || len(posArgs) > 0 {
		if len(posArgs) > 0 {
			fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
			fs.Usage()
		}
		return ExitValidation
	}
	unit, stale, err := compiler.Check(compiler.CompileOptions{
		RepoRoot:    *repo,
		Environment: *env,
		BuildID:     *buildID,
		Release:     *release,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	if len(stale) > 0 {
		for _, s := range stale {
			fmt.Fprintln(os.Stderr, "WF-GENERATOR-006:", s)
		}
		fmt.Fprintln(os.Stderr, `Hint: run "wayfoundry compile" to refresh generated files.`)
		return ExitCompatibility
	}
	return writeJSON(map[string]any{
		"profile_identity":  wayfoundry.ProfileIdentity,
		"status":            "ok",
		"definition_digest": unit.Manifest.DefinitionDigest,
		"release":           *release,
	})
}

func cmdManifest(args []string) int {
	fs := flag.NewFlagSet("manifest", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Optional target environment to resolve runtime configuration_digest and graph_configuration_digest")
	format := fs.String("format", "json", "Output format (json)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry manifest [--repo PATH] [--environment ENV] [--format json]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil || len(posArgs) > 0 {
		if len(posArgs) > 0 {
			fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
			fs.Usage()
		}
		return ExitValidation
	}
	if *format != "json" {
		fmt.Fprintf(os.Stderr, "unsupported manifest format %q\n", *format)
		return ExitValidation
	}
	envSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "environment" {
			envSet = true
		}
	})
	mPath := filepath.Join(*repo, "internal", "wayfoundrygen", "manifest.gen.json")
	raw, err := os.ReadFile(mPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitCompatibility
	}
	m, err := manifest.ParseAndValidate(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitCompatibility
	}
	if envSet && *env != "" {
		cfg, cerr := config.Load(config.LoadOptions{
			RepoRoot:     *repo,
			Environment:  *env,
			IsProduction: *env == "production",
		})
		if cerr != nil {
			fmt.Fprintln(os.Stderr, cerr)
			return ExitValidation
		}
		m.ConfigurationDigest = cfg.ConfigurationDigest
		for i := range m.Graphs {
			closure, terr := m.TransitiveClosure(m.Graphs[i].GraphID)
			if terr == nil {
				if gc, gerr := cfg.GraphConfigurationDigest(closure.GraphIDs, closure.ToolIDs, closure.Models, closure.Effects); gerr == nil {
					m.Graphs[i].GraphConfigurationDigest = gc
				}
			}
		}
		return writeJSON(m)
	}
	_, _ = os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		fmt.Println()
	}
	return ExitSuccess
}

func cmdGraph(args []string) int {
	fs := flag.NewFlagSet("graph", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	format := fs.String("format", "mermaid", "Output format: json|dot|mermaid")
	runID := fs.String("run", "", "Optional run ID for execution overlay")
	env := fs.String("environment", "", "Environment for store lookup")
	allowMismatch := fs.Bool("allow-manifest-mismatch", false, "Allow overlaying a historical run whose graph_definition_digest differs from current manifest")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry graph GRAPH_ID [--repo PATH] [--environment ENV] [--format json|dot|mermaid] [--run RUN_ID] [--allow-manifest-mismatch]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) != 1 {
		fs.Usage()
		return ExitValidation
	}
	graphID := posArgs[0]
	mPath := filepath.Join(*repo, "internal", "wayfoundrygen", "manifest.gen.json")
	raw, err := os.ReadFile(mPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitCompatibility
	}
	m, err := manifest.ParseAndValidate(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitCompatibility
	}

	var proj *engine.RunProjection
	if *runID != "" {
		st, err := openReadOnlyStore(*repo, *env)
		if err != nil {
			if errors.Is(err, store.ErrStoreNotInitialized) {
				fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", *runID)
				return ExitValidation
			}
			fmt.Fprintln(os.Stderr, err)
			return exitCodeForStoreError(err)
		}
		defer st.Close()
		rRec, err := st.GetRun(*runID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", *runID)
				return ExitValidation
			}
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		evs, _ := st.ListEvents(*runID, 0)
		apps, _ := st.ListApprovals(*runID, false)
		outs, _ := st.ListToolOutcomes(*runID)
		arts, _ := st.ListArtifacts(*runID)
		proj, err = engine.BuildProjection(rRec.RunID, rRec, evs, apps, outs, arts)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		if !*allowMismatch {
			inRun := rRec.GraphID == graphID
			if !inRun {
				for _, gi := range proj.GraphInstances {
					if gi.GraphID == graphID {
						inRun = true
						break
					}
				}
			}
			if !inRun {
				fmt.Fprintf(os.Stderr, "WF-INSPECT-003: run %s belongs to graph %q (and did not invoke %q); pass --allow-manifest-mismatch to override\n", rRec.RunID, rRec.GraphID, graphID)
				return ExitCompatibility
			}
			if err := checkRunManifestDigestCompat(rRec, m); err != nil {
				fmt.Fprintf(os.Stderr, "WF-INSPECT-003: %v; recompile matching version or pass --allow-manifest-mismatch\n", err)
				return ExitCompatibility
			}
		}
	}

	switch *format {
	case "json":
		b, err := visual.RenderJSON(m, graphID, proj)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		fmt.Println(string(b))
	case "dot":
		s, err := visual.RenderDOT(m, graphID, proj)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		fmt.Print(s)
	case "mermaid":
		s, err := visual.RenderMermaid(m, graphID, proj)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		fmt.Print(s)
	default:
		fmt.Fprintf(os.Stderr, "unsupported format %q\n", *format)
		return ExitValidation
	}
	return ExitSuccess
}

func cmdInspect(args []string) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	format := fs.String("format", "json", "Output format: json|table")
	showCheckpoints := fs.Bool("checkpoints", false, "Include persisted checkpoints in output")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry inspect RUN_ID [--repo PATH] [--environment ENV] [--format table|json] [--checkpoints]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) != 1 {
		fs.Usage()
		return ExitValidation
	}
	if *format != "json" && *format != "table" {
		fmt.Fprintf(os.Stderr, "unsupported inspect format %q (expected json or table)\n", *format)
		return ExitValidation
	}
	runID := posArgs[0]
	st, err := openReadOnlyStore(*repo, *env)
	if err != nil {
		if errors.Is(err, store.ErrStoreNotInitialized) {
			fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", runID)
			return ExitValidation
		}
		fmt.Fprintln(os.Stderr, err)
		return exitCodeForStoreError(err)
	}
	defer st.Close()
	rRec, err := st.GetRun(runID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", runID)
			return ExitValidation
		}
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	evs, _ := st.ListEvents(runID, 0)
	apps, _ := st.ListApprovals(runID, false)
	outs, _ := st.ListToolOutcomes(runID)
	arts, _ := st.ListArtifacts(runID)
	proj, err := engine.BuildProjection(rRec.RunID, rRec, evs, apps, outs, arts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if *showCheckpoints {
		cps, cerr := st.ListCheckpoints(runID)
		if cerr != nil {
			fmt.Fprintln(os.Stderr, cerr)
			return ExitInternal
		}
		if cps == nil {
			cps = []store.Checkpoint{}
		}
		proj.Checkpoints = cps
	}
	if *format == "table" {
		renderInspectTable(proj, rRec)
		return ExitSuccess
	}
	return writeJSON(proj)
}

func sanitizeTableText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return strings.TrimSpace(s)
}

func renderInspectTable(proj *engine.RunProjection, run store.RunRecord) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "RUN_ID\t%s\n", proj.RunID)
	fmt.Fprintf(tw, "WORKFLOW_ID\t%s\n", proj.WorkflowID)
	if run.GraphID != "" {
		fmt.Fprintf(tw, "GRAPH_ID\t%s\n", run.GraphID)
	}
	fmt.Fprintf(tw, "STATUS\t%s\n", proj.Status)
	fmt.Fprintf(tw, "SEQUENCE\t%d\n", proj.ObservedThroughSequence)
	fmt.Fprintf(tw, "CREATED_AT\t%s\n", proj.CreatedAt)
	if proj.StartedAt != nil {
		fmt.Fprintf(tw, "STARTED_AT\t%s\n", *proj.StartedAt)
	}
	if proj.CompletedAt != nil {
		fmt.Fprintf(tw, "COMPLETED_AT\t%s\n", *proj.CompletedAt)
	}
	if proj.Principal != nil && proj.Principal.PrincipalID != "" {
		fmt.Fprintf(tw, "PRINCIPAL\t%s (%s)\n", proj.Principal.PrincipalID, proj.Principal.PrincipalClass)
	}
	if proj.IdempotencyKey != "" {
		fmt.Fprintf(tw, "IDEMPOTENCY_KEY\t%s\n", proj.IdempotencyKey)
	}
	if proj.CancelledBy != nil && proj.CancelledBy.PrincipalID != "" {
		fmt.Fprintf(tw, "CANCELLED_BY\t%s (%s)\n", proj.CancelledBy.PrincipalID, proj.CancelledBy.PrincipalClass)
	}
	if proj.CancelReason != "" {
		fmt.Fprintf(tw, "CANCEL_REASON\t%s\n", sanitizeTableText(proj.CancelReason))
	}
	if proj.DefinitionDigest != "" {
		fmt.Fprintf(tw, "DEFINITION_DIGEST\t%s\n", proj.DefinitionDigest)
	}
	if proj.GraphDefinitionDigest != "" {
		fmt.Fprintf(tw, "GRAPH_DEF_DIGEST\t%s\n", proj.GraphDefinitionDigest)
	}
	if proj.GraphConfigurationDigest != "" {
		fmt.Fprintf(tw, "GRAPH_CFG_DIGEST\t%s\n", proj.GraphConfigurationDigest)
	}
	fmt.Fprintf(tw, "NODES\t%d\n", len(proj.NodeVisits))
	fmt.Fprintf(tw, "EDGES\t%d\n", len(proj.EdgeTraversals))
	if proj.Budgets != nil {
		fmt.Fprintf(tw, "BUDGETS\twall_clock_ms=%d transitions=%d tool_calls=%d model_calls=%d retries=%d\n",
			proj.Budgets.WallClockMSUsed, proj.Budgets.TransitionsUsed, proj.Budgets.ToolCallsUsed, proj.Budgets.ModelCallsUsed, proj.Budgets.RetriesUsed)
	}
	if len(proj.Current.WaitingApprovalIDs) > 0 {
		fmt.Fprintf(tw, "PENDING_APPROVALS\t%s\n", strings.Join(proj.Current.WaitingApprovalIDs, ", "))
	}
	if len(proj.ArtifactRefs) > 0 {
		fmt.Fprintf(tw, "ARTIFACTS\t%d\n", len(proj.ArtifactRefs))
	}
	if proj.Terminal != nil && proj.Terminal.Failure != nil {
		f := proj.Terminal.Failure
		fmt.Fprintf(tw, "FAILURE\t[%s] %s: %s (retryable=%v)\n", f.Kind, f.Code, sanitizeTableText(f.Message), f.Retryable)
	} else if proj.SuspensionFailure != nil {
		f := proj.SuspensionFailure
		fmt.Fprintf(tw, "SUSPENDED_REASON\t[%s] %s: %s (retryable=%v)\n", f.Kind, f.Code, sanitizeTableText(f.Message), f.Retryable)
	} else if run.Failure != nil {
		f := run.Failure
		fmt.Fprintf(tw, "FAILURE\t[%s] %s: %s (retryable=%v)\n", f.Kind, f.Code, sanitizeTableText(f.Message), f.Retryable)
	}
	_ = tw.Flush()

	if len(proj.NodeVisits) > 0 {
		fmt.Println()
		ntw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(ntw, "NODE\tVISIT\tSTATUS\tRETRIES\tSTARTED_AT\tCOMPLETED_AT")
		multiGraph := len(proj.GraphInstances) > 1
		graphInstCount := make(map[string]int, len(proj.GraphInstances))
		instByID := make(map[string]engine.ProjectionGraphInst, len(proj.GraphInstances))
		instOrdinal := make(map[string]int, len(proj.GraphInstances))
		for _, gi := range proj.GraphInstances {
			graphInstCount[gi.GraphID]++
			instOrdinal[gi.GraphInstanceID] = graphInstCount[gi.GraphID]
			instByID[gi.GraphInstanceID] = gi
		}
		for _, nv := range proj.NodeVisits {
			nodeLabel := nv.NodeID
			if !multiGraph {
				if idx := strings.LastIndex(nodeLabel, "#"); idx >= 0 {
					nodeLabel = nodeLabel[idx+1:]
				}
			} else if gi, ok := instByID[nv.GraphInstanceID]; ok && graphInstCount[gi.GraphID] > 1 {
				if gi.ParentNodeID != "" {
					pShort := gi.ParentNodeID
					if idx := strings.LastIndex(pShort, "#"); idx >= 0 {
						pShort = pShort[idx+1:]
					}
					nodeLabel = fmt.Sprintf("%s (@%s#%d)", nodeLabel, pShort, instOrdinal[gi.GraphInstanceID])
				} else {
					nodeLabel = fmt.Sprintf("%s (#%d)", nodeLabel, instOrdinal[gi.GraphInstanceID])
				}
			}
			if nv.ItemKey != "" {
				nodeLabel = fmt.Sprintf("%s[%s]", nodeLabel, nv.ItemKey)
			}
			completed := "-"
			if nv.CompletedAt != nil && *nv.CompletedAt != "" {
				completed = *nv.CompletedAt
			}
			fmt.Fprintf(ntw, "%s\t%d\t%s\t%d\t%s\t%s\n",
				nodeLabel, nv.Attempt, nv.Status, nv.RetryCount, nv.StartedAt, completed)
		}
		_ = ntw.Flush()
	}
	if len(proj.Checkpoints) > 0 {
		fmt.Println()
		ctw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(ctw, "CHECKPOINT_ID\tAFTER_SEQ\tRUN_STATUS\tCOMMITTED_AT\tSNAPSHOT_DIGEST")
		for _, cp := range proj.Checkpoints {
			fmt.Fprintf(ctw, "%s\t%d\t%s\t%s\t%s\n",
				cp.CheckpointID, cp.AfterSequence, cp.RunStatus, cp.CommittedAt, cp.SnapshotDigest)
		}
		_ = ctw.Flush()
	}
}

func cmdEvents(args []string) int {
	fs := flag.NewFlagSet("events", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	after := fs.Int64("after", 0, "Return events with sequence > after")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry events RUN_ID [--repo PATH] [--environment ENV] [--after SEQUENCE]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) != 1 {
		fs.Usage()
		return ExitValidation
	}
	if *after < 0 {
		fmt.Fprintf(os.Stderr, "invalid --after %d (must be >= 0)\n", *after)
		return ExitValidation
	}
	st, err := openReadOnlyStore(*repo, *env)
	if err != nil {
		if errors.Is(err, store.ErrStoreNotInitialized) {
			fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", posArgs[0])
			return ExitValidation
		}
		fmt.Fprintln(os.Stderr, err)
		return exitCodeForStoreError(err)
	}
	defer st.Close()
	evs, err := st.ListEvents(posArgs[0], *after)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", posArgs[0])
			return ExitValidation
		}
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	if evs == nil {
		evs = []store.EventEnvelope{}
	}
	return writeJSON(evs)
}

func cmdApprovals(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry approvals <list|show|approve|reject> ...")
		return ExitValidation
	}
	if args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry approvals <list|show|approve|reject> ...")
		return ExitSuccess
	}
	sub := args[0]
	if sub == "approve" || sub == "reject" {
		return cmdApprovalDecide(sub, args[1:])
	}
	if sub != "list" && sub != "show" {
		fmt.Fprintf(os.Stderr, "unknown approvals subcommand %q (expected list, show, approve, or reject)\n", sub)
		return ExitValidation
	}
	fs := flag.NewFlagSet("approvals "+sub, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	runID := fs.String("run", "", "Filter by run ID")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: wayfoundry approvals %s [APPROVAL_ID] [--repo PATH] [--environment ENV] [--run RUN_ID]\n", sub)
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args[1:])
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	switch sub {
	case "list":
		if len(posArgs) > 0 {
			fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
			fs.Usage()
			return ExitValidation
		}
		st, err := openReadOnlyStore(*repo, *env)
		if err != nil {
			if errors.Is(err, store.ErrStoreNotInitialized) {
				return writeJSON([]store.ApprovalRecord{})
			}
			fmt.Fprintln(os.Stderr, err)
			return exitCodeForStoreError(err)
		}
		defer st.Close()
		apps, err := st.ListApprovals(*runID, true)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		if apps == nil {
			apps = []store.ApprovalRecord{}
		}
		return writeJSON(apps)
	case "show":
		if len(posArgs) != 1 {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry approvals show APPROVAL_ID [--repo PATH] [--environment ENV]")
			return ExitValidation
		}
		st, err := openReadOnlyStore(*repo, *env)
		if err != nil {
			if errors.Is(err, store.ErrStoreNotInitialized) {
				fmt.Fprintf(os.Stderr, "APPROVAL_NOT_FOUND (not_found): approval %q not found\n", posArgs[0])
				return ExitValidation
			}
			fmt.Fprintln(os.Stderr, err)
			return exitCodeForStoreError(err)
		}
		defer st.Close()
		ap, err := st.GetApproval(posArgs[0])
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				fmt.Fprintf(os.Stderr, "APPROVAL_NOT_FOUND (not_found): approval %q not found\n", posArgs[0])
				return ExitValidation
			}
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		return writeJSON(ap)
	default:
		fmt.Fprintf(os.Stderr, "unknown approvals subcommand %q (expected list, show, approve, or reject)\n", sub)
		return ExitValidation
	}
}

func detectLocalGoVersion() string {
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err == nil {
		if v := strings.TrimSpace(string(out)); v != "" {
			return v
		}
	}
	return runtime.Version()
}

func checkConfiguredSecrets(cfg *config.Resolved) []string {
	var missing []string
	check := func(field, ref string) {
		if !strings.HasPrefix(ref, "secret://env/") {
			return
		}
		envName := strings.TrimPrefix(ref, "secret://env/")
		if strings.TrimSpace(os.Getenv(envName)) == "" {
			missing = append(missing, fmt.Sprintf("%s references unset env var %s", field, envName))
		}
	}
	if cfg.Storage != nil && cfg.Storage.Metadata.DSNSecret != "" {
		check("storage.metadata.dsn_secret", cfg.Storage.Metadata.DSNSecret)
	}
	for k, ad := range cfg.Application.Adapters {
		check("adapters."+k+".credential", ad.Credential)
	}
	for k, mp := range cfg.Application.ModelProviders {
		check("model_providers."+k+".credential", mp.Credential)
	}
	return missing
}

func cmdDoctor(args []string) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	strict := fs.Bool("strict", false, "Fail with exit code 2 if any secret or compiler warnings are present")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry doctor [--repo PATH] [--environment ENV] [--strict]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil || len(posArgs) > 0 {
		if len(posArgs) > 0 {
			fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
			fs.Usage()
		}
		return ExitValidation
	}
	toolchainGo := detectLocalGoVersion()
	checks := map[string]any{
		"profile_identity":     wayfoundry.ProfileIdentity,
		"go_version":           toolchainGo,
		"cli_go_version":       runtime.Version(),
		"toolchain_go_version": toolchainGo,
	}
	cfg, err := config.Load(config.LoadOptions{RepoRoot: *repo, Environment: *env})
	if err != nil {
		checks["config"] = "error: " + err.Error()
		writeJSON(checks)
		return ExitValidation
	}
	checks["config"] = "ok"
	checks["durability"] = cfg.Durability
	checks["configuration_digest"] = cfg.ConfigurationDigest
	missingSecrets := checkConfiguredSecrets(cfg)
	if len(missingSecrets) > 0 {
		checks["secret_warnings"] = missingSecrets
	}

	unit, stale, cerr := compiler.Check(compiler.CompileOptions{RepoRoot: *repo, Environment: *env})
	if cerr != nil {
		checks["compiler"] = "error: " + cerr.Error()
		writeJSON(checks)
		return ExitValidation
	}
	if len(stale) > 0 {
		checks["generated"] = "stale: " + strings.Join(stale, "; ")
		writeJSON(checks)
		return ExitCompatibility
	}
	checks["compiler"] = "ok"
	checks["generated"] = "fresh"
	if unit != nil && len(unit.Warnings) > 0 {
		warnStrs := make([]string, 0, len(unit.Warnings))
		for _, w := range unit.Warnings {
			warnStrs = append(warnStrs, w.Error())
		}
		checks["warnings"] = warnStrs
	}

	// Validate L2 SQLite store integrity & schema_version if initialized (WF-PERSIST-009, WF-MIGRATION-001).
	if cfg.Durability == "L2" && cfg.Storage != nil && cfg.Storage.Metadata.Kind == "sqlite" {
		dbPath := filepath.Join(*repo, filepath.FromSlash(cfg.Storage.Metadata.Path))
		artRoot := filepath.Join(*repo, filepath.FromSlash(cfg.Storage.Artifacts.Root))
		if _, statErr := os.Stat(dbPath); errors.Is(statErr, os.ErrNotExist) {
			checks["store"] = "not_initialized"
		} else if statErr != nil {
			checks["store"] = "error: " + statErr.Error()
			writeJSON(checks)
			return ExitUnavailable
		} else {
			sq, serr := store.OpenSQLite(dbPath, artRoot, true)
			if serr != nil {
				checks["store"] = "error: " + serr.Error()
				writeJSON(checks)
				return exitCodeForStoreError(serr)
			}
			ierr := sq.IntegrityCheck()
			if ierr != nil {
				_ = sq.Close()
				checks["store"] = "error: " + ierr.Error()
				writeJSON(checks)
				return ExitUnavailable
			}
			if nonTerm, nerr := sq.ListNonTerminalRuns(); nerr == nil {
				counts := map[string]int{
					"total":            len(nonTerm),
					"queued":           0,
					"running":          0,
					"waiting_approval": 0,
					"suspended":        0,
					"incompatible":     0,
				}
				for _, r := range nonTerm {
					switch r.Status {
					case "queued", "running", "waiting_approval", "suspended":
						counts[r.Status]++
					}
					if r.Status == "suspended" && r.Failure != nil && r.Failure.Code == "INCOMPATIBLE_DEFINITION" {
						counts["incompatible"]++
					}
				}
				checks["non_terminal_runs"] = counts
			}
			_ = sq.Close()
			checks["store"] = "ok"
		}
	}
	code := writeJSON(checks)
	if code != ExitSuccess {
		return code
	}
	if *strict && (len(missingSecrets) > 0 || (unit != nil && len(unit.Warnings) > 0)) {
		return ExitValidation
	}
	return ExitSuccess
}

func cmdConformance(args []string) int {
	fs := flag.NewFlagSet("conformance", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry conformance [--repo PATH] [--environment ENV]")
		fs.PrintDefaults()
	}
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil || len(posArgs) > 0 {
		if len(posArgs) > 0 {
			fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
			fs.Usage()
		}
		return ExitValidation
	}
	unit, stale, err := compiler.Check(compiler.CompileOptions{RepoRoot: *repo, Environment: *env})
	status := "passed"
	code := ExitSuccess
	issues := []string{}
	if err != nil {
		status = "failed"
		code = ExitValidation
		issues = append(issues, err.Error())
	}
	if len(stale) > 0 {
		status = "failed"
		code = ExitCompatibility
		issues = append(issues, stale...)
	}
	toolchainGo := detectLocalGoVersion()
	res := map[string]any{
		"profile_identity":     wayfoundry.ProfileIdentity,
		"runtime_spec_version": wayfoundry.SpecVersion,
		"core_spec_version":    wayfoundry.CoreSpecVersion,
		"core_source_commit":   wayfoundry.CoreSourceCommit,
		"go_version":           toolchainGo,
		"cli_go_version":       runtime.Version(),
		"toolchain_go_version": toolchainGo,
		"status":               status,
		"issues":               issues,
	}
	if unit != nil {
		res["definition_digest"] = unit.Manifest.DefinitionDigest
		res["configuration_digest"] = unit.Config.ConfigurationDigest
	}
	writeJSON(res)
	return code
}

func cmdRuntimeHint(cmd string, _ []string) int {
	fmt.Fprintf(os.Stderr, "wayfoundry %s executes compiled Go handlers and must be invoked via your application binary built with wayfoundrygen.Registry (WF-GRAPH-003)\n", cmd)
	return ExitValidation
}

func exitCodeForStoreError(err error) int {
	if err == nil {
		return ExitSuccess
	}
	if errors.Is(err, store.ErrUnsupportedSchema) {
		return ExitCompatibility
	}
	msg := err.Error()
	if strings.Contains(msg, "unsupported newer store schema") || strings.Contains(msg, "WF-PROFILE-005") {
		return ExitCompatibility
	}
	if strings.Contains(msg, "WF-CONFIG-") {
		return ExitValidation
	}
	return ExitUnavailable
}

func checkRunManifestDigestCompat(rRec store.RunRecord, m *manifest.ApplicationManifest) error {
	if rRec.GraphDefinitionDigest != "" {
		curGraphDef, err := m.ComputeGraphDefinitionDigest(rRec.GraphID)
		if err != nil {
			return fmt.Errorf("compute current graph_definition_digest for %s: %w", rRec.GraphID, err)
		}
		if rRec.GraphDefinitionDigest != curGraphDef {
			return fmt.Errorf("manifest graph_definition_digest mismatch for %s (run=%s, current=%s)", rRec.GraphID, rRec.GraphDefinitionDigest, curGraphDef)
		}
		return nil
	}
	if rRec.DefinitionDigest != "" && m.DefinitionDigest != "" && rRec.DefinitionDigest != m.DefinitionDigest {
		return fmt.Errorf("manifest definition_digest mismatch (run=%s, current=%s)", rRec.DefinitionDigest, m.DefinitionDigest)
	}
	return nil
}

func isAuthorizedForRestrictedArtifact(principalID, principalClass string) bool {
	if strings.TrimSpace(principalID) == "" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(principalClass)) {
	case "approver", "auditor", "admin", "security_admin":
		return true
	default:
		return false
	}
}

func openReadOnlyStore(repoRoot, env string) (store.Store, error) {
	cfg, err := config.Load(config.LoadOptions{RepoRoot: repoRoot, Environment: env})
	if err != nil {
		return nil, err
	}
	if cfg.Durability == "L1" || cfg.Storage == nil {
		return nil, errors.New("L1 store is process-local and cannot be inspected out-of-process")
	}
	if cfg.Durability == "L3" || cfg.Storage.Metadata.Kind == "postgres" {
		dsn, serr := providers.ResolveSecret(cfg.Storage.Metadata.DSNSecret)
		if serr != nil {
			return nil, fmt.Errorf("resolve postgres dsn_secret: %w", serr)
		}
		artRoot := ""
		if cfg.Storage.Artifacts.Kind == "filesystem" && cfg.Storage.Artifacts.Root != "" {
			artRoot = filepath.Join(repoRoot, filepath.FromSlash(cfg.Storage.Artifacts.Root))
		}
		return store.OpenPostgres(context.Background(), store.PostgresOptions{
			DSN:          dsn,
			Schema:       cfg.Storage.Metadata.Schema,
			ArtifactKind: cfg.Storage.Artifacts.Kind,
			ArtifactRoot: artRoot,
			MaxOpenConns: int32(cfg.Storage.Metadata.MaxOpenConns),
			ReadOnly:     true,
		})
	}
	dbPath := filepath.Join(repoRoot, filepath.FromSlash(cfg.Storage.Metadata.Path))
	artRoot := filepath.Join(repoRoot, filepath.FromSlash(cfg.Storage.Artifacts.Root))
	return store.OpenSQLite(dbPath, artRoot, true)
}

func writeJSON(v any) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	return ExitSuccess
}
