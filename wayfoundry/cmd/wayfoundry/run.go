package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/mod/modfile"

	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/engine"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/providers"
)

type runEnvelopeConfig struct {
	Action                string          `json:"action"` // "run" | "decide_approval" | "resume"
	RepoRoot              string          `json:"repo_root"`
	Environment           string          `json:"environment"`
	GraphID               string          `json:"graph_id,omitempty"`
	RunID                 string          `json:"run_id,omitempty"`
	InputJSON             json.RawMessage `json:"input_json,omitempty"`
	Wait                  bool            `json:"wait"`
	IncludeEvents         bool            `json:"include_events"`
	FixedClock            string          `json:"fixed_clock,omitempty"`
	UseDeterministicUUIDs bool            `json:"use_deterministic_uuids,omitempty"`
	RandomSeed            uint64          `json:"random_seed,omitempty"`
	AcknowledgeL1DataLoss bool            `json:"acknowledge_l1_data_loss"`
	IdempotencyKey        string          `json:"idempotency_key,omitempty"`
	PrincipalID           string          `json:"principal_id"`
	PrincipalClass        string          `json:"principal_class"`
	ApprovalID            string          `json:"approval_id,omitempty"`
	Approve               bool            `json:"approve"`
	BindingDigest         string          `json:"binding_digest,omitempty"`
	Reason                string          `json:"reason,omitempty"`
	ResumeNow             bool            `json:"resume_now"`
	WorkerID              string          `json:"worker_id,omitempty"`
	WorkerConcurrency     int             `json:"worker_concurrency,omitempty"`
}

type providerBinding struct {
	FieldName   string
	ProviderKey string
}

func cmdRun(args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	inputPath := fs.String("input", "", "Path to JSON input file (or '-' for stdin)")
	env := fs.String("environment", "", "Target environment (default: development)")
	wait := fs.Bool("wait", false, "Wait for terminal status before exiting (WF-CLI-006)")
	events := fs.Bool("events", false, "Include the canonical event stream when --wait is set")
	fixedClock := fs.String("fixed-clock", "", "Optional fixed RFC3339 UTC clock for deterministic runs (e.g. 2026-01-01T00:00:00Z)")
	deterministicIDs := fs.Bool("deterministic-ids", false, "Force counter-based deterministic UUIDv7 IDs with --fixed-clock on L2/L3 stores (default true on L1, random on L2/L3)")
	randomSeed := fs.Uint64("random-seed", 0, "Optional deterministic RNG seed")
	ackL1 := fs.Bool("acknowledge-l1-data-loss", false, "Acknowledge L1 in-memory durability outside test environment (WF-PERSIST-008)")
	idemKey := fs.String("idempotency-key", "", "Optional caller idempotency key")
	principalID := fs.String("principal", "user:local", "Authenticated principal ID")
	principalClass := fs.String("principal-class", "operator", "Authenticated principal class")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry run GRAPH_ID --input FILE [--repo PATH] [--environment ENV] [--wait] [--events] [--fixed-clock RFC3339] [--deterministic-ids] [--random-seed N] [--acknowledge-l1-data-loss] [--idempotency-key KEY]")
		fs.PrintDefaults()
	}

	posArgs, helpRequested, err := parseFlexibleFlags(fs, args)
	if helpRequested {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) != 1 || *inputPath == "" {
		if *inputPath == "" {
			fmt.Fprintln(os.Stderr, "missing required flag --input (provide a JSON file path or '-' for stdin)")
		} else {
			fmt.Fprintln(os.Stderr, "expected positional argument GRAPH_ID")
		}
		fs.Usage()
		return ExitValidation
	}
	graphID := posArgs[0]

	if *fixedClock != "" {
		if _, err := time.Parse(time.RFC3339Nano, *fixedClock); err != nil {
			fmt.Fprintf(os.Stderr, "invalid --fixed-clock %q (expected RFC3339 UTC timestamp): %v\n", *fixedClock, err)
			return ExitValidation
		}
	}

	absRepo, err := filepath.Abs(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	// Load and validate JSON input payload (stripping UTF-8 BOM if present on Windows).
	inputRaw, err := readRunInput(*inputPath, absRepo)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read --input: %v\n", err)
		return ExitValidation
	}
	inputRaw = bytes.TrimPrefix(inputRaw, []byte{0xEF, 0xBB, 0xBF})
	inputRaw = bytes.TrimSpace(inputRaw)
	if len(inputRaw) == 0 {
		fmt.Fprintln(os.Stderr, "invalid JSON in --input: empty input")
		return ExitValidation
	}
	var parsedAny any
	if err := json.Unmarshal(inputRaw, &parsedAny); err != nil {
		var synErr *json.SyntaxError
		if errors.As(err, &synErr) {
			line, col := byteOffsetToLineCol(inputRaw, synErr.Offset)
			fmt.Fprintf(os.Stderr, "invalid JSON in --input at line %d, column %d (byte offset %d): %v\n", line, col, synErr.Offset, synErr)
		} else {
			fmt.Fprintf(os.Stderr, "invalid JSON in --input: %v\n", err)
		}
		return ExitValidation
	}

	return executeViaTempRunner(absRepo, *env, graphID, runEnvelopeConfig{
		Action:                "run",
		RepoRoot:              absRepo,
		Environment:           *env,
		GraphID:               graphID,
		InputJSON:             json.RawMessage(inputRaw),
		Wait:                  *wait,
		IncludeEvents:         *events,
		FixedClock:            *fixedClock,
		UseDeterministicUUIDs: *deterministicIDs,
		RandomSeed:            *randomSeed,
		AcknowledgeL1DataLoss: *ackL1,
		IdempotencyKey:        *idemKey,
		PrincipalID:           *principalID,
		PrincipalClass:        *principalClass,
	})
}

func cmdApprovalDecide(sub string, args []string) int {
	approve := sub == "approve"
	fs := flag.NewFlagSet("approvals "+sub, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment (default: development)")
	principalID := fs.String("principal", "user:reviewer", "Authenticated approver principal ID")
	principalClass := fs.String("principal-class", "approver", "Authenticated approver principal class")
	bindingDigest := fs.String("binding-digest", "", "Optional explicit approval binding digest for CAS check")
	idemKey := fs.String("idempotency-key", "", "Optional idempotency key (defaults to approval decision key)")
	reason := fs.String("reason", "", "Optional approval/rejection reason")
	resume := fs.Bool("resume", false, "Immediately resume the run after recording the decision")
	events := fs.Bool("events", false, "Include the canonical event stream when --resume is set")
	fixedClock := fs.String("fixed-clock", "", "Optional fixed RFC3339 UTC clock for deterministic tests")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: wayfoundry approvals %s APPROVAL_ID [--repo PATH] [--environment ENV] [--principal ID] [--principal-class CLASS] [--binding-digest DIGEST] [--reason TEXT] [--resume] [--events] [--fixed-clock RFC3339]\n", sub)
		fs.PrintDefaults()
	}

	posArgs, helpRequested, err := parseFlexibleFlags(fs, args)
	if helpRequested {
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
	if *fixedClock != "" {
		if _, err := time.Parse(time.RFC3339Nano, *fixedClock); err != nil {
			fmt.Fprintf(os.Stderr, "invalid --fixed-clock %q (expected RFC3339 UTC timestamp): %v\n", *fixedClock, err)
			return ExitValidation
		}
	}
	approvalID := posArgs[0]
	absRepo, err := filepath.Abs(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	key := *idemKey
	if key == "" {
		key = fmt.Sprintf("cli-%s-%s", sub, approvalID)
	}

	return executeViaTempRunner(absRepo, *env, "", runEnvelopeConfig{
		Action:         "decide_approval",
		RepoRoot:       absRepo,
		Environment:    *env,
		ApprovalID:     approvalID,
		Approve:        approve,
		BindingDigest:  *bindingDigest,
		IdempotencyKey: key,
		Reason:         *reason,
		ResumeNow:      *resume,
		IncludeEvents:  *events,
		FixedClock:     *fixedClock,
		PrincipalID:    *principalID,
		PrincipalClass: *principalClass,
	})
}

func cmdResume(args []string) int {
	fs := flag.NewFlagSet("resume", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment (default: development)")
	events := fs.Bool("events", false, "Include the canonical event stream in output")
	fixedClock := fs.String("fixed-clock", "", "Optional fixed RFC3339 UTC clock for deterministic tests")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry resume RUN_ID [--repo PATH] [--environment ENV] [--events] [--fixed-clock RFC3339]")
		fs.PrintDefaults()
	}

	posArgs, helpRequested, err := parseFlexibleFlags(fs, args)
	if helpRequested {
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
	if *fixedClock != "" {
		if _, err := time.Parse(time.RFC3339Nano, *fixedClock); err != nil {
			fmt.Fprintf(os.Stderr, "invalid --fixed-clock %q (expected RFC3339 UTC timestamp): %v\n", *fixedClock, err)
			return ExitValidation
		}
	}
	runID := posArgs[0]
	absRepo, err := filepath.Abs(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	return executeViaTempRunner(absRepo, *env, "", runEnvelopeConfig{
		Action:        "resume",
		RepoRoot:      absRepo,
		Environment:   *env,
		RunID:         runID,
		IncludeEvents: *events,
		FixedClock:    *fixedClock,
	})
}

func cmdCancel(args []string) int {
	fs := flag.NewFlagSet("cancel", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment (default: development)")
	reason := fs.String("reason", "", "Human reason recorded on the cancellation")
	idempKey := fs.String("idempotency-key", "", "Idempotency key (default: deterministic per-run CLI key)")
	principalID := fs.String("principal", "user:local", "Principal ID performing the cancellation")
	principalClass := fs.String("principal-class", "operator", "Principal class performing the cancellation")
	fixedClock := fs.String("fixed-clock", "", "Optional fixed RFC3339 UTC clock for deterministic tests")
	events := fs.Bool("events", false, "Include the canonical event stream in output")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry cancel RUN_ID [--repo PATH] [--environment ENV] [--principal ID] [--principal-class CLASS] [--reason TEXT] [--idempotency-key KEY] [--fixed-clock RFC3339] [--events]")
		fs.PrintDefaults()
	}

	posArgs, helpRequested, err := parseFlexibleFlags(fs, args)
	if helpRequested {
		fs.Usage()
		return ExitSuccess
	}
	if err != nil {
		return ExitValidation
	}
	if len(posArgs) != 1 {
		fmt.Fprintln(os.Stderr, "expected positional argument RUN_ID")
		fs.Usage()
		return ExitValidation
	}
	var clk engine.Clock
	if *fixedClock != "" {
		t, perr := time.Parse(time.RFC3339Nano, *fixedClock)
		if perr != nil {
			fmt.Fprintf(os.Stderr, "invalid --fixed-clock %q (expected RFC3339 UTC timestamp): %v\n", *fixedClock, perr)
			return ExitValidation
		}
		clk = cliFixedClock{t: t.UTC()}
	}
	runID := posArgs[0]
	absRepo, err := filepath.Abs(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if resolved, err := filepath.EvalSymlinks(absRepo); err == nil {
		absRepo = resolved
	}
	cfg, err := config.Load(config.LoadOptions{
		RepoRoot:     absRepo,
		Environment:  *env,
		IsProduction: *env == "production",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}
	if cfg.Durability == "L1" || cfg.Storage == nil {
		fmt.Fprintln(os.Stderr, "L1 store is process-local and cannot be cancelled out-of-process")
		return ExitValidation
	}
	manifestPath := filepath.Join(absRepo, "internal", "wayfoundrygen", "manifest.gen.json")
	manifestRaw, err := os.ReadFile(manifestPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "compiled manifest not found at %s; run \"wayfoundry compile\" first\n", filepath.Join("internal", "wayfoundrygen", "manifest.gen.json"))
		return ExitCompatibility
	}
	m, err := manifest.ParseAndValidate(manifestRaw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid compiled manifest: %v\n", err)
		return ExitCompatibility
	}
	var st store.Store
	if cfg.Durability == "L3" || cfg.Storage.Metadata.Kind == "postgres" {
		dsn, serr := providers.ResolveSecret(cfg.Storage.Metadata.DSNSecret)
		if serr != nil {
			fmt.Fprintf(os.Stderr, "resolve postgres dsn_secret: %v\n", serr)
			return ExitUnavailable
		}
		artRoot := ""
		if cfg.Storage.Artifacts.Kind == "filesystem" && cfg.Storage.Artifacts.Root != "" {
			artRoot = filepath.Join(absRepo, filepath.FromSlash(cfg.Storage.Artifacts.Root))
		}
		st, err = store.OpenPostgres(context.Background(), store.PostgresOptions{
			DSN:          dsn,
			Schema:       cfg.Storage.Metadata.Schema,
			ArtifactKind: cfg.Storage.Artifacts.Kind,
			ArtifactRoot: artRoot,
			MaxOpenConns: int32(cfg.Storage.Metadata.MaxOpenConns),
		})
	} else {
		dbPath := filepath.Join(absRepo, filepath.FromSlash(cfg.Storage.Metadata.Path))
		artRoot := filepath.Join(absRepo, filepath.FromSlash(cfg.Storage.Artifacts.Root))
		st, err = store.OpenSQLite(dbPath, artRoot, false)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitCodeForStoreError(err)
	}
	defer st.Close()

	eng, err := engine.New(engine.Options{
		Config:            cfg,
		Manifest:          m,
		Registry:          generated.Registry{DefinitionDigest: m.DefinitionDigest},
		Store:             st,
		Clock:             clk,
		SkipRegistryCheck: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitCodeForStoreError(err)
	}
	key := strings.TrimSpace(*idempKey)
	if key == "" {
		key = "cli-cancel-" + runID
	}
	r := strings.TrimSpace(*reason)
	if r == "" {
		r = "cancelled via CLI"
	}
	rec, cerr := eng.CancelRun(runID, config.Principal{
		PrincipalID:          *principalID,
		PrincipalClass:       *principalClass,
		AuthenticationMethod: "local",
		Assurance:            "substantial",
	}, key, r)
	if cerr != nil {
		fmt.Fprintln(os.Stderr, cerr)
		var pe *engine.PublicError
		if errors.As(cerr, &pe) {
			switch pe.Failure.Kind {
			case "validation", "conflict", "not_found":
				return ExitValidation
			case "authentication", "authorization", "approval_required":
				return ExitAuthorization
			case "incompatible_definition":
				return ExitCompatibility
			case "dependency", "unavailable":
				return ExitUnavailable
			default:
				return ExitRunFailure
			}
		}
		return ExitInternal
	}
	evs, _ := st.ListEvents(rec.RunID, 0)
	summary := map[string]any{
		"graph_id":          rec.GraphID,
		"definition_digest": rec.DefinitionDigest,
		"workflow_id":       rec.WorkflowID,
		"run_id":            rec.RunID,
		"status":            rec.Status,
		"event_count":       len(evs),
	}
	if rec.Failure != nil {
		summary["failure"] = rec.Failure
	}
	if len(rec.OutputJSON) > 0 {
		summary["output"] = json.RawMessage(rec.OutputJSON)
	}
	if *events {
		summary["events"] = evs
	}
	writeJSON(summary)
	if rec.Status != "cancelled" {
		fmt.Fprintf(os.Stderr, "cannot cancel run %s: run is already in terminal status %q\n", rec.RunID, rec.Status)
		return ExitValidation
	}
	return ExitSuccess
}

type cliFixedClock struct{ t time.Time }

func (c cliFixedClock) Now() time.Time { return c.t }

func byteOffsetToLineCol(data []byte, offset int64) (int, int) {
	line, col := 1, 1
	if offset < 0 {
		return line, col
	}
	limit := int(offset)
	if limit > len(data) {
		limit = len(data)
	}
	for i := 0; i < limit; i++ {
		if data[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

func cmdWorker(args []string) int {
	fs := flag.NewFlagSet("worker", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Target environment (default: development)")
	workerID := fs.String("worker-id", "", "Optional unique worker identity")
	concurrency := fs.Int("concurrency", 4, "Maximum concurrent runs executed by this worker")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry worker [--repo PATH] [--environment ENV] [--worker-id ID] [--concurrency N] (requires L3 PostgreSQL durability)")
		fs.PrintDefaults()
	}

	posArgs, helpRequested, err := parseFlexibleFlags(fs, args)
	if helpRequested {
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
	absRepo, err := filepath.Abs(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	return executeViaTempRunner(absRepo, *env, "", runEnvelopeConfig{
		Action:            "worker",
		RepoRoot:          absRepo,
		Environment:       *env,
		WorkerID:          *workerID,
		WorkerConcurrency: *concurrency,
	})
}

func executeViaTempRunner(absRepo, env, verifyGraphID string, envCfg runEnvelopeConfig) int {
	if resolved, err := filepath.EvalSymlinks(absRepo); err == nil {
		absRepo = resolved
		envCfg.RepoRoot = resolved
	}
	// Load and validate resolved configuration early so config errors report cleanly.
	resolvedCfg, err := config.Load(config.LoadOptions{
		RepoRoot:     absRepo,
		Environment:  env,
		IsProduction: env == "production",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}

	if resolvedCfg.Durability == "L1" && envCfg.Action == "run" && envCfg.FixedClock != "" {
		envCfg.UseDeterministicUUIDs = true
	}
	if envCfg.Action == "worker" && resolvedCfg.Durability != "L3" {
		fmt.Fprintf(os.Stderr, "WF-PROFILE-005: wayfoundry worker requires an L3 PostgreSQL durability profile (got profile %s)\n", resolvedCfg.Durability)
		return ExitCompatibility
	}

	// Verify compiled manifest exists, is fresh (WF-GENERATOR-006), and (when starting a run) contains the requested graph.
	manifestPath := filepath.Join(absRepo, "internal", "wayfoundrygen", "manifest.gen.json")
	manifestRaw, err := os.ReadFile(manifestPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "compiled manifest not found at %s; run \"wayfoundry compile\" first\n", filepath.Join("internal", "wayfoundrygen", "manifest.gen.json"))
		return ExitCompatibility
	}
	m, err := manifest.ParseAndValidate(manifestRaw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid compiled manifest: %v\n", err)
		return ExitCompatibility
	}
	if _, stale, cerr := compiler.Check(compiler.CompileOptions{RepoRoot: absRepo, Environment: env}); cerr != nil {
		fmt.Fprintln(os.Stderr, cerr)
		return ExitValidation
	} else if len(stale) > 0 {
		for _, s := range stale {
			fmt.Fprintln(os.Stderr, "WF-GENERATOR-006:", s)
		}
		fmt.Fprintln(os.Stderr, `Hint: run "wayfoundry compile" to refresh generated files.`)
		return ExitCompatibility
	}
	if verifyGraphID != "" {
		if _, ok := m.FindGraph(verifyGraphID); !ok {
			fmt.Fprintf(os.Stderr, "graph %q not found in compiled manifest\n", verifyGraphID)
			return ExitValidation
		}
	}

	// Inspect registry.gen.go for required tool adapters and model providers.
	regPath := filepath.Join(absRepo, "internal", "wayfoundrygen", "registry.gen.go")
	adapterFields, providerBindings, err := inspectRegistryBindings(regPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot inspect %s: %v\n", filepath.Join("internal", "wayfoundrygen", "registry.gen.go"), err)
		return ExitCompatibility
	}

	var unsupportedBindings []string
	for _, af := range adapterFields {
		unsupportedBindings = append(unsupportedBindings, "Adapters."+af)
	}
	var autoProviders []providerBinding
	for _, pb := range providerBindings {
		ad := resolvedCfg.Application.ModelProviders[pb.ProviderKey]
		driver := providers.ResolveDriver(pb.ProviderKey, providers.Config{Driver: ad.Driver})
		if providers.HasDriver(driver) {
			autoProviders = append(autoProviders, pb)
		} else {
			unsupportedBindings = append(unsupportedBindings, fmt.Sprintf("Providers.%s (driver %q)", pb.FieldName, driver))
		}
	}
	if len(unsupportedBindings) > 0 {
		fmt.Fprintf(os.Stderr, "wayfoundry %s cannot auto-wire external adapters/providers (%s); invoke your compiled application binary built with wayfoundrygen.Registry (WF-GRAPH-003)\n", envCfg.Action, strings.Join(unsupportedBindings, ", "))
		return ExitValidation
	}

	// Read target module path and any local replace targets from go.mod.
	modPath, localReplaces, err := inspectTargetGoMod(absRepo)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read go.mod: %v\n", err)
		return ExitCompatibility
	}

	// Write invocation parameters to a temporary JSON file.
	cfgFile, err := os.CreateTemp("", "wayfoundry-run-cfg-*.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	cfgPath := cfgFile.Name()
	defer os.Remove(cfgPath)

	if err := json.NewEncoder(cfgFile).Encode(envCfg); err != nil {
		_ = cfgFile.Close()
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if err := cfgFile.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	// Create temporary runner inside absRepo so Go's internal/ visibility rule allows importing internal/wayfoundrygen.
	runnerDir, err := os.MkdirTemp(absRepo, ".wayfoundry-run-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	defer os.RemoveAll(runnerDir)

	runnerSrc := renderTempRunnerSource(modPath, autoProviders)
	if err := os.WriteFile(filepath.Join(runnerDir, "main.go"), []byte(runnerSrc), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	// If target repo has no go.sum and uses local replace directives, supply a temporary go.work
	// inside runnerDir so transitive dependencies resolve using the replaced local module's go.sum
	// without modifying the repo.
	var tempWorkPath string
	if _, statErr := os.Stat(filepath.Join(absRepo, "go.sum")); errors.Is(statErr, os.ErrNotExist) && len(localReplaces) > 0 {
		if wp, werr := createTempGoWork(runnerDir, localReplaces); werr == nil {
			tempWorkPath = wp
		}
	}

	relRunner := "./" + filepath.Base(runnerDir)
	binName := "runner"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	runnerBin := filepath.Join(runnerDir, binName)
	buildCmd := exec.Command("go", "build", "-o", runnerBin, relRunner)
	buildCmd.Dir = absRepo
	buildEnv := withEnv(os.Environ(), "PWD", absRepo)
	if tempWorkPath != "" {
		buildEnv = withEnv(buildEnv, "GOWORK", tempWorkPath)
	}
	buildCmd.Env = buildEnv
	if buildOut, berr := buildCmd.CombinedOutput(); berr != nil {
		if len(buildOut) > 0 {
			_, _ = os.Stderr.Write(buildOut)
		} else {
			fmt.Fprintln(os.Stderr, berr)
		}
		if strings.Contains(string(buildOut), "missing go.sum entry") {
			fmt.Fprintln(os.Stderr, `hint: ensure "github.com/dustinnoe/wayfoundry/wayfoundry/runtime" is imported (e.g. in cmd/<app>/main.go) and run "go mod tidy"`)
		}
		return ExitInternal
	}

	cmd := exec.Command(runnerBin, cfgPath)
	cmd.Dir = absRepo
	cmd.Env = withEnv(os.Environ(), "PWD", absRepo)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	return ExitSuccess
}

func withEnv(base []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(base)+1)
	for _, kv := range base {
		if strings.HasPrefix(kv, prefix) {
			continue
		}
		out = append(out, kv)
	}
	return append(out, prefix+value)
}

func parseFlexibleFlags(fs *flag.FlagSet, args []string) (pos []string, help bool, err error) {
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if a == "-h" || a == "--help" {
			return nil, true, nil
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				flagArgs = append(flagArgs, a)
				continue
			}
			f := fs.Lookup(name)
			if f == nil {
				// Let fs.Parse report the unknown flag error consistently.
				flagArgs = append(flagArgs, a)
				continue
			}
			flagArgs = append(flagArgs, a)
			type boolFlagger interface{ IsBoolFlag() bool }
			if bf, ok := f.Value.(boolFlagger); !ok || !bf.IsBoolFlag() {
				if i+1 < len(args) {
					i++
					flagArgs = append(flagArgs, args[i])
				}
			}
			continue
		}
		pos = append(pos, a)
	}
	if err := fs.Parse(flagArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, true, nil
		}
		return nil, false, err
	}
	pos = append(pos, fs.Args()...)
	return pos, false, nil
}

func readRunInput(path, absRepo string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	raw, err := os.ReadFile(path)
	if err == nil {
		return raw, nil
	}
	if !filepath.IsAbs(path) {
		alt := filepath.Join(absRepo, path)
		if altRaw, altErr := os.ReadFile(alt); altErr == nil {
			return altRaw, nil
		}
	}
	return nil, err
}

func inspectRegistryBindings(registryPath string) (adapterFields []string, providerBindings []providerBinding, err error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, registryPath, nil, 0)
	if err != nil {
		return nil, nil, err
	}
	var providerFields []string
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				continue
			}
			switch ts.Name.Name {
			case "Adapters":
				for _, field := range st.Fields.List {
					for _, n := range field.Names {
						adapterFields = append(adapterFields, n.Name)
					}
				}
			case "Providers":
				for _, field := range st.Fields.List {
					for _, n := range field.Names {
						providerFields = append(providerFields, n.Name)
					}
				}
			}
		}
	}

	// Map Providers.<FieldName> -> exact providerKey from generated.BindModelProvider("<key>", providers.<FieldName>).
	keyByField := make(map[string]string, len(providerFields))
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "BindModelProvider" {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		key, uerr := strconv.Unquote(lit.Value)
		if uerr != nil {
			return true
		}
		argSel, ok := call.Args[1].(*ast.SelectorExpr)
		if !ok {
			return true
		}
		keyByField[argSel.Sel.Name] = key
		return true
	})

	for _, f := range providerFields {
		key := keyByField[f]
		if key == "" {
			key = strings.ToLower(f)
		}
		providerBindings = append(providerBindings, providerBinding{
			FieldName:   f,
			ProviderKey: key,
		})
	}
	return adapterFields, providerBindings, nil
}

func inspectTargetGoMod(absRepo string) (string, []string, error) {
	goModPath := filepath.Join(absRepo, "go.mod")
	raw, err := os.ReadFile(goModPath)
	if err != nil {
		return "", nil, err
	}
	mf, err := modfile.Parse(goModPath, raw, nil)
	if err != nil {
		return "", nil, err
	}
	if mf.Module == nil || mf.Module.Mod.Path == "" {
		return "", nil, errors.New("missing module path in go.mod")
	}
	var localReplaces []string
	seen := map[string]bool{absRepo: true}
	for _, rep := range mf.Replace {
		if rep.New.Version != "" {
			continue
		}
		target := rep.New.Path
		if !filepath.IsAbs(target) {
			target = filepath.Join(absRepo, filepath.FromSlash(target))
		}
		target = filepath.Clean(target)
		if seen[target] {
			continue
		}
		if _, err := os.Stat(filepath.Join(target, "go.mod")); err == nil {
			seen[target] = true
			localReplaces = append(localReplaces, target)
		}
	}
	return mf.Module.Mod.Path, localReplaces, nil
}

func createTempGoWork(runnerDir string, localReplaces []string) (string, error) {
	if resolved, err := filepath.EvalSymlinks(runnerDir); err == nil {
		runnerDir = resolved
	}
	workPath := filepath.Join(runnerDir, "go.work")
	var b strings.Builder
	b.WriteString("go 1.26.0\n\nuse (\n")
	b.WriteString("\t..\n")
	for _, rep := range localReplaces {
		if resolved, err := filepath.EvalSymlinks(rep); err == nil {
			rep = resolved
		}
		rel, err := filepath.Rel(runnerDir, rep)
		if err == nil {
			fmt.Fprintf(&b, "\t%q\n", filepath.ToSlash(rel))
		} else {
			fmt.Fprintf(&b, "\t%q\n", filepath.ToSlash(rep))
		}
	}
	b.WriteString(")\n")
	if err := os.WriteFile(workPath, []byte(b.String()), 0o600); err != nil {
		return "", err
	}
	return workPath, nil
}

func renderTempRunnerSource(modPath string, autoProviders []providerBinding) string {
	providersImport := ""
	var providerInit strings.Builder
	if len(autoProviders) > 0 {
		providersImport = "\n\t\"github.com/dustinnoe/wayfoundry/wayfoundry/model/providers\""
		for _, pb := range autoProviders {
			fmt.Fprintf(&providerInit, "\tif p, perr := providers.BuildFromRepo(cfg.RepoRoot, cfg.Environment, %q); perr != nil {\n", pb.ProviderKey)
			providerInit.WriteString("\t\tfmt.Fprintln(os.Stderr, perr)\n\t\tos.Exit(exitCodeForError(perr))\n\t} else {\n")
			fmt.Fprintf(&providerInit, "\t\tprovs.%s = p\n\t}\n", pb.FieldName)
		}
	}
	return fmt.Sprintf(`package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"%s/internal/wayfoundrygen"%s
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
)

type runnerConfig struct {
	Action                string          `+"`json:\"action\"`"+`
	RepoRoot              string          `+"`json:\"repo_root\"`"+`
	Environment           string          `+"`json:\"environment\"`"+`
	GraphID               string          `+"`json:\"graph_id\"`"+`
	RunID                 string          `+"`json:\"run_id\"`"+`
	InputJSON             json.RawMessage `+"`json:\"input_json\"`"+`
	Wait                  bool            `+"`json:\"wait\"`"+`
	IncludeEvents         bool            `+"`json:\"include_events\"`"+`
	FixedClock            string          `+"`json:\"fixed_clock\"`"+`
	UseDeterministicUUIDs bool            `+"`json:\"use_deterministic_uuids\"`"+`
	RandomSeed            uint64          `+"`json:\"random_seed\"`"+`
	AcknowledgeL1DataLoss bool            `+"`json:\"acknowledge_l1_data_loss\"`"+`
	IdempotencyKey        string          `+"`json:\"idempotency_key\"`"+`
	PrincipalID           string          `+"`json:\"principal_id\"`"+`
	PrincipalClass        string          `+"`json:\"principal_class\"`"+`
	ApprovalID            string          `+"`json:\"approval_id\"`"+`
	Approve               bool            `+"`json:\"approve\"`"+`
	BindingDigest         string          `+"`json:\"binding_digest\"`"+`
	Reason                string          `+"`json:\"reason\"`"+`
	ResumeNow             bool            `+"`json:\"resume_now\"`"+`
	WorkerID              string          `+"`json:\"worker_id\"`"+`
	WorkerConcurrency     int             `+"`json:\"worker_concurrency\"`"+`
}

type waitResult struct {
	GraphID          string                   `+"`json:\"graph_id\"`"+`
	DefinitionDigest string                   `+"`json:\"definition_digest\"`"+`
	WorkflowID       string                   `+"`json:\"workflow_id\"`"+`
	RunID            string                   `+"`json:\"run_id\"`"+`
	Status           string                   `+"`json:\"status\"`"+`
	Output           json.RawMessage          `+"`json:\"output,omitempty\"`"+`
	Failure          any                      `+"`json:\"failure,omitempty\"`"+`
	PendingApprovals []runtime.ApprovalRecord `+"`json:\"pending_approvals,omitempty\"`"+`
	EventCount       int                      `+"`json:\"event_count\"`"+`
	Events           []runtime.EventEnvelope  `+"`json:\"events,omitempty\"`"+`
}

type approvalDecisionResult struct {
	Approval runtime.ApprovalRecord `+"`json:\"approval\"`"+`
	Run      *waitResult            `+"`json:\"run,omitempty\"`"+`
}

func exitCodeForError(err error) int {
	var pe *runtime.PublicError
	if errors.As(err, &pe) {
		switch pe.Failure.Kind {
		case "validation", "conflict", "not_found":
			return 2
		case "authentication", "authorization", "approval_required":
			return 3
		case "incompatible_definition":
			return 4
		case "dependency", "unavailable":
			return 5
		default:
			return 6
		}
	}
	msg := err.Error()
	if strings.Contains(msg, "WF-CONFORMANCE-") || strings.Contains(msg, "WF-GRAPH-") ||
		strings.Contains(msg, "WF-PROFILE-005") || strings.Contains(msg, "unsupported newer store schema") {
		return 4
	}
	if strings.Contains(msg, "WF-PERSIST-009") || strings.Contains(msg, "open sqlite") ||
		strings.Contains(msg, "file is not a database") || strings.Contains(msg, "store locked") ||
		strings.Contains(msg, "database is locked") || strings.Contains(msg, "verify store schema_version") {
		return 5
	}
	if strings.Contains(msg, "WF-PERSIST-008") || strings.Contains(msg, "WF-CONFIG-") {
		return 2
	}
	return 1
}

func writeOut(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func buildRunSummary(rt *runtime.Runtime, runID string, includeEvents bool) (waitResult, error) {
	rec, err := rt.GetRun(runID)
	if err != nil {
		return waitResult{}, err
	}
	evs, _ := rt.StreamEvents(runID, 0)
	res := waitResult{
		GraphID:          rec.GraphID,
		DefinitionDigest: rec.DefinitionDigest,
		WorkflowID:       rec.WorkflowID,
		RunID:            rec.RunID,
		Status:           rec.Status,
		EventCount:       len(evs),
	}
	if rec.Failure != nil {
		res.Failure = rec.Failure
	}
	if len(rec.OutputJSON) > 0 {
		res.Output = json.RawMessage(rec.OutputJSON)
	}
	if rec.Status == "waiting_approval" {
		if apps, aerr := rt.ListReadyApprovals(runID); aerr == nil && len(apps) > 0 {
			res.PendingApprovals = apps
		}
	}
	if includeEvents {
		res.Events = evs
	}
	return res, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "missing runner config path")
		os.Exit(2)
	}
	rawCfg, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var cfg runnerConfig
	if err := json.Unmarshal(rawCfg, &cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	var provs wayfoundrygen.Providers
%s	reg, err := wayfoundrygen.Registry(wayfoundrygen.Adapters{}, provs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCodeForError(err))
	}

	openOpts := runtime.OpenOptions{
		RepoRoot:              cfg.RepoRoot,
		Environment:           cfg.Environment,
		WorkerID:              cfg.WorkerID,
		Registry:              reg,
		ContractSchemas:       wayfoundrygen.ContractSchemas,
		PromptTemplates:       wayfoundrygen.PromptTemplates,
		RandomSeed:            cfg.RandomSeed,
		AcknowledgeL1DataLoss: cfg.AcknowledgeL1DataLoss,
	}
	if cfg.FixedClock != "" {
		t, perr := time.Parse(time.RFC3339Nano, cfg.FixedClock)
		if perr != nil {
			fmt.Fprintln(os.Stderr, perr)
			os.Exit(2)
		}
		t = t.UTC()
		openOpts.Clock = &runtime.FixedClock{Current: t}
		if cfg.UseDeterministicUUIDs {
			openOpts.UUIDs = runtime.NewDeterministicUUIDs(t)
		}
	}

	rt, err := runtime.Open(openOpts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCodeForError(err))
	}
	defer func() {
		_ = rt.Shutdown(context.Background())
	}()

	switch cfg.Action {
	case "decide_approval":
		digest := cfg.BindingDigest
		if digest == "" {
			apps, lerr := rt.ListReadyApprovals("")
			if lerr == nil {
				for _, ap := range apps {
					if ap.ApprovalID == cfg.ApprovalID {
						digest = ap.BindingDigest
						break
					}
				}
			}
		}
		ap, derr := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
			ApprovalID:     cfg.ApprovalID,
			Approve:        cfg.Approve,
			BindingDigest:  digest,
			IdempotencyKey: cfg.IdempotencyKey,
			Reason:         cfg.Reason,
			ResumeNow:      cfg.ResumeNow,
			Principal: runtime.Principal{
				PrincipalID:          cfg.PrincipalID,
				PrincipalClass:       cfg.PrincipalClass,
				AuthenticationMethod: "oidc",
				Assurance:            "high",
			},
		})
		if derr != nil {
			fmt.Fprintln(os.Stderr, derr)
			os.Exit(exitCodeForError(derr))
		}
		out := approvalDecisionResult{Approval: ap}
		if cfg.ResumeNow {
			if summary, serr := buildRunSummary(rt, ap.RunID, cfg.IncludeEvents); serr == nil {
				out.Run = &summary
			}
		}
		writeOut(out)
		if out.Run != nil && out.Run.Status != "succeeded" && out.Run.Status != "empty" && out.Run.Status != "waiting_approval" {
			os.Exit(6)
		}

	case "worker":
		sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		werr := rt.RunWorker(sigCtx, runtime.WorkerOptions{
			WorkerID:          cfg.WorkerID,
			MaxConcurrentRuns: cfg.WorkerConcurrency,
		})
		if werr != nil && !errors.Is(werr, context.Canceled) {
			fmt.Fprintln(os.Stderr, werr)
			os.Exit(exitCodeForError(werr))
		}

	case "cancel":
		rec, cerr := rt.CancelRun(cfg.RunID, runtime.Principal{
			PrincipalID:          cfg.PrincipalID,
			PrincipalClass:       cfg.PrincipalClass,
			AuthenticationMethod: "local",
			Assurance:            "substantial",
		}, cfg.IdempotencyKey, cfg.Reason)
		if cerr != nil {
			fmt.Fprintln(os.Stderr, cerr)
			os.Exit(exitCodeForError(cerr))
		}
		summary, serr := buildRunSummary(rt, rec.RunID, cfg.IncludeEvents)
		if serr != nil {
			fmt.Fprintln(os.Stderr, serr)
			os.Exit(1)
		}
		writeOut(summary)

	case "resume":
		if preRec, perr := rt.GetRun(cfg.RunID); perr == nil {
			switch preRec.Status {
			case "succeeded", "empty", "failed", "partially_completed", "outcome_unknown", "cancelled":
				fmt.Fprintf(os.Stderr, "run %%s is already in terminal status %%q and cannot be resumed (returning recorded terminal result; start a new run to re-execute)\n", preRec.RunID, preRec.Status)
			}
		}
		rec, rerr := rt.ResumeRun(context.Background(), cfg.RunID)
		if rerr != nil {
			fmt.Fprintln(os.Stderr, rerr)
			os.Exit(exitCodeForError(rerr))
		}
		summary, serr := buildRunSummary(rt, rec.RunID, cfg.IncludeEvents)
		if serr != nil {
			fmt.Fprintln(os.Stderr, serr)
			os.Exit(1)
		}
		writeOut(summary)
		if summary.Status != "succeeded" && summary.Status != "empty" && summary.Status != "waiting_approval" {
			os.Exit(6)
		}

	default:
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID:        cfg.GraphID,
			InputJSON:      cfg.InputJSON,
			IdempotencyKey: cfg.IdempotencyKey,
			Principal: runtime.Principal{
				PrincipalID:          cfg.PrincipalID,
				PrincipalClass:       cfg.PrincipalClass,
				AuthenticationMethod: "local",
				Assurance:            "substantial",
			},
			Wait: cfg.Wait,
		})
		if err != nil && resp.RunID == "" {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(exitCodeForError(err))
		}
		if !cfg.Wait {
			writeOut(resp)
			return
		}
		summary, serr := buildRunSummary(rt, resp.RunID, cfg.IncludeEvents)
		if serr != nil {
			fmt.Fprintln(os.Stderr, serr)
			os.Exit(1)
		}
		writeOut(summary)
		if summary.Status != "succeeded" && summary.Status != "empty" && summary.Status != "waiting_approval" {
			os.Exit(6)
		}
	}
}
`, modPath, providersImport, providerInit.String())
}
