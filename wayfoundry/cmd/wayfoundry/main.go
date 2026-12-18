// Command wayfoundry implements the Wayfoundry 0.1 CLI per WF-CLI-001..006.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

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
		printHelp()
		return ExitSuccess
	}
	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "version":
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
	case "resume":
		return cmdResume(rest)
	case "worker":
		return cmdWorker(rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		printHelp()
		return ExitValidation
	}
}

func printHelp() {
	fmt.Printf(`wayfoundry %s (%s)

Usage:
  wayfoundry <command> [flags]

Commands:
  new APP_ID PATH [--pretend] [--module PATH]
  generate graph CATEGORY NAME --major N [--pretend] [--force]
  generate tool NAMESPACE NAME --effect EFFECT --major N [--pretend] [--force]
  destroy DEFINITION_DIR [--pretend] [--yes]
  compile [--repo PATH] [--environment ENV] [--build-id ID]
  check [--repo PATH] [--environment ENV] [--release]
  manifest [--repo PATH] [--format json]
  graph GRAPH_ID [--repo PATH] [--format json|dot|mermaid] [--run RUN_ID]
  run GRAPH_ID --input FILE [--repo PATH] [--environment ENV] [--wait] [--events] [--fixed-clock RFC3339] [--acknowledge-l1-data-loss]
  inspect RUN_ID [--repo PATH] [--format table|json]
  export RUN_ID --out PATH [--repo PATH] [--environment ENV] [--format dir|zip|tar.gz]
  events RUN_ID [--repo PATH] [--after SEQUENCE]
  approvals list|show|approve|reject [--repo PATH]
  resume RUN_ID [--repo PATH]
  worker [--repo PATH] [--environment ENV] [--worker-id ID] [--concurrency N]
  doctor [--repo PATH] [--environment ENV]
  conformance [--repo PATH]
  version
`, Version, wayfoundry.ProfileIdentity)
}

func cmdNew(args []string) int {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	pretend := fs.Bool("pretend", false, "Emit plan without writing files")
	mod := fs.String("module", "", "Go module path for go.mod")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	if fs.NArg() < 2 {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry new APP_ID PATH [--pretend] [--module PATH]")
		return ExitValidation
	}
	plan, err := compiler.ScaffoldNewAppWithVersion(fs.Arg(0), fs.Arg(1), *mod, Version, *pretend)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	return writeJSON(plan)
}

func cmdGenerate(args []string) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry generate <graph|tool|target> ...")
		return ExitSuccess
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "graph":
		fs := flag.NewFlagSet("generate graph", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		major := fs.Int("major", 1, "Major version (1..65535)")
		pretend := fs.Bool("pretend", false, "Emit plan without writing")
		force := fs.Bool("force", false, "Overwrite existing files with backup")
		if err := fs.Parse(rest); err != nil {
			return ExitValidation
		}
		if fs.NArg() < 2 {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry generate graph CATEGORY NAME --major N [--pretend]")
			return ExitValidation
		}
		plan, err := compiler.ScaffoldGraph(*repo, fs.Arg(0), fs.Arg(1), *major, *pretend, *force)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		return writeJSON(plan)

	case "tool":
		fs := flag.NewFlagSet("generate tool", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		effect := fs.String("effect", "", "Tool effect: pure|read|write|communicate|destroy")
		major := fs.Int("major", 1, "Major version (1..65535)")
		pretend := fs.Bool("pretend", false, "Emit plan without writing")
		force := fs.Bool("force", false, "Overwrite existing files with backup")
		if err := fs.Parse(rest); err != nil {
			return ExitValidation
		}
		if fs.NArg() < 2 || *effect == "" {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry generate tool NAMESPACE NAME --effect EFFECT --major N [--pretend]")
			return ExitValidation
		}
		plan, err := compiler.ScaffoldTool(*repo, fs.Arg(0), fs.Arg(1), *effect, *major, *pretend, *force)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		return writeJSON(plan)

	case "target":
		fs := flag.NewFlagSet("generate target", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		consistency := fs.String("consistency", "strong", "Consistency model: strong|eventual")
		idempotency := fs.Bool("idempotency", false, "Whether the external system supports idempotency keys")
		pretend := fs.Bool("pretend", false, "Emit plan without writing")
		force := fs.Bool("force", false, "Overwrite existing files with backup")
		if err := fs.Parse(rest); err != nil {
			return ExitValidation
		}
		if fs.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry generate target NAME [--consistency strong|eventual] [--idempotency] [--pretend]")
			return ExitValidation
		}
		plan, err := compiler.ScaffoldTarget(*repo, fs.Arg(0), *consistency, *idempotency, *pretend, *force)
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
	repo := fs.String("repo", ".", "Repository root")
	pretend := fs.Bool("pretend", false, "Show reversible removal plan")
	yes := fs.Bool("yes", false, "Confirm non-interactive quarantine removal")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry destroy REL_DEF_DIR [--pretend] [--yes]")
		return ExitValidation
	}
	plan, err := compiler.DestroyDefinition(*repo, fs.Arg(0), *pretend, *yes)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	return writeJSON(plan)
}

func cmdCompile(args []string) int {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment")
	buildID := fs.String("build-id", "", "Optional release build ID")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	// Ensure first-time bindings exist so package loading resolves cleanly
	_ = compiler.BootstrapBindings(*repo)
	unit, err := compiler.Compile(compiler.CompileOptions{
		RepoRoot:    *repo,
		Environment: *env,
		BuildID:     *buildID,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	if err := compiler.WriteGenerated(*repo, unit); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	return writeJSON(map[string]any{
		"profile_identity":     wayfoundry.ProfileIdentity,
		"definition_digest":    unit.Manifest.DefinitionDigest,
		"configuration_digest": unit.Manifest.ConfigurationDigest,
		"graphs":               len(unit.Manifest.Graphs),
		"tools":                len(unit.Manifest.Tools),
		"contracts":            len(unit.Manifest.Contracts),
		"generated_files":      len(unit.GeneratedFiles),
	})
}

func cmdCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment")
	release := fs.Bool("release", false, "Enforce release boundary checks")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	unit, stale, err := compiler.Check(compiler.CompileOptions{
		RepoRoot:    *repo,
		Environment: *env,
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
	repo := fs.String("repo", ".", "Repository root")
	format := fs.String("format", "json", "Output format (json)")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	if *format != "json" {
		fmt.Fprintf(os.Stderr, "unsupported manifest format %q\n", *format)
		return ExitValidation
	}
	mPath := filepath.Join(*repo, "internal", "wayfoundrygen", "manifest.gen.json")
	raw, err := os.ReadFile(mPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitCompatibility
	}
	if _, err := manifest.ParseAndValidate(raw); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitCompatibility
	}
	_, _ = os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		fmt.Println()
	}
	return ExitSuccess
}

func cmdGraph(args []string) int {
	fs := flag.NewFlagSet("graph", flag.ContinueOnError)
	repo := fs.String("repo", ".", "Repository root")
	format := fs.String("format", "mermaid", "Output format: json|dot|mermaid")
	runID := fs.String("run", "", "Optional run ID for execution overlay")
	env := fs.String("environment", "", "Environment for store lookup")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry graph GRAPH_ID [--format json|dot|mermaid] [--run RUN_ID]")
		return ExitValidation
	}
	graphID := fs.Arg(0)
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
			fmt.Fprintln(os.Stderr, err)
			return ExitUnavailable
		}
		defer st.Close()
		rRec, err := st.GetRun(*runID)
		if err != nil {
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
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	format := fs.String("format", "json", "Output format: json|table")
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry inspect RUN_ID [--repo PATH] [--format table|json]")
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) < 1 {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry inspect RUN_ID [--repo PATH] [--format table|json]")
		return ExitValidation
	}
	runID := posArgs[0]
	st, err := openReadOnlyStore(*repo, *env)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitUnavailable
	}
	defer st.Close()
	rRec, err := st.GetRun(runID)
	if err != nil {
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
	if *format == "table" {
		fmt.Printf("RUN_ID\t%s\nSTATUS\t%s\nSEQUENCE\t%d\nNODES\t%d\nEDGES\t%d\n",
			proj.RunID, proj.Status, proj.ObservedThroughSequence, len(proj.NodeVisits), len(proj.EdgeTraversals))
		return ExitSuccess
	}
	return writeJSON(proj)
}

func cmdEvents(args []string) int {
	fs := flag.NewFlagSet("events", flag.ContinueOnError)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	after := fs.Int64("after", 0, "Return events with sequence > after")
	posArgs, helpReq, err := parseFlexibleFlags(fs, args)
	if helpReq {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry events RUN_ID [--repo PATH] [--after SEQUENCE]")
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) < 1 {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry events RUN_ID [--repo PATH] [--after SEQUENCE]")
		return ExitValidation
	}
	st, err := openReadOnlyStore(*repo, *env)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitUnavailable
	}
	defer st.Close()
	evs, err := st.ListEvents(posArgs[0], *after)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	return writeJSON(evs)
}

func cmdApprovals(args []string) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry approvals <list|show|approve|reject> ...")
		return ExitSuccess
	}
	sub := args[0]
	if sub == "approve" || sub == "reject" {
		return cmdApprovalDecide(sub, args[1:])
	}
	fs := flag.NewFlagSet("approvals "+sub, flag.ContinueOnError)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	runID := fs.String("run", "", "Filter by run ID")
	posArgs, helpReq, err := parseFlexibleFlags(fs, args[1:])
	if helpReq {
		fmt.Fprintf(os.Stderr, "usage: wayfoundry approvals %s [APPROVAL_ID] [--repo PATH] [--run RUN_ID]\n", sub)
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	switch sub {
	case "list":
		st, err := openReadOnlyStore(*repo, *env)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitUnavailable
		}
		defer st.Close()
		apps, err := st.ListApprovals(*runID, true)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		return writeJSON(apps)
	case "show":
		if len(posArgs) < 1 {
			fmt.Fprintln(os.Stderr, "usage: wayfoundry approvals show APPROVAL_ID [--repo PATH]")
			return ExitValidation
		}
		st, err := openReadOnlyStore(*repo, *env)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitUnavailable
		}
		defer st.Close()
		ap, err := st.GetApproval(posArgs[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		return writeJSON(ap)
	default:
		fmt.Fprintf(os.Stderr, "unknown approvals subcommand %q (expected list, show, approve, or reject)\n", sub)
		return ExitValidation
	}
}

func cmdDoctor(args []string) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	checks := map[string]any{
		"profile_identity": wayfoundry.ProfileIdentity,
		"go_version":       runtime.Version(),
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

	_, stale, cerr := compiler.Check(compiler.CompileOptions{RepoRoot: *repo, Environment: *env})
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
	return writeJSON(checks)
}

func cmdConformance(args []string) int {
	fs := flag.NewFlagSet("conformance", flag.ContinueOnError)
	repo := fs.String("repo", ".", "Repository root")
	if err := fs.Parse(args); err != nil {
		return ExitValidation
	}
	unit, stale, err := compiler.Check(compiler.CompileOptions{RepoRoot: *repo})
	status := "passed"
	code := ExitSuccess
	var issues []string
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
	res := map[string]any{
		"profile_identity":     wayfoundry.ProfileIdentity,
		"runtime_spec_version": wayfoundry.SpecVersion,
		"core_spec_version":    wayfoundry.CoreSpecVersion,
		"core_source_commit":   wayfoundry.CoreSourceCommit,
		"go_version":           runtime.Version(),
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
