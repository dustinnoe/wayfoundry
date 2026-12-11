package source

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

// SQLiteSource reads a WayFoundry L2 SQLite database strictly read-only
// (?mode=ro, PRAGMA query_only = ON) paired with its compiled manifest JSON.
type SQLiteSource struct {
	db           *sql.DB
	rootPath     string
	dbPath       string
	manifestPath string
	name         string
}

// OpenSQLiteSource opens dbPath read-only, validates the WayFoundry store schema
// version, and confirms manifestPath contains valid JSON.
func OpenSQLiteSource(rootPath, dbPath, manifestPath string) (*SQLiteSource, error) {
	absDB, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, fmt.Errorf("resolve sqlite db path: %w", err)
	}
	if _, err := os.Stat(absDB); err != nil {
		return nil, fmt.Errorf("sqlite database %q: %w", dbPath, err)
	}
	absManifest, err := filepath.Abs(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("resolve manifest path: %w", err)
	}
	manifestBytes, err := os.ReadFile(absManifest)
	if err != nil {
		return nil, fmt.Errorf("read manifest %q: %w", manifestPath, err)
	}
	if !json.Valid(manifestBytes) {
		return nil, fmt.Errorf("manifest %q does not contain valid JSON", manifestPath)
	}

	absRoot := rootPath
	if absRoot == "" {
		absRoot = filepath.Dir(absDB)
	} else if r, err := filepath.Abs(absRoot); err == nil {
		absRoot = r
	}

	dsn := "file:" + filepath.ToSlash(absDB) + "?mode=ro"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite read-only: %w", err)
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`PRAGMA busy_timeout = 5000;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite busy_timeout: %w", err)
	}
	if _, err := db.Exec(`PRAGMA query_only = ON;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite query_only: %w", err)
	}

	var schemaVersion int
	if err := db.QueryRow(`SELECT value FROM store_meta WHERE key = 'schema_version'`).Scan(&schemaVersion); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("not a valid WayFoundry L2 SQLite database (missing store_meta.schema_version): %w", err)
	}
	if schemaVersion > SupportedStoreSchemaVersion {
		_ = db.Close()
		return nil, fmt.Errorf("unsupported WayFoundry store schema_version %d (max supported %d)", schemaVersion, SupportedStoreSchemaVersion)
	}

	name := filepath.Base(absRoot)
	var mMeta struct {
		ApplicationID string `json:"application_id"`
	}
	if err := json.Unmarshal(manifestBytes, &mMeta); err == nil && mMeta.ApplicationID != "" && name != "" {
		name = fmt.Sprintf("%s (%s)", name, mMeta.ApplicationID)
	}

	return &SQLiteSource{
		db:           db,
		rootPath:     absRoot,
		dbPath:       absDB,
		manifestPath: absManifest,
		name:         name,
	}, nil
}

func (s *SQLiteSource) Info() Info {
	runs, _ := s.ListRuns()
	return Info{
		Mode:            "sqlite",
		Name:            s.name,
		Path:            s.rootPath,
		DBPath:          s.dbPath,
		ManifestPath:    s.manifestPath,
		ContractVersion: ContractVersion,
		HasFailure:      false,
		Runs:            runs,
	}
}

func (s *SQLiteSource) Manifest() ([]byte, error) {
	data, err := os.ReadFile(s.manifestPath)
	if err != nil {
		return nil, err
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("manifest %q is not valid JSON", s.manifestPath)
	}
	return data, nil
}

func (s *SQLiteSource) ListRuns() ([]RunSummary, error) {
	rows, err := s.db.Query(`
		SELECT run_id, workflow_id, status, created_at, last_sequence, payload_json
		FROM runs
		ORDER BY created_at DESC, run_id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("query runs: %w", err)
	}
	defer rows.Close()

	out := []RunSummary{}
	for rows.Next() {
		var (
			r       RunSummary
			payload []byte
		)
		if err := rows.Scan(&r.RunID, &r.WorkflowID, &r.Status, &r.CreatedAt, &r.LastSequence, &payload); err != nil {
			return nil, fmt.Errorf("scan run row: %w", err)
		}
		var meta struct {
			GraphID string `json:"graph_id"`
		}
		if err := json.Unmarshal(payload, &meta); err == nil {
			r.GraphID = meta.GraphID
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SQLiteSource) resolveRunID(runID string) (string, error) {
	if runID != "" {
		return runID, nil
	}
	runs, err := s.ListRuns()
	if err != nil {
		return "", err
	}
	if len(runs) == 0 {
		return "", ErrNoRuns
	}
	return runs[0].RunID, nil
}

func (s *SQLiteSource) Events(runID string) ([]byte, error) {
	id, err := s.resolveRunID(runID)
	if err != nil {
		return nil, err
	}
	rawEvents, err := s.queryEventPayloads(id)
	if err != nil {
		return nil, err
	}
	arr := make([]json.RawMessage, 0, len(rawEvents))
	for _, raw := range rawEvents {
		arr = append(arr, json.RawMessage(raw))
	}
	return json.MarshalIndent(arr, "", "  ")
}

func (s *SQLiteSource) RunProjection(runID string) ([]byte, error) {
	id, err := s.resolveRunID(runID)
	if err != nil {
		return nil, err
	}

	var runPayload []byte
	err = s.db.QueryRow(`SELECT payload_json FROM runs WHERE run_id = ?`, id).Scan(&runPayload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: run %s", ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("query run %s: %w", id, err)
	}

	var run storedRunRecord
	if err := json.Unmarshal(runPayload, &run); err != nil {
		return nil, fmt.Errorf("decode run record %s: %w", id, err)
	}

	rawEvents, err := s.queryEventPayloads(id)
	if err != nil {
		return nil, err
	}
	events := make([]storedEventEnvelope, 0, len(rawEvents))
	for _, raw := range rawEvents {
		var ev storedEventEnvelope
		if err := json.Unmarshal(raw, &ev); err != nil {
			return nil, fmt.Errorf("decode event: %w", err)
		}
		events = append(events, ev)
	}

	approvalIDs, err := s.queryIDList(`SELECT approval_id FROM approvals WHERE run_id = ? ORDER BY approval_id ASC`, id)
	if err != nil {
		return nil, err
	}
	outcomeIDs, err := s.queryIDList(`SELECT outcome_id FROM tool_outcomes WHERE run_id = ? ORDER BY outcome_id ASC`, id)
	if err != nil {
		return nil, err
	}
	artifacts, err := s.queryArtifactMeta(id)
	if err != nil {
		return nil, err
	}

	proj, err := buildProjection(run, events, approvalIDs, outcomeIDs, artifacts)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(proj, "", "  ")
}

func (s *SQLiteSource) Failure() ([]byte, bool, error) {
	return nil, false, nil
}

func (s *SQLiteSource) Approvals(runID string) ([]byte, error) {
	id, err := s.resolveRunID(runID)
	if err != nil {
		return nil, err
	}
	return s.queryPayloadArray(`SELECT payload_json FROM approvals WHERE run_id = ? ORDER BY approval_id ASC`, id)
}

func (s *SQLiteSource) Operations(runID string) ([]byte, error) {
	id, err := s.resolveRunID(runID)
	if err != nil {
		return nil, err
	}
	return s.queryPayloadArray(`SELECT payload_json FROM operations WHERE run_id = ? ORDER BY operation_id ASC`, id)
}

func (s *SQLiteSource) ToolOutcomes(runID string) ([]byte, error) {
	id, err := s.resolveRunID(runID)
	if err != nil {
		return nil, err
	}
	return s.queryPayloadArray(`SELECT payload_json FROM tool_outcomes WHERE run_id = ? ORDER BY outcome_id ASC`, id)
}

func (s *SQLiteSource) queryPayloadArray(query, runID string) ([]byte, error) {
	rows, err := s.db.Query(query, runID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "no such table") {
			return []byte("[]"), nil
		}
		return nil, err
	}
	defer rows.Close()

	arr := make([]json.RawMessage, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		cp := make([]byte, len(payload))
		copy(cp, payload)
		arr = append(arr, json.RawMessage(cp))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return json.MarshalIndent(arr, "", "  ")
}

func (s *SQLiteSource) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *SQLiteSource) queryEventPayloads(runID string) ([][]byte, error) {
	rows, err := s.db.Query(`SELECT payload_json FROM events WHERE run_id = ? ORDER BY sequence ASC`, runID)
	if err != nil {
		return nil, fmt.Errorf("query events for run %s: %w", runID, err)
	}
	defer rows.Close()

	var result [][]byte
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan event row: %w", err)
		}
		cp := make([]byte, len(payload))
		copy(cp, payload)
		result = append(result, cp)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *SQLiteSource) queryIDList(query, runID string) ([]string, error) {
	rows, err := s.db.Query(query, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *SQLiteSource) queryArtifactMeta(runID string) ([]json.RawMessage, error) {
	rows, err := s.db.Query(`SELECT meta_json FROM artifacts WHERE run_id = ? ORDER BY artifact_id ASC, version ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []json.RawMessage{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		cp := make([]byte, len(raw))
		copy(cp, raw)
		out = append(out, json.RawMessage(cp))
	}
	return out, rows.Err()
}

// Local mirror of the canonical persisted JSON shapes (0.1.0-draft) so
// wayfoundry-ui never imports wayfoundry internal packages.
type storedRunRecord struct {
	WorkflowID       string          `json:"workflow_id"`
	RunID            string          `json:"run_id"`
	DefinitionDigest string          `json:"definition_digest"`
	BuildID          string          `json:"build_id,omitempty"`
	Status           string          `json:"status"`
	OutputJSON       json.RawMessage `json:"output_json,omitempty"`
	Failure          json.RawMessage `json:"failure,omitempty"`
	AttemptNumber    int64           `json:"attempt_number"`
	AttemptID        string          `json:"attempt_id"`
	CreatedAt        string          `json:"created_at"`
	StartedAt        *string         `json:"started_at"`
	CompletedAt      *string         `json:"completed_at"`
}

type storedEventEnvelope struct {
	Sequence   int64          `json:"sequence"`
	OccurredAt string         `json:"occurred_at"`
	Type       string         `json:"type"`
	Subject    struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"subject"`
	Execution struct {
		GraphID         string `json:"graph_id,omitempty"`
		NodeID          string `json:"node_id,omitempty"`
		GraphInstanceID string `json:"graph_instance_id,omitempty"`
		NodeAttemptID   string `json:"node_attempt_id,omitempty"`
		Attempt         int64  `json:"attempt,omitempty"`
	} `json:"execution"`
	Data map[string]any `json:"data"`
}

type runProjection struct {
	SchemaVersion           string                `json:"schema_version"`
	ProjectionID            string                `json:"projection_id"`
	WorkflowID              string                `json:"workflow_id"`
	RunID                   string                `json:"run_id"`
	DefinitionDigest        string                `json:"definition_digest"`
	BuildID                 string                `json:"build_id,omitempty"`
	Status                  string                `json:"status"`
	ObservedThroughSequence int64                 `json:"observed_through_sequence"`
	CreatedAt               string                `json:"created_at"`
	StartedAt               *string               `json:"started_at"`
	CompletedAt             *string               `json:"completed_at"`
	Attempts                []projectionAttempt   `json:"attempts"`
	Current                 projectionCurrent     `json:"current"`
	GraphInstances          []projectionGraphInst `json:"graph_instances"`
	NodeVisits              []projectionNodeVisit `json:"node_visits"`
	EdgeTraversals          []projectionEdgeTrav  `json:"edge_traversals"`
	ToolOutcomeIDs          []string              `json:"tool_outcome_ids"`
	ApprovalIDs             []string              `json:"approval_ids"`
	ArtifactRefs            []json.RawMessage     `json:"artifact_refs"`
	LastCheckpointID        *string               `json:"last_checkpoint_id"`
	Terminal                *projectionTerminal   `json:"terminal"`
	HistoryComplete         bool                  `json:"history_complete"`
	ObservationGaps         []projectionGap       `json:"observation_gaps"`
}

type projectionAttempt struct {
	AttemptID string  `json:"attempt_id"`
	Number    int64   `json:"number"`
	StartedAt string  `json:"started_at"`
	EndedAt   *string `json:"ended_at"`
	Result    string  `json:"result"`
}

type projectionCurrent struct {
	ActiveGraphInstanceIDs []string `json:"active_graph_instance_ids"`
	ActiveNodeIDs          []string `json:"active_node_ids"`
	WaitingApprovalIDs     []string `json:"waiting_approval_ids"`
}

type projectionGraphInst struct {
	GraphInstanceID       string  `json:"graph_instance_id"`
	GraphID               string  `json:"graph_id"`
	ParentGraphInstanceID *string `json:"parent_graph_instance_id"`
	Status                string  `json:"status"`
	StartedAt             string  `json:"started_at"`
	CompletedAt           *string `json:"completed_at"`
}

type projectionNodeVisit struct {
	NodeAttemptID   string  `json:"node_attempt_id"`
	GraphInstanceID string  `json:"graph_instance_id"`
	NodeID          string  `json:"node_id"`
	Attempt         int64   `json:"attempt"`
	Status          string  `json:"status"`
	StartedAt       string  `json:"started_at"`
	CompletedAt     *string `json:"completed_at"`
}

type projectionEdgeTrav struct {
	EdgeID      string `json:"edge_id"`
	On          string `json:"on"`
	RouteKey    string `json:"route_key,omitempty"`
	Sequence    int64  `json:"sequence"`
	TraversedAt string `json:"traversed_at"`
}

type projectionTerminal struct {
	Status  string          `json:"status"`
	Output  any             `json:"output,omitempty"`
	Failure json.RawMessage `json:"failure,omitempty"`
}

type projectionGap struct {
	FromSequence    int64  `json:"from_sequence"`
	ThroughSequence int64  `json:"through_sequence"`
	Reason          string `json:"reason"`
}

func isTerminalRunStatus(status string) bool {
	switch status {
	case "succeeded", "empty", "failed", "partially_completed", "outcome_unknown", "cancelled":
		return true
	default:
		return false
	}
}

func buildProjection(
	run storedRunRecord,
	events []storedEventEnvelope,
	approvalIDs []string,
	outcomeIDs []string,
	artifacts []json.RawMessage,
) (*runProjection, error) {
	if artifacts == nil {
		artifacts = []json.RawMessage{}
	}
	if approvalIDs == nil {
		approvalIDs = []string{}
	}
	if outcomeIDs == nil {
		outcomeIDs = []string{}
	}

	proj := &runProjection{
		SchemaVersion:    ContractVersion,
		ProjectionID:     run.RunID,
		WorkflowID:       run.WorkflowID,
		RunID:            run.RunID,
		DefinitionDigest: run.DefinitionDigest,
		BuildID:          run.BuildID,
		Status:           run.Status,
		CreatedAt:        run.CreatedAt,
		StartedAt:        run.StartedAt,
		CompletedAt:      run.CompletedAt,
		Attempts:         []projectionAttempt{},
		Current: projectionCurrent{
			ActiveGraphInstanceIDs: []string{},
			ActiveNodeIDs:          []string{},
			WaitingApprovalIDs:     []string{},
		},
		GraphInstances:  []projectionGraphInst{},
		NodeVisits:      []projectionNodeVisit{},
		EdgeTraversals:  []projectionEdgeTrav{},
		ToolOutcomeIDs:  outcomeIDs,
		ApprovalIDs:     approvalIDs,
		ArtifactRefs:    artifacts,
		HistoryComplete: true,
		ObservationGaps: []projectionGap{},
	}

	var lastSeq int64
	attemptsByNum := make(map[int64]int)
	attemptLastEventAt := make(map[int64]string)
	graphIdx := make(map[string]int)
	nodeIdx := make(map[string]int)
	nodeAttemptsCount := make(map[string]int64)
	activeGraphs := make(map[string]bool)
	activeNodes := make(map[string]bool)
	waitingApps := make(map[string]bool)

	for _, ev := range events {
		if ev.Sequence <= lastSeq {
			continue
		}
		if ev.Sequence != lastSeq+1 {
			return nil, fmt.Errorf("WF-INSPECT-003: sequence gap between %d and %d", lastSeq, ev.Sequence)
		}
		lastSeq = ev.Sequence
		if ev.Execution.Attempt > 0 {
			attemptLastEventAt[ev.Execution.Attempt] = ev.OccurredAt
		}

		switch ev.Type {
		case "run.started":
			attID := strVal(ev.Data["attempt_id"])
			num := ev.Execution.Attempt
			if num < 1 {
				num = 1
			}
			attemptsByNum[num] = len(proj.Attempts)
			proj.Attempts = append(proj.Attempts, projectionAttempt{
				AttemptID: attID,
				Number:    num,
				StartedAt: ev.OccurredAt,
				Result:    "running",
			})
			t := ev.OccurredAt
			if proj.StartedAt == nil {
				proj.StartedAt = &t
			}

		case "run.status_changed":
			if to := strVal(ev.Data["to"]); to != "" {
				proj.Status = to
				if idx, ok := attemptsByNum[ev.Execution.Attempt]; ok {
					if to == "suspended" || isTerminalRunStatus(to) {
						proj.Attempts[idx].Result = to
						t := ev.OccurredAt
						proj.Attempts[idx].EndedAt = &t
					}
				}
			}

		case "run.completed":
			if st := strVal(ev.Data["status"]); st != "" {
				proj.Status = st
				t := ev.OccurredAt
				proj.CompletedAt = &t
				if idx, ok := attemptsByNum[ev.Execution.Attempt]; ok {
					proj.Attempts[idx].Result = st
					proj.Attempts[idx].EndedAt = &t
				}
			}

		case "graph.started":
			var parent *string
			if p := strVal(ev.Data["parent_graph_instance_id"]); p != "" {
				parent = &p
			}
			gid := ev.Execution.GraphInstanceID
			graphIdx[gid] = len(proj.GraphInstances)
			proj.GraphInstances = append(proj.GraphInstances, projectionGraphInst{
				GraphInstanceID:       gid,
				GraphID:               ev.Execution.GraphID,
				ParentGraphInstanceID: parent,
				Status:                "running",
				StartedAt:             ev.OccurredAt,
			})
			activeGraphs[gid] = true

		case "graph.completed":
			gid := ev.Execution.GraphInstanceID
			if idx, ok := graphIdx[gid]; ok {
				if st := strVal(ev.Data["status"]); st != "" {
					proj.GraphInstances[idx].Status = st
				}
				t := ev.OccurredAt
				proj.GraphInstances[idx].CompletedAt = &t
			}
			delete(activeGraphs, gid)

		case "node.started":
			naID := ev.Execution.NodeAttemptID
			nodeAttemptsCount[ev.Execution.NodeID]++
			nodeIdx[naID] = len(proj.NodeVisits)
			proj.NodeVisits = append(proj.NodeVisits, projectionNodeVisit{
				NodeAttemptID:   naID,
				GraphInstanceID: ev.Execution.GraphInstanceID,
				NodeID:          ev.Execution.NodeID,
				Attempt:         nodeAttemptsCount[ev.Execution.NodeID],
				Status:          "running",
				StartedAt:       ev.OccurredAt,
			})
			activeNodes[ev.Execution.NodeID] = true

		case "node.completed":
			naID := ev.Execution.NodeAttemptID
			if idx, ok := nodeIdx[naID]; ok {
				if st := strVal(ev.Data["status"]); st != "" {
					proj.NodeVisits[idx].Status = st
				}
				t := ev.OccurredAt
				proj.NodeVisits[idx].CompletedAt = &t
			}
			delete(activeNodes, ev.Execution.NodeID)

		case "edge.traversed":
			proj.EdgeTraversals = append(proj.EdgeTraversals, projectionEdgeTrav{
				EdgeID:      strVal(ev.Data["edge_id"]),
				On:          strVal(ev.Data["on"]),
				RouteKey:    strVal(ev.Data["route_key"]),
				Sequence:    ev.Sequence,
				TraversedAt: ev.OccurredAt,
			})

		case "approval.requested":
			waitingApps[ev.Subject.ID] = true

		case "approval.decided":
			delete(waitingApps, ev.Subject.ID)

		case "checkpoint.committed":
			if cid := strVal(ev.Data["checkpoint_id"]); cid != "" {
				c := cid
				proj.LastCheckpointID = &c
			}

		case "observation.gap":
			proj.HistoryComplete = false
			proj.ObservationGaps = append(proj.ObservationGaps, projectionGap{
				FromSequence:    ev.Sequence,
				ThroughSequence: ev.Sequence,
				Reason:          strVal(ev.Data["reason"]),
			})
		}
	}

	proj.ObservedThroughSequence = lastSeq
	if len(proj.Attempts) == 0 {
		attNum := run.AttemptNumber
		if attNum < 1 {
			attNum = 1
		}
		proj.Attempts = append(proj.Attempts, projectionAttempt{
			AttemptID: run.AttemptID,
			Number:    attNum,
			StartedAt: run.CreatedAt,
			Result:    "running",
		})
	}
	// Ensure ended_at for finished attempts aligns with the attempt's last journal event.
	for i := range proj.Attempts {
		isLast := i == len(proj.Attempts)-1
		if !isLast || isTerminalRunStatus(proj.Status) {
			if lastAt, ok := attemptLastEventAt[proj.Attempts[i].Number]; ok && lastAt != "" {
				t := lastAt
				proj.Attempts[i].EndedAt = &t
			}
		}
	}

	for id := range activeGraphs {
		proj.Current.ActiveGraphInstanceIDs = append(proj.Current.ActiveGraphInstanceIDs, id)
	}
	sort.Strings(proj.Current.ActiveGraphInstanceIDs)
	for id := range activeNodes {
		proj.Current.ActiveNodeIDs = append(proj.Current.ActiveNodeIDs, id)
	}
	sort.Strings(proj.Current.ActiveNodeIDs)
	for id := range waitingApps {
		proj.Current.WaitingApprovalIDs = append(proj.Current.WaitingApprovalIDs, id)
	}
	sort.Strings(proj.Current.WaitingApprovalIDs)

	if isTerminalRunStatus(proj.Status) {
		term := &projectionTerminal{
			Status: proj.Status,
		}
		if len(run.Failure) > 0 && string(run.Failure) != "null" {
			term.Failure = run.Failure
		}
		if proj.Status == "succeeded" && len(run.OutputJSON) > 0 && string(run.OutputJSON) != "null" {
			var outVal any
			if err := json.Unmarshal(run.OutputJSON, &outVal); err == nil {
				term.Output = outVal
			}
		}
		proj.Terminal = term
	}
	return proj, nil
}

func strVal(v any) string {
	s, _ := v.(string)
	return s
}
