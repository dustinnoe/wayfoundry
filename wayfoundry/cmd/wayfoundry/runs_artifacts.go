package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
)

type runListEntry struct {
	RunID            string           `json:"run_id"`
	WorkflowID       string           `json:"workflow_id"`
	GraphID          string           `json:"graph_id"`
	Status           string           `json:"status"`
	Environment      string           `json:"environment"`
	CreatedAt        string           `json:"created_at"`
	StartedAt        *string          `json:"started_at,omitempty"`
	CompletedAt      *string          `json:"completed_at,omitempty"`
	DefinitionDigest string           `json:"definition_digest"`
	BuildID          string           `json:"build_id,omitempty"`
	LastSequence     int64            `json:"last_sequence"`
	Failure          *cap.FailureData `json:"failure,omitempty"`
}

func isValidRunStatusFilter(s string) bool {
	switch s {
	case "queued", "running", "waiting_approval", "suspended",
		"succeeded", "empty", "failed", "partially_completed", "outcome_unknown", "cancelled":
		return true
	default:
		return false
	}
}

func cmdRuns(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry runs list [--repo PATH] [--environment ENV] [--status STATUS] [--active] [--graph GRAPH_ID] [--limit N] [--format json|table]")
		if len(args) == 0 {
			return ExitValidation
		}
		return ExitSuccess
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "list":
		return cmdRunsList(rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown runs subcommand %q (expected list)\n", sub)
		return ExitValidation
	}
}

func cmdRunsList(args []string) int {
	fs := flag.NewFlagSet("runs list", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment (filters runs to this environment when explicitly passed)")
	status := fs.String("status", "", "Filter by run status (e.g. running, waiting_approval, succeeded, failed, cancelled)")
	activeOnly := fs.Bool("active", false, "Filter to non-terminal runs (queued, running, waiting_approval, suspended)")
	graph := fs.String("graph", "", "Filter by exact graph ID")
	limit := fs.Int("limit", 50, "Maximum number of runs to display (0 for all)")
	format := fs.String("format", "json", "Output format: json|table")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry runs list [--repo PATH] [--environment ENV] [--status STATUS] [--active] [--graph GRAPH_ID] [--limit N] [--format json|table]")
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
	if len(posArgs) > 0 {
		fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
		fs.Usage()
		return ExitValidation
	}
	envExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "environment" {
			envExplicit = true
		}
	})
	if *format != "json" && *format != "table" {
		fmt.Fprintf(os.Stderr, "unsupported format %q (expected json or table)\n", *format)
		return ExitValidation
	}
	if *limit < 0 {
		fmt.Fprintf(os.Stderr, "invalid --limit %d (must be >= 0)\n", *limit)
		return ExitValidation
	}
	statusFilter := strings.TrimSpace(*status)
	if statusFilter != "" && !isValidRunStatusFilter(statusFilter) {
		fmt.Fprintf(os.Stderr, "invalid --status %q\n", statusFilter)
		return ExitValidation
	}
	if *activeOnly && statusFilter != "" && store.IsTerminalRunStatus(statusFilter) {
		fmt.Fprintf(os.Stderr, "conflicting filters: --active cannot be combined with terminal --status %q\n", statusFilter)
		return ExitValidation
	}
	graphFilter := strings.TrimSpace(*graph)
	envFilter := ""
	if envExplicit {
		envFilter = strings.TrimSpace(*env)
	}

	st, err := openReadOnlyStore(*repo, *env)
	if err != nil {
		if errors.Is(err, store.ErrStoreNotInitialized) {
			if *format == "table" {
				tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
				fmt.Fprintln(tw, "RUN_ID\tGRAPH_ID\tENVIRONMENT\tSTATUS\tCREATED_AT\tCOMPLETED_AT\tSEQ")
				_ = tw.Flush()
				return ExitSuccess
			}
			return writeJSON([]runListEntry{})
		}
		fmt.Fprintln(os.Stderr, err)
		return exitCodeForStoreError(err)
	}
	defer st.Close()

	runs, err := st.ListRuns()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	filtered := make([]runListEntry, 0, len(runs))
	for _, r := range runs {
		if envFilter != "" && r.Environment != envFilter {
			continue
		}
		if *activeOnly && store.IsTerminalRunStatus(r.Status) {
			continue
		}
		if statusFilter != "" && r.Status != statusFilter {
			continue
		}
		if graphFilter != "" && r.GraphID != graphFilter {
			continue
		}
		filtered = append(filtered, runListEntry{
			RunID:            r.RunID,
			WorkflowID:       r.WorkflowID,
			GraphID:          r.GraphID,
			Status:           r.Status,
			Environment:      r.Environment,
			CreatedAt:        r.CreatedAt,
			StartedAt:        r.StartedAt,
			CompletedAt:      r.CompletedAt,
			DefinitionDigest: r.DefinitionDigest,
			BuildID:          r.BuildID,
			LastSequence:     r.LastSequence,
			Failure:          r.Failure,
		})
	}
	// Sort newest-first deterministically by CreatedAt desc, then RunID desc.
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].CreatedAt != filtered[j].CreatedAt {
			return filtered[i].CreatedAt > filtered[j].CreatedAt
		}
		return filtered[i].RunID > filtered[j].RunID
	})
	if *limit > 0 && len(filtered) > *limit {
		filtered = filtered[:*limit]
	}

	if *format == "table" {
		tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "RUN_ID\tGRAPH_ID\tENVIRONMENT\tSTATUS\tCREATED_AT\tCOMPLETED_AT\tSEQ")
		for _, r := range filtered {
			completed := "-"
			if r.CompletedAt != nil && *r.CompletedAt != "" {
				completed = *r.CompletedAt
			}
			envCol := r.Environment
			if envCol == "" {
				envCol = "-"
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
				r.RunID, r.GraphID, envCol, r.Status, r.CreatedAt, completed, r.LastSequence)
		}
		_ = tw.Flush()
		return ExitSuccess
	}
	return writeJSON(filtered)
}

func cmdArtifacts(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintln(os.Stderr, `usage: wayfoundry artifacts <list|get> [flags]

Subcommands:
  list  List committed run-owned artifacts
        wayfoundry artifacts list [--run RUN_ID] [--repo PATH] [--environment ENV] [--format json|table]
  get   Verify SHA-256 digest and retrieve an artifact payload
        wayfoundry artifacts get ARTIFACT_ID [--version N] [--run RUN_ID] [--out PATH] [--principal ID] [--principal-class CLASS] [--repo PATH] [--environment ENV]`)
		if len(args) == 0 {
			return ExitValidation
		}
		return ExitSuccess
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "list":
		return cmdArtifactsList(rest)
	case "get":
		return cmdArtifactsGet(rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown artifacts subcommand %q (expected list or get)\n", sub)
		return ExitValidation
	}
}

func cmdArtifactsList(args []string) int {
	fs := flag.NewFlagSet("artifacts list", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	runID := fs.String("run", "", "Filter artifacts to a specific run ID (lists across all runs if omitted)")
	format := fs.String("format", "json", "Output format: json|table")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry artifacts list [--run RUN_ID] [--repo PATH] [--environment ENV] [--format json|table]")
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
	if len(posArgs) > 0 {
		fmt.Fprintf(os.Stderr, "unexpected argument %q\n", posArgs[0])
		fs.Usage()
		return ExitValidation
	}
	if *format != "json" && *format != "table" {
		fmt.Fprintf(os.Stderr, "unsupported format %q (expected json or table)\n", *format)
		return ExitValidation
	}

	st, err := openReadOnlyStore(*repo, *env)
	if err != nil {
		if errors.Is(err, store.ErrStoreNotInitialized) {
			if strings.TrimSpace(*runID) != "" {
				fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", strings.TrimSpace(*runID))
				return ExitValidation
			}
			if *format == "table" {
				tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
				fmt.Fprintln(tw, "ARTIFACT_ID\tVER\tROLE\tMEDIA_TYPE\tSIZE\tSENSITIVITY\tRUN_ID")
				_ = tw.Flush()
				return ExitSuccess
			}
			return writeJSON([]cap.ArtifactRefData{})
		}
		fmt.Fprintln(os.Stderr, err)
		return exitCodeForStoreError(err)
	}
	defer st.Close()

	out := make([]cap.ArtifactRefData, 0)
	if strings.TrimSpace(*runID) != "" {
		if _, err := st.GetRun(*runID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				fmt.Fprintf(os.Stderr, "RUN_NOT_FOUND (not_found): run %q not found\n", strings.TrimSpace(*runID))
				return ExitValidation
			}
			fmt.Fprintln(os.Stderr, err)
			return ExitValidation
		}
		arts, err := st.ListArtifacts(*runID)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		out = append(out, arts...)
	} else {
		runs, err := st.ListRuns()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		for _, r := range runs {
			arts, err := st.ListArtifacts(r.RunID)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return ExitInternal
			}
			out = append(out, arts...)
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].CreatedAt != out[j].CreatedAt {
				return out[i].CreatedAt > out[j].CreatedAt
			}
			if out[i].ArtifactID != out[j].ArtifactID {
				return out[i].ArtifactID < out[j].ArtifactID
			}
			return out[i].Version < out[j].Version
		})
	}

	if *format == "table" {
		tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "ARTIFACT_ID\tVER\tROLE\tMEDIA_TYPE\tSIZE\tSENSITIVITY\tRUN_ID")
		for _, a := range out {
			fmt.Fprintf(tw, "%s\t%d\t%s\t%s\t%d\t%s\t%s\n",
				a.ArtifactID, a.Version, a.LogicalRole, a.MediaType, a.SizeBytes, a.SensitivityClassification, a.CreatedBy.RunID)
		}
		_ = tw.Flush()
		return ExitSuccess
	}
	return writeJSON(out)
}

func cmdArtifactsGet(args []string) int {
	fs := flag.NewFlagSet("artifacts get", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment")
	runID := fs.String("run", "", "Optional run ID to verify ownership")
	version := fs.Int64("version", 1, "Artifact version")
	outPath := fs.String("out", "", "Write verified artifact bytes to PATH (writes to stdout if omitted)")
	maxBytes := fs.Uint64("max-bytes", 64*1024*1024, "Maximum verified byte size to read")
	principalID := fs.String("principal", "", "Principal ID (required to read restricted artifacts)")
	principalClass := fs.String("principal-class", "", "Principal class (approver|auditor|admin; required to read restricted artifacts)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry artifacts get ARTIFACT_ID [--version N] [--run RUN_ID] [--out PATH] [--max-bytes N] [--principal ID] [--principal-class CLASS] [--repo PATH] [--environment ENV]")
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
	if *version < 1 {
		fmt.Fprintf(os.Stderr, "invalid --version %d (must be >= 1)\n", *version)
		return ExitValidation
	}
	if *maxBytes == 0 {
		fmt.Fprintln(os.Stderr, "invalid --max-bytes 0 (must be > 0)")
		return ExitValidation
	}
	artifactID := strings.TrimSpace(posArgs[0])

	st, err := openReadOnlyStore(*repo, *env)
	if err != nil {
		if errors.Is(err, store.ErrStoreNotInitialized) {
			fmt.Fprintf(os.Stderr, "ARTIFACT_NOT_FOUND (not_found): artifact %q (version %d) not found\n", artifactID, *version)
			return ExitValidation
		}
		fmt.Fprintln(os.Stderr, err)
		return exitCodeForStoreError(err)
	}
	defer st.Close()

	raw, meta, err := st.ReadArtifact(artifactID, *version, "", *maxBytes)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fmt.Fprintf(os.Stderr, "ARTIFACT_NOT_FOUND (not_found): artifact %q (version %d) not found\n", artifactID, *version)
			return ExitValidation
		}
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if strings.TrimSpace(*runID) != "" && meta.CreatedBy.RunID != strings.TrimSpace(*runID) {
		fmt.Fprintf(os.Stderr, "artifact %s belongs to run %s, not %s\n", artifactID, meta.CreatedBy.RunID, strings.TrimSpace(*runID))
		return ExitValidation
	}
	if meta.SensitivityClassification == "restricted" && !isAuthorizedForRestrictedArtifact(*principalID, *principalClass) {
		fmt.Fprintf(os.Stderr, "WF-ARTIFACT-005: artifact %s has sensitivity \"restricted\"; pass authorized --principal and --principal-class (approver|auditor|admin) to download restricted bytes\n", artifactID)
		return ExitAuthorization
	}

	if strings.TrimSpace(*outPath) != "" {
		absOut, err := filepath.Abs(*outPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		if err := os.MkdirAll(filepath.Dir(absOut), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		if err := os.WriteFile(absOut, raw, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ExitInternal
		}
		return writeJSON(map[string]any{
			"artifact_id": meta.ArtifactID,
			"version":     meta.Version,
			"run_id":      meta.CreatedBy.RunID,
			"media_type":  meta.MediaType,
			"size_bytes":  meta.SizeBytes,
			"digest":      meta.Digest,
			"output_path": absOut,
		})
	}
	if _, err := os.Stdout.Write(raw); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	return ExitSuccess
}
