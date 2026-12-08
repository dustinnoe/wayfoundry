package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// BundleSource reads canonical JSON artifacts from a local directory containing
// manifest.json, events.json, run-projection.json, and an optional failure.json.
type BundleSource struct {
	dir        string
	name       string
	hasFailure bool
}

// NewBundleSource validates that dir exists and contains readable, syntactically
// valid manifest.json, events.json, and run-projection.json files.
func NewBundleSource(dir string) (*BundleSource, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve bundle directory: %w", err)
	}
	st, err := os.Stat(absDir)
	if err != nil {
		return nil, fmt.Errorf("open bundle directory %q: %w", dir, err)
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("bundle path %q is not a directory", dir)
	}

	for _, name := range []string{"manifest.json", "events.json", "run-projection.json"} {
		if _, err := readJSONFile(absDir, name); err != nil {
			return nil, fmt.Errorf("required bundle file %s: %w", name, err)
		}
	}

	hasFailure := false
	failurePath := filepath.Join(absDir, "failure.json")
	if _, err := os.Stat(failurePath); err == nil {
		if _, err := readJSONFile(absDir, "failure.json"); err != nil {
			return nil, fmt.Errorf("optional bundle file failure.json: %w", err)
		}
		hasFailure = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat failure.json: %w", err)
	}

	return &BundleSource{
		dir:        absDir,
		name:       filepath.Base(absDir),
		hasFailure: hasFailure,
	}, nil
}

func (b *BundleSource) Info() Info {
	runs, _ := b.ListRuns()
	return Info{
		Mode:            "bundle",
		Name:            b.name,
		Path:            b.dir,
		ManifestPath:    filepath.Join(b.dir, "manifest.json"),
		ContractVersion: ContractVersion,
		HasFailure:      b.hasFailure,
		Runs:            runs,
	}
}

func (b *BundleSource) Manifest() ([]byte, error) {
	return readJSONFile(b.dir, "manifest.json")
}

func (b *BundleSource) ListRuns() ([]RunSummary, error) {
	data, err := readJSONFile(b.dir, "run-projection.json")
	if err != nil {
		return nil, err
	}
	return summaryFromProjectionBytes(data), nil
}

func (b *BundleSource) Events(_ string) ([]byte, error) {
	return readJSONFile(b.dir, "events.json")
}

func (b *BundleSource) RunProjection(_ string) ([]byte, error) {
	return readJSONFile(b.dir, "run-projection.json")
}

func (b *BundleSource) Failure() ([]byte, bool, error) {
	data, err := readJSONFile(b.dir, "failure.json")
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
