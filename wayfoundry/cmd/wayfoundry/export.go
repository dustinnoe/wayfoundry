package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/engine"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
)

type exportedFile struct {
	Name string
	Data []byte
}

// exportedOperationRecord serializes arguments_json and outcome_output_json as decoded JSON
// rather than Go []byte base64 strings while preserving SQLite storage compatibility.
type exportedOperationRecord struct {
	OperationID       string           `json:"operation_id"`
	RunID             string           `json:"run_id"`
	GraphInstanceID   string           `json:"graph_instance_id"`
	NodeAttemptID     string           `json:"node_attempt_id"`
	GraphID           string           `json:"graph_id"`
	NodeID            string           `json:"node_id"`
	ToolID            string           `json:"tool_id"`
	ArgumentsJSON     any              `json:"arguments_json"`
	ArgumentsDigest   string           `json:"arguments_digest"`
	Effects           []string         `json:"effects"`
	Scopes            []string         `json:"scopes"`
	RetryPolicy       string           `json:"retry_policy"`
	IdempotencyKey    string           `json:"idempotency_key,omitempty"`
	IdempotencyDigest string           `json:"idempotency_digest,omitempty"`
	Status            string           `json:"status"`
	Attempt           uint32           `json:"attempt"`
	FirstStartedAt    string           `json:"first_started_at,omitempty"`
	ReconcileAttempts uint32           `json:"reconcile_attempts,omitempty"`
	ApprovalID        *string          `json:"approval_id"`
	WaiverRuleID      string           `json:"waiver_rule_id,omitempty"`
	OutcomeID         string           `json:"outcome_id,omitempty"`
	OutcomeStatus     string           `json:"outcome_status,omitempty"`
	OutcomeOutputJSON any              `json:"outcome_output_json,omitempty"`
	Failure           *cap.FailureData `json:"failure,omitempty"`
}

func decodeRawOrString(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	if json.Valid(b) {
		return json.RawMessage(b)
	}
	return string(b)
}

func toExportedOperations(ops []store.OperationRecord) []exportedOperationRecord {
	out := make([]exportedOperationRecord, 0, len(ops))
	for _, op := range ops {
		out = append(out, exportedOperationRecord{
			OperationID:       op.OperationID,
			RunID:             op.RunID,
			GraphInstanceID:   op.GraphInstanceID,
			NodeAttemptID:     op.NodeAttemptID,
			GraphID:           op.GraphID,
			NodeID:            op.NodeID,
			ToolID:            op.ToolID,
			ArgumentsJSON:     decodeRawOrString(op.ArgumentsJSON),
			ArgumentsDigest:   op.ArgumentsDigest,
			Effects:           op.Effects,
			Scopes:            op.Scopes,
			RetryPolicy:       op.RetryPolicy,
			IdempotencyKey:    op.IdempotencyKey,
			IdempotencyDigest: op.IdempotencyDigest,
			Status:            op.Status,
			Attempt:           op.Attempt,
			FirstStartedAt:    op.FirstStartedAt,
			ReconcileAttempts: op.ReconcileAttempts,
			ApprovalID:        op.ApprovalID,
			WaiverRuleID:      op.WaiverRuleID,
			OutcomeID:         op.OutcomeID,
			OutcomeStatus:     op.OutcomeStatus,
			OutcomeOutputJSON: decodeRawOrString(op.OutcomeOutputJSON),
			Failure:           op.Failure,
		})
	}
	return out
}

func cmdExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	repo := fs.String("repo", ".", "Repository root")
	env := fs.String("environment", "", "Environment for store lookup")
	outPath := fs.String("out", "", "Destination directory or archive path (.zip, .tar.gz, .tgz)")
	format := fs.String("format", "", "Output format: dir|zip|tar.gz (auto-detected from --out extension if omitted)")
	includeArtifacts := fs.Bool("include-artifacts", false, "Include SHA-256-verified artifact payload files under artifacts/")
	principalID := fs.String("principal", "", "Optional principal ID for authorizing restricted artifact export")
	principalClass := fs.String("principal-class", "", "Optional principal class (e.g. approver, auditor, admin) for restricted artifact export")
	allowMismatch := fs.Bool("allow-manifest-mismatch", false, "Allow exporting a historical run whose graph_definition_digest differs from current manifest")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: wayfoundry export RUN_ID --out PATH [--repo PATH] [--environment ENV] [--format dir|zip|tar.gz] [--include-artifacts] [--principal ID] [--principal-class CLASS] [--allow-manifest-mismatch]")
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
	if len(posArgs) != 1 || strings.TrimSpace(*outPath) == "" {
		if strings.TrimSpace(*outPath) == "" {
			fmt.Fprintln(os.Stderr, "missing required flag --out")
		} else {
			fmt.Fprintln(os.Stderr, "expected positional argument RUN_ID")
		}
		fs.Usage()
		return ExitValidation
	}
	runID := strings.TrimSpace(posArgs[0])
	resolvedFormat, err := resolveExportFormat(*format, *outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitValidation
	}

	// Read and validate compiled manifest.
	mPath := filepath.Join(*repo, "internal", "wayfoundrygen", "manifest.gen.json")
	manifestRaw, err := os.ReadFile(mPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "compiled manifest not found at %s; run \"wayfoundry compile\" first: %v\n", mPath, err)
		return ExitCompatibility
	}
	m, err := manifest.ParseAndValidate(manifestRaw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid compiled manifest: %v\n", err)
		return ExitCompatibility
	}

	// Open L2 store strictly read-only.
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
	manifestMismatch := false
	manifestMismatchReason := ""
	if _, ok := m.FindGraph(rRec.GraphID); !ok {
		manifestMismatch = true
		manifestMismatchReason = fmt.Sprintf("graph %q for run %s is absent from current manifest", rRec.GraphID, rRec.RunID)
		if !*allowMismatch {
			fmt.Fprintf(os.Stderr, "WF-INSPECT-003: %s (pass --allow-manifest-mismatch to override)\n", manifestMismatchReason)
			return ExitCompatibility
		}
	} else if derr := checkRunManifestDigestCompat(rRec, m); derr != nil {
		manifestMismatch = true
		manifestMismatchReason = derr.Error()
		if !*allowMismatch {
			fmt.Fprintf(os.Stderr, "WF-INSPECT-003: %v; export before upgrading or pass --allow-manifest-mismatch\n", derr)
			return ExitCompatibility
		}
	}
	evs, err := st.ListEvents(runID, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if evs == nil {
		evs = []store.EventEnvelope{}
	}
	apps, err := st.ListApprovals(runID, false)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if apps == nil {
		apps = []store.ApprovalRecord{}
	}
	ops, err := st.ListOperations(runID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if ops == nil {
		ops = []store.OperationRecord{}
	}
	outs, err := st.ListToolOutcomes(runID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}
	if outs == nil {
		outs = []store.ToolOutcomeRecord{}
	}
	arts, err := st.ListArtifacts(runID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	proj, err := engine.BuildProjection(rRec.RunID, rRec, evs, apps, outs, arts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	manifestOut := append([]byte(nil), manifestRaw...)
	if len(manifestOut) > 0 && manifestOut[len(manifestOut)-1] != '\n' {
		manifestOut = append(manifestOut, '\n')
	}

	files := []exportedFile{
		{Name: "manifest.json", Data: manifestOut},
	}
	for _, item := range []struct {
		name string
		val  any
	}{
		{"events.json", evs},
		{"run-projection.json", proj},
		{"approvals.json", apps},
		{"operations.json", toExportedOperations(ops)},
		{"tool-outcomes.json", outs},
	} {
		data, merr := marshalPrettyJSON(item.val)
		if merr != nil {
			fmt.Fprintln(os.Stderr, merr)
			return ExitInternal
		}
		files = append(files, exportedFile{Name: item.name, Data: data})
	}
	if manifestMismatch {
		metaBytes, merr := marshalPrettyJSON(map[string]any{
			"run_id":                    rRec.RunID,
			"run_graph_id":              rRec.GraphID,
			"run_definition_digest":     rRec.DefinitionDigest,
			"run_graph_def_digest":      rRec.GraphDefinitionDigest,
			"current_definition_digest": m.DefinitionDigest,
			"manifest_mismatch":         true,
			"manifest_mismatch_reason":  manifestMismatchReason,
		})
		if merr != nil {
			fmt.Fprintln(os.Stderr, merr)
			return ExitInternal
		}
		files = append(files, exportedFile{Name: "export-meta.json", Data: metaBytes})
	}
	hasFailure := false
	if rRec.Failure != nil {
		data, merr := marshalPrettyJSON(rRec.Failure)
		if merr != nil {
			fmt.Fprintln(os.Stderr, merr)
			return ExitInternal
		}
		files = append(files, exportedFile{Name: "failure.json", Data: data})
		hasFailure = true
	}
	exportedArtifacts := 0
	if *includeArtifacts {
		if arts == nil {
			arts = []cap.ArtifactRefData{}
		}
		idxData, merr := marshalPrettyJSON(arts)
		if merr != nil {
			fmt.Fprintln(os.Stderr, merr)
			return ExitInternal
		}
		files = append(files, exportedFile{Name: "artifacts.json", Data: idxData})
		const maxExportArtifactBytes uint64 = 64 * 1024 * 1024
		for _, a := range arts {
			if a.SensitivityClassification == "restricted" && !isAuthorizedForRestrictedArtifact(*principalID, *principalClass) {
				redacted, _ := marshalPrettyJSON(map[string]any{
					"artifact_id": a.ArtifactID,
					"version":     a.Version,
					"sensitivity": a.SensitivityClassification,
					"redacted":    true,
					"reason":      "WF-ARTIFACT-005: restricted artifact bytes omitted (pass authorized --principal and --principal-class to include)",
				})
				name := fmt.Sprintf("artifacts/%s_v%d.redacted.json", a.ArtifactID, a.Version)
				files = append(files, exportedFile{Name: name, Data: redacted})
				continue
			}
			raw, _, rerr := st.ReadArtifact(a.ArtifactID, a.Version, a.Digest, maxExportArtifactBytes)
			if rerr != nil {
				fmt.Fprintf(os.Stderr, "failed to read verified artifact %s (v%d): %v\n", a.ArtifactID, a.Version, rerr)
				return ExitInternal
			}
			ext := artifactFileExtension(a.MediaType)
			name := fmt.Sprintf("artifacts/%s_v%d%s", a.ArtifactID, a.Version, ext)
			files = append(files, exportedFile{Name: name, Data: raw})
			exportedArtifacts++
		}
	}

	absOut, err := filepath.Abs(*outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	switch resolvedFormat {
	case "dir":
		if info, serr := os.Stat(absOut); serr == nil && !info.IsDir() {
			fmt.Fprintf(os.Stderr, "invalid --out %q: path already exists and is not a directory (use --format zip or choose a directory path)\n", *outPath)
			return ExitValidation
		}
		err = writeBundleDir(absOut, files)
	case "zip":
		err = writeBundleZip(absOut, files)
	case "tar.gz":
		err = writeBundleTarGz(absOut, files)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitInternal
	}

	fileNames := make([]string, 0, len(files))
	for _, f := range files {
		fileNames = append(fileNames, f.Name)
	}
	summaryOut := map[string]any{
		"run_id":                  rRec.RunID,
		"workflow_id":             rRec.WorkflowID,
		"graph_id":                rRec.GraphID,
		"status":                  rRec.Status,
		"definition_digest":       rRec.DefinitionDigest,
		"format":                  resolvedFormat,
		"output_path":             absOut,
		"files":                   fileNames,
		"event_count":             len(evs),
		"approval_count":          len(apps),
		"operation_count":         len(ops),
		"tool_outcome_count":      len(outs),
		"artifact_count":          len(arts),
		"exported_artifact_count": exportedArtifacts,
		"has_failure":             hasFailure,
	}
	if manifestMismatch {
		summaryOut["manifest_mismatch"] = true
		summaryOut["manifest_mismatch_reason"] = manifestMismatchReason
	}
	return writeJSON(summaryOut)
}

func artifactFileExtension(mediaType string) string {
	mt := strings.ToLower(strings.TrimSpace(mediaType))
	switch {
	case mt == "application/json" || strings.HasSuffix(mt, "+json"):
		return ".json"
	case strings.HasPrefix(mt, "text/plain"):
		return ".txt"
	case mt == "text/markdown":
		return ".md"
	case mt == "text/csv":
		return ".csv"
	default:
		return ".bin"
	}
}

func resolveExportFormat(explicit, outPath string) (string, error) {
	f := strings.ToLower(strings.TrimSpace(explicit))
	if f == "" {
		lower := strings.ToLower(strings.TrimSpace(outPath))
		switch {
		case strings.HasSuffix(lower, ".zip"):
			return "zip", nil
		case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
			return "tar.gz", nil
		default:
			return "dir", nil
		}
	}
	switch f {
	case "dir", "directory":
		return "dir", nil
	case "zip":
		return "zip", nil
	case "tar.gz", "tgz":
		return "tar.gz", nil
	default:
		return "", fmt.Errorf("unsupported export format %q (expected dir, zip, or tar.gz)", explicit)
	}
}

func marshalPrettyJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeBundleDir(dir string, files []exportedFile) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create export directory: %w", err)
	}
	for _, f := range files {
		target := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create parent dir for %s: %w", f.Name, err)
		}
		if err := os.WriteFile(target, f.Data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", f.Name, err)
		}
	}
	return nil
}

func writeBundleZip(zipPath string, files []exportedFile) error {
	if err := os.MkdirAll(filepath.Dir(zipPath), 0o755); err != nil {
		return fmt.Errorf("create export parent dir: %w", err)
	}
	out, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("create zip archive: %w", err)
	}
	zw := zip.NewWriter(out)
	fixedTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, f := range files {
		hdr := &zip.FileHeader{
			Name:     f.Name,
			Method:   zip.Deflate,
			Modified: fixedTime,
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = zw.Close()
			_ = out.Close()
			return fmt.Errorf("zip header %s: %w", f.Name, err)
		}
		if _, err := w.Write(f.Data); err != nil {
			_ = zw.Close()
			_ = out.Close()
			return fmt.Errorf("zip write %s: %w", f.Name, err)
		}
	}
	if err := zw.Close(); err != nil {
		_ = out.Close()
		return fmt.Errorf("finalize zip: %w", err)
	}
	return out.Close()
}

func writeBundleTarGz(tarPath string, files []exportedFile) error {
	if err := os.MkdirAll(filepath.Dir(tarPath), 0o755); err != nil {
		return fmt.Errorf("create export parent dir: %w", err)
	}
	out, err := os.Create(tarPath)
	if err != nil {
		return fmt.Errorf("create tar.gz archive: %w", err)
	}
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	fixedTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, f := range files {
		hdr := &tar.Header{
			Name:    f.Name,
			Mode:    0o644,
			Size:    int64(len(f.Data)),
			ModTime: fixedTime,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			_ = tw.Close()
			_ = gz.Close()
			_ = out.Close()
			return fmt.Errorf("tar header %s: %w", f.Name, err)
		}
		if _, err := tw.Write(f.Data); err != nil {
			_ = tw.Close()
			_ = gz.Close()
			_ = out.Close()
			return fmt.Errorf("tar write %s: %w", f.Name, err)
		}
	}
	if err := tw.Close(); err != nil {
		_ = gz.Close()
		_ = out.Close()
		return fmt.Errorf("finalize tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		_ = out.Close()
		return fmt.Errorf("finalize gzip: %w", err)
	}
	return out.Close()
}
