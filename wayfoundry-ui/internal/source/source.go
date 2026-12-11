// Package source defines pluggable read-only inspection data sources for WayFoundry-UI.
//
// Per WF-INSPECT-001 and WF-MANIFEST-018, WayFoundry-UI consumes canonical JSON
// artifacts (manifest, events, run projection, optional failure) or reads the
// documented L2 SQLite store strictly read-only (?mode=ro) without executing
// application Go source or importing WayFoundry runtime internals.
package source

import "errors"

// ContractVersion is the WayFoundry JSON contract version supported by this UI.
const ContractVersion = "0.1.0-draft"

// SupportedStoreSchemaVersion is the highest WayFoundry L2 SQLite store_meta
// schema_version this inspector understands.
const SupportedStoreSchemaVersion = 1

var (
	// ErrNotFound reports that a requested optional artifact or run is absent.
	ErrNotFound = errors.New("inspection artifact not found")
	// ErrNoRuns reports that a valid SQLite database contains no recorded runs yet.
	ErrNoRuns = errors.New("no runs recorded in database")
)

// RunSummary describes one recorded run available in the active source.
type RunSummary struct {
	RunID        string `json:"run_id"`
	WorkflowID   string `json:"workflow_id"`
	GraphID      string `json:"graph_id,omitempty"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
	LastSequence int64  `json:"last_sequence"`
}

// Info describes the active inspection source for the UI header and /api/v1/info.
type Info struct {
	Mode            string       `json:"source_mode"`
	Name            string       `json:"source_name"`
	Path            string       `json:"source_path,omitempty"`
	DBPath          string       `json:"db_path,omitempty"`
	ManifestPath    string       `json:"manifest_path,omitempty"`
	ContractVersion string       `json:"contract_version"`
	HasFailure      bool         `json:"has_failure"`
	Runs            []RunSummary `json:"runs"`
}

// DataSource supplies read-only canonical inspection data to the HTTP server.
type DataSource interface {
	Info() Info
	Manifest() ([]byte, error)
	ListRuns() ([]RunSummary, error)
	Events(runID string) ([]byte, error)
	RunProjection(runID string) ([]byte, error)
	Approvals(runID string) ([]byte, error)
	Operations(runID string) ([]byte, error)
	ToolOutcomes(runID string) ([]byte, error)
	Failure() ([]byte, bool, error)
	Close() error
}
