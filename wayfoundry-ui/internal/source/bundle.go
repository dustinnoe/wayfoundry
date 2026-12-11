package source

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const maxBundleFileBytes = 64 << 20 // 64 MiB safety cap per archive entry

var knownBundleFiles = map[string]bool{
	"manifest.json":       true,
	"events.json":         true,
	"run-projection.json": true,
	"approvals.json":      true,
	"operations.json":     true,
	"tool-outcomes.json":  true,
	"failure.json":        true,
}

// BundleSource reads canonical JSON artifacts from a local directory or archive
// (.zip, .tar.gz, .tgz) containing manifest.json, events.json, run-projection.json,
// plus optional approvals.json, operations.json, tool-outcomes.json, and failure.json.
type BundleSource struct {
	dir        string // directory path (empty for archive-backed bundles)
	sourcePath string // directory or archive path
	name       string
	hasFailure bool
	files      map[string][]byte // populated for archive-backed bundles
}

func isBundleArchivePath(p string) bool {
	lower := strings.ToLower(strings.TrimSpace(p))
	return strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz")
}

// NewBundleSource validates that path exists (as a directory or supported archive)
// and contains readable, syntactically valid manifest.json, events.json, and
// run-projection.json files (plus any optional governance/failure files present).
func NewBundleSource(bundlePath string) (*BundleSource, error) {
	absPath, err := filepath.Abs(bundlePath)
	if err != nil {
		return nil, fmt.Errorf("resolve bundle path: %w", err)
	}
	st, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("open bundle %q: %w", bundlePath, err)
	}
	if !st.IsDir() {
		if !isBundleArchivePath(absPath) {
			return nil, fmt.Errorf("bundle path %q is neither a directory nor a .zip/.tar.gz archive", bundlePath)
		}
		return newArchiveBundleSource(absPath)
	}

	for _, name := range []string{"manifest.json", "events.json", "run-projection.json"} {
		if _, err := readJSONFile(absPath, name); err != nil {
			return nil, fmt.Errorf("required bundle file %s: %w", name, err)
		}
	}

	for _, opt := range []string{"approvals.json", "operations.json", "tool-outcomes.json"} {
		optPath := filepath.Join(absPath, opt)
		if _, err := os.Stat(optPath); err == nil {
			if _, err := readJSONFile(absPath, opt); err != nil {
				return nil, fmt.Errorf("optional bundle file %s: %w", opt, err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("stat %s: %w", opt, err)
		}
	}

	hasFailure := false
	failurePath := filepath.Join(absPath, "failure.json")
	if _, err := os.Stat(failurePath); err == nil {
		if _, err := readJSONFile(absPath, "failure.json"); err != nil {
			return nil, fmt.Errorf("optional bundle file failure.json: %w", err)
		}
		hasFailure = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat failure.json: %w", err)
	}

	return &BundleSource{
		dir:        absPath,
		sourcePath: absPath,
		name:       filepath.Base(absPath),
		hasFailure: hasFailure,
	}, nil
}

func newArchiveBundleSource(absArchive string) (*BundleSource, error) {
	var (
		files map[string][]byte
		err   error
	)
	lower := strings.ToLower(absArchive)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		files, err = readZipBundleFiles(absArchive)
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		files, err = readTarGzBundleFiles(absArchive)
	default:
		return nil, fmt.Errorf("unsupported bundle archive %q", absArchive)
	}
	if err != nil {
		return nil, err
	}

	for _, req := range []string{"manifest.json", "events.json", "run-projection.json"} {
		data, ok := files[req]
		if !ok {
			return nil, fmt.Errorf("required bundle file %s missing from archive", req)
		}
		if !json.Valid(data) {
			return nil, fmt.Errorf("required bundle file %s does not contain valid JSON", req)
		}
	}
	for _, opt := range []string{"approvals.json", "operations.json", "tool-outcomes.json", "failure.json"} {
		if data, ok := files[opt]; ok && !json.Valid(data) {
			return nil, fmt.Errorf("optional bundle file %s does not contain valid JSON", opt)
		}
	}

	_, hasFailure := files["failure.json"]
	return &BundleSource{
		sourcePath: absArchive,
		name:       filepath.Base(absArchive),
		hasFailure: hasFailure,
		files:      files,
	}, nil
}

func normalizeArchiveEntryName(raw string) (string, bool) {
	cleaned := path.Clean(strings.ReplaceAll(raw, "\\", "/"))
	cleaned = strings.TrimPrefix(cleaned, "./")
	if cleaned == "." || cleaned == "" || strings.HasPrefix(cleaned, "/") || strings.Contains(cleaned, "..") {
		return "", false
	}
	parts := strings.Split(cleaned, "/")
	// Accept either top-level files ("manifest.json") or files nested one directory deep ("run-123/manifest.json").
	if len(parts) == 1 && knownBundleFiles[parts[0]] {
		return parts[0], true
	}
	if len(parts) == 2 && knownBundleFiles[parts[1]] {
		return parts[1], true
	}
	return "", false
}

func readBounded(r io.Reader, name string) ([]byte, error) {
	lr := io.LimitReader(r, maxBundleFileBytes+1)
	data, err := io.ReadAll(lr)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	if int64(len(data)) > maxBundleFileBytes {
		return nil, fmt.Errorf("bundle file %s exceeds maximum size (%d bytes)", name, maxBundleFileBytes)
	}
	return data, nil
}

func readZipBundleFiles(zipPath string) (map[string][]byte, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open zip bundle %q: %w", zipPath, err)
	}
	defer zr.Close()

	files := make(map[string][]byte)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		key, ok := normalizeArchiveEntryName(f.Name)
		if !ok {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open zip entry %s: %w", f.Name, err)
		}
		data, rerr := readBounded(rc, key)
		_ = rc.Close()
		if rerr != nil {
			return nil, rerr
		}
		files[key] = data
	}
	return files, nil
}

func readTarGzBundleFiles(tarPath string) (map[string][]byte, error) {
	f, err := os.Open(tarPath)
	if err != nil {
		return nil, fmt.Errorf("open tar.gz bundle %q: %w", tarPath, err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("read gzip stream %q: %w", tarPath, err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	files := make(map[string][]byte)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read tar entry: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			continue
		}
		key, ok := normalizeArchiveEntryName(hdr.Name)
		if !ok {
			continue
		}
		data, rerr := readBounded(tr, key)
		if rerr != nil {
			return nil, rerr
		}
		files[key] = data
	}
	return files, nil
}

func (b *BundleSource) readFile(name string) ([]byte, error) {
	if b.files != nil {
		data, ok := b.files[name]
		if !ok {
			return nil, os.ErrNotExist
		}
		cp := make([]byte, len(data))
		copy(cp, data)
		return cp, nil
	}
	return readJSONFile(b.dir, name)
}

func (b *BundleSource) readOptionalArray(name string) ([]byte, error) {
	data, err := b.readFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return []byte("[]"), nil
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (b *BundleSource) Info() Info {
	runs, _ := b.ListRuns()
	manifestPath := filepath.Join(b.sourcePath, "manifest.json")
	if b.files != nil {
		manifestPath = b.sourcePath + "#manifest.json"
	}
	return Info{
		Mode:            "bundle",
		Name:            b.name,
		Path:            b.sourcePath,
		ManifestPath:    manifestPath,
		ContractVersion: ContractVersion,
		HasFailure:      b.hasFailure,
		Runs:            runs,
	}
}

func (b *BundleSource) Manifest() ([]byte, error) {
	return b.readFile("manifest.json")
}

func (b *BundleSource) ListRuns() ([]RunSummary, error) {
	data, err := b.readFile("run-projection.json")
	if err != nil {
		return nil, err
	}
	return summaryFromProjectionBytes(data), nil
}

func (b *BundleSource) Events(_ string) ([]byte, error) {
	return b.readFile("events.json")
}

func (b *BundleSource) RunProjection(_ string) ([]byte, error) {
	return b.readFile("run-projection.json")
}

func (b *BundleSource) Approvals(_ string) ([]byte, error) {
	return b.readOptionalArray("approvals.json")
}

func (b *BundleSource) Operations(_ string) ([]byte, error) {
	return b.readOptionalArray("operations.json")
}

func (b *BundleSource) ToolOutcomes(_ string) ([]byte, error) {
	return b.readOptionalArray("tool-outcomes.json")
}

func (b *BundleSource) Failure() ([]byte, bool, error) {
	data, err := b.readFile("failure.json")
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (b *BundleSource) Close() error { return nil }

func readJSONFile(dir, name string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("file %s does not contain valid JSON", name)
	}
	return data, nil
}

func summaryFromProjectionBytes(data []byte) []RunSummary {
	var proj struct {
		RunID                   string `json:"run_id"`
		WorkflowID              string `json:"workflow_id"`
		Status                  string `json:"status"`
		CreatedAt               string `json:"created_at"`
		ObservedThroughSequence int64  `json:"observed_through_sequence"`
		GraphInstances          []struct {
			GraphID               string  `json:"graph_id"`
			ParentGraphInstanceID *string `json:"parent_graph_instance_id"`
		} `json:"graph_instances"`
	}
	if err := json.Unmarshal(data, &proj); err != nil || proj.RunID == "" {
		return []RunSummary{}
	}
	graphID := ""
	for _, gi := range proj.GraphInstances {
		if gi.ParentGraphInstanceID == nil {
			graphID = gi.GraphID
			break
		}
	}
	return []RunSummary{{
		RunID:        proj.RunID,
		WorkflowID:   proj.WorkflowID,
		GraphID:      graphID,
		Status:       proj.Status,
		CreatedAt:    proj.CreatedAt,
		LastSequence: proj.ObservedThroughSequence,
	}}
}
