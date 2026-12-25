package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	_ "modernc.org/sqlite"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
)

// SQLiteStore is the integrated L2 single-node durable store using SQLite WAL +
// local content-addressed filesystem artifacts (WF-PERSIST-009..025, WF-PERSIST-037..042).
type SQLiteStore struct {
	mu           sync.Mutex
	db           *sql.DB
	dbPath       string
	artifactRoot string
	lockFile     *os.File
	lockPath     string
	epoch        int64
	readOnly     bool
}

// OpenSQLite opens or creates an L2 SQLite metadata store and filesystem artifact store.
// When readOnly is false, it acquires an exclusive owner lock and increments owner_epoch (WF-PERSIST-010..011).
func OpenSQLite(dbPath, artifactRoot string, readOnly bool) (*SQLiteStore, error) {
	if readOnly {
		if _, err := os.Stat(dbPath); errors.Is(err, os.ErrNotExist) {
			return nil, ErrStoreNotInitialized
		} else if err != nil {
			return nil, fmt.Errorf("stat sqlite db: %w", err)
		}
	} else {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite dir: %w", err)
		}
		if err := os.MkdirAll(filepath.Join(artifactRoot, ".staging"), 0o755); err != nil {
			return nil, fmt.Errorf("create artifact dir: %w", err)
		}
	}

	var lockFile *os.File
	lockPath := dbPath + ".lock"
	if !readOnly {
		lf, err := acquireOwnerLock(lockPath)
		if err != nil {
			return nil, err
		}
		lockFile = lf
	}

	dsn := dbPath
	if readOnly {
		dsn = "file:" + filepath.ToSlash(dbPath) + "?mode=ro"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		if lockFile != nil {
			_ = releaseOwnerLock(lockFile)
		}
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &SQLiteStore{
		db:           db,
		dbPath:       dbPath,
		artifactRoot: artifactRoot,
		lockFile:     lockFile,
		lockPath:     lockPath,
		readOnly:     readOnly,
	}

	if err := s.configurePragmas(); err != nil {
		_ = s.Close()
		return nil, err
	}
	if !readOnly {
		if err := s.migrateAndAcquireEpoch(); err != nil {
			_ = s.Close()
			return nil, err
		}
	} else {
		if err := s.verifySchemaVersion(); err != nil {
			_ = s.Close()
			return nil, err
		}
	}
	return s, nil
}

func (s *SQLiteStore) configurePragmas() error {
	// WF-PERSIST-009: WAL mode, foreign_keys=ON, synchronous=FULL, busy_timeout <= 5000ms.
	if _, err := s.db.Exec(`PRAGMA busy_timeout = 5000;`); err != nil {
		return fmt.Errorf("WF-PERSIST-009: set busy_timeout: %w", err)
	}
	if _, err := s.db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return fmt.Errorf("WF-PERSIST-009: set foreign_keys: %w", err)
	}
	if !s.readOnly {
		var mode string
		if err := s.db.QueryRow(`PRAGMA journal_mode = WAL;`).Scan(&mode); err != nil {
			return fmt.Errorf("WF-PERSIST-009: set journal_mode=WAL: %w", err)
		}
		if strings.ToLower(mode) != "wal" {
			return fmt.Errorf("WF-PERSIST-009: failed to verify WAL mode, got %q", mode)
		}
		if _, err := s.db.Exec(`PRAGMA synchronous = FULL;`); err != nil {
			return fmt.Errorf("WF-PERSIST-009: set synchronous=FULL: %w", err)
		}
	}
	var fk int
	if err := s.db.QueryRow(`PRAGMA foreign_keys;`).Scan(&fk); err != nil || fk != 1 {
		return fmt.Errorf("WF-PERSIST-009: failed to verify foreign_keys=ON")
	}
	return nil
}

func (s *SQLiteStore) verifySchemaVersion() error {
	var ver int
	err := s.db.QueryRow(`SELECT value FROM store_meta WHERE key = 'schema_version'`).Scan(&ver)
	if err != nil {
		return fmt.Errorf("verify store schema_version: %w", err)
	}
	if ver < 1 || ver > CurrentStoreSchemaVersion {
		return fmt.Errorf("%w: store version %d (supported 1..%d)", ErrUnsupportedSchema, ver, CurrentStoreSchemaVersion)
	}
	return nil
}

// IntegrityCheck runs SQLite PRAGMA quick_check to detect database corruption.
func (s *SQLiteStore) IntegrityCheck() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var res string
	if err := s.db.QueryRow(`PRAGMA quick_check;`).Scan(&res); err != nil {
		return fmt.Errorf("sqlite integrity check: %w", err)
	}
	if strings.ToLower(strings.TrimSpace(res)) != "ok" {
		return fmt.Errorf("sqlite integrity check failed: %s", res)
	}
	return nil
}

func (s *SQLiteStore) migrateAndAcquireEpoch() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	ddl := `
CREATE TABLE IF NOT EXISTS store_meta (
	key TEXT PRIMARY KEY,
	value INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS runs (
	run_id TEXT PRIMARY KEY,
	workflow_id TEXT NOT NULL,
	status TEXT NOT NULL,
	created_at TEXT NOT NULL,
	owner_epoch INTEGER NOT NULL,
	last_sequence INTEGER NOT NULL,
	last_event_id TEXT NOT NULL,
	payload_json BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
	run_id TEXT NOT NULL,
	sequence INTEGER NOT NULL,
	event_id TEXT NOT NULL UNIQUE,
	type TEXT NOT NULL,
	payload_json BLOB NOT NULL,
	PRIMARY KEY (run_id, sequence),
	FOREIGN KEY (run_id) REFERENCES runs(run_id)
);

CREATE TABLE IF NOT EXISTS checkpoints (
	checkpoint_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL,
	after_sequence INTEGER NOT NULL,
	payload_json BLOB NOT NULL,
	FOREIGN KEY (run_id) REFERENCES runs(run_id)
);

CREATE TABLE IF NOT EXISTS operations (
	operation_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL,
	status TEXT NOT NULL,
	payload_json BLOB NOT NULL,
	FOREIGN KEY (run_id) REFERENCES runs(run_id)
);

CREATE TABLE IF NOT EXISTS approvals (
	approval_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL,
	status TEXT NOT NULL,
	binding_digest TEXT NOT NULL,
	payload_json BLOB NOT NULL,
	FOREIGN KEY (run_id) REFERENCES runs(run_id)
);

CREATE TABLE IF NOT EXISTS node_values (
	run_id TEXT NOT NULL,
	node_attempt_id TEXT NOT NULL,
	key TEXT NOT NULL,
	kind TEXT NOT NULL,
	value_json BLOB NOT NULL,
	value_digest TEXT NOT NULL,
	PRIMARY KEY (run_id, node_attempt_id, key),
	FOREIGN KEY (run_id) REFERENCES runs(run_id)
);

CREATE TABLE IF NOT EXISTS tool_outcomes (
	outcome_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL,
	operation_id TEXT NOT NULL,
	payload_json BLOB NOT NULL,
	FOREIGN KEY (run_id) REFERENCES runs(run_id)
);

CREATE TABLE IF NOT EXISTS idempotency (
	scope TEXT NOT NULL,
	principal_id TEXT NOT NULL,
	key TEXT NOT NULL,
	req_digest TEXT NOT NULL,
	result_json BLOB,
	PRIMARY KEY (scope, principal_id, key)
);

CREATE TABLE IF NOT EXISTS artifacts (
	artifact_id TEXT NOT NULL,
	version INTEGER NOT NULL,
	run_id TEXT NOT NULL,
	digest TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	private_locator TEXT NOT NULL,
	meta_json BLOB NOT NULL,
	PRIMARY KEY (artifact_id, version),
	FOREIGN KEY (run_id) REFERENCES runs(run_id)
);

CREATE INDEX IF NOT EXISTS idx_runs_status_created_at ON runs(status, created_at);
CREATE INDEX IF NOT EXISTS idx_checkpoints_run_seq ON checkpoints(run_id, after_sequence);
CREATE INDEX IF NOT EXISTS idx_operations_run_id ON operations(run_id);
CREATE INDEX IF NOT EXISTS idx_approvals_run_status ON approvals(run_id, status);
CREATE INDEX IF NOT EXISTS idx_tool_outcomes_run_id ON tool_outcomes(run_id);
CREATE INDEX IF NOT EXISTS idx_artifacts_run_id ON artifacts(run_id);
`
	if _, err := tx.Exec(ddl); err != nil {
		return fmt.Errorf("create store schema: %w", err)
	}

	// Check or initialize schema_version (WF-MIGRATION-001)
	var ver int
	err = tx.QueryRow(`SELECT value FROM store_meta WHERE key = 'schema_version'`).Scan(&ver)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.Exec(`INSERT INTO store_meta(key, value) VALUES('schema_version', ?)`, CurrentStoreSchemaVersion); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else if ver > CurrentStoreSchemaVersion {
		return fmt.Errorf("%w: store schema version %d > supported %d", ErrUnsupportedSchema, ver, CurrentStoreSchemaVersion)
	}

	// Increment owner_epoch transactionally (WF-PERSIST-011)
	var epoch int64
	err = tx.QueryRow(`SELECT value FROM store_meta WHERE key = 'owner_epoch'`).Scan(&epoch)
	if errors.Is(err, sql.ErrNoRows) {
		epoch = 1
		if _, err := tx.Exec(`INSERT INTO store_meta(key, value) VALUES('owner_epoch', ?)`, epoch); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else {
		epoch++
		if _, err := tx.Exec(`UPDATE store_meta SET value = ? WHERE key = 'owner_epoch'`, epoch); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	s.epoch = epoch
	return nil
}

func (s *SQLiteStore) Profile() string   { return "L2" }
func (s *SQLiteStore) OwnerEpoch() int64 { return s.epoch }

// Close cleanly closes the SQLite connection and releases the exclusive owner lock file.
func (s *SQLiteStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var firstErr error
	if s.db != nil {
		if err := s.db.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.db = nil
	}
	if s.lockFile != nil {
		_ = releaseOwnerLock(s.lockFile)
		s.lockFile = nil
	}
	return firstErr
}

// SimulateCrashClose closes the DB and removes the lock without checkpointing active work,
// intended for crash-recovery testing (WF-FAULT-001..005).
func (s *SQLiteStore) SimulateCrashClose() error {
	return s.Close()
}

func (s *SQLiteStore) checkEpochTx(tx *sql.Tx, expectedEpoch int64) error {
	if s.readOnly {
		return errors.New("WF-PERSIST-010: read-only store cannot mutate state")
	}
	if expectedEpoch <= 0 {
		return nil
	}
	var cur int64
	if err := tx.QueryRow(`SELECT value FROM store_meta WHERE key = 'owner_epoch'`).Scan(&cur); err != nil {
		return err
	}
	if cur != expectedEpoch {
		return fmt.Errorf("%w: expected %d, store has %d", ErrStaleOwnerEpoch, expectedEpoch, cur)
	}
	return nil
}

func (s *SQLiteStore) appendEventsTx(tx *sql.Tx, runID string, events []EventEnvelope) error {
	if len(events) == 0 {
		return nil
	}
	var lastSeq int64
	err := tx.QueryRow(`SELECT COALESCE(MAX(sequence), 0) FROM events WHERE run_id = ?`, runID).Scan(&lastSeq)
	if err != nil {
		return err
	}
	expected := lastSeq + 1
	for _, ev := range events {
		if ev.Sequence != expected {
			return fmt.Errorf("%w: sequence mismatch for run %s: expected %d, got %d", ErrConflict, runID, expected, ev.Sequence)
		}
		raw, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO events(run_id, sequence, event_id, type, payload_json) VALUES(?, ?, ?, ?, ?)`,
			ev.RunID, ev.Sequence, ev.EventID, ev.Type, raw); err != nil {
			return err
		}
		expected++
	}
	return nil
}

func (s *SQLiteStore) CheckIdempotency(scope, principalID, key, reqDigest string) ([]byte, bool, error) {
	if key == "" {
		return nil, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var savedDigest string
	var result []byte
	err := s.db.QueryRow(`SELECT req_digest, result_json FROM idempotency WHERE scope = ? AND principal_id = ? AND key = ?`,
		scope, principalID, key).Scan(&savedDigest, &result)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if savedDigest != reqDigest {
		return nil, true, fmt.Errorf("%w: idempotency key reused with different arguments", ErrConflict)
	}
	return result, true, nil
}

func (s *SQLiteStore) CreateRun(rec RunRecord, idempScope, idempKey, idempReqDigest string, idempResult []byte, events []EventEnvelope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(events) > 0 {
		last := events[len(events)-1]
		rec.LastSequence = last.Sequence
		rec.LastEventID = last.EventID
	}
	rawRun, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.checkEpochTx(tx, s.epoch); err != nil {
		return err
	}
	if idempKey != "" {
		var saved string
		err := tx.QueryRow(`SELECT req_digest FROM idempotency WHERE scope = ? AND principal_id = ? AND key = ?`,
			idempScope, rec.Principal.PrincipalID, idempKey).Scan(&saved)
		if err == nil {
			if saved != idempReqDigest {
				return fmt.Errorf("%w: idempotency key conflict", ErrConflict)
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO idempotency(scope, principal_id, key, req_digest, result_json) VALUES(?, ?, ?, ?, ?)`,
			idempScope, rec.Principal.PrincipalID, idempKey, idempReqDigest, idempResult); err != nil {
			if isSQLiteUniqueErr(err) {
				return fmt.Errorf("%w: duplicate idempotency key %q", ErrConflict, idempKey)
			}
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO runs(run_id, workflow_id, status, created_at, owner_epoch, last_sequence, last_event_id, payload_json) VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.RunID, rec.WorkflowID, rec.Status, rec.CreatedAt, rec.OwnerEpoch, rec.LastSequence, rec.LastEventID, rawRun); err != nil {
		if isSQLiteUniqueErr(err) {
			return fmt.Errorf("%w: run_id %s already exists in store (when reusing --fixed-clock with --deterministic-ids on L2/L3, use an isolated store, omit --deterministic-ids, or pass --idempotency-key)", ErrConflict, rec.RunID)
		}
		return err
	}
	if err := s.appendEventsTx(tx, rec.RunID, events); err != nil {
		if isSQLiteUniqueErr(err) {
			return fmt.Errorf("%w: duplicate event sequence for run %s", ErrConflict, rec.RunID)
		}
		return err
	}
	return tx.Commit()
}

func isSQLiteUniqueErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "PRIMARY KEY constraint failed")
}

func (s *SQLiteStore) GetRun(runID string) (RunRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw []byte
	err := s.db.QueryRow(`SELECT payload_json FROM runs WHERE run_id = ?`, runID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return RunRecord{}, ErrNotFound
	}
	if err != nil {
		return RunRecord{}, err
	}
	var rec RunRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return RunRecord{}, err
	}
	return rec, nil
}

func (s *SQLiteStore) ListRuns() ([]RunRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT payload_json FROM runs ORDER BY created_at ASC, run_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunRecord
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var rec RunRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ListNonTerminalRuns() ([]RunRecord, error) {
	all, err := s.ListRuns()
	if err != nil {
		return nil, err
	}
	var out []RunRecord
	for _, r := range all {
		if !IsTerminalRunStatus(r.Status) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *SQLiteStore) UpdateRunAndAppendEvents(run RunRecord, expectedEpoch int64, events []EventEnvelope, checkpoint *Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(events) > 0 {
		last := events[len(events)-1]
		run.LastSequence = last.Sequence
		run.LastEventID = last.EventID
	}
	rawRun, err := json.Marshal(run)
	if err != nil {
		return err
	}
	var rawCP []byte
	if checkpoint != nil {
		rawCP, err = json.Marshal(checkpoint)
		if err != nil {
			return err
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.checkEpochTx(tx, expectedEpoch); err != nil {
		return err
	}
	if err := s.appendEventsTx(tx, run.RunID, events); err != nil {
		return err
	}
	res, err := tx.Exec(`UPDATE runs SET status = ?, owner_epoch = ?, last_sequence = ?, last_event_id = ?, payload_json = ? WHERE run_id = ?`,
		run.Status, run.OwnerEpoch, run.LastSequence, run.LastEventID, rawRun, run.RunID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	if checkpoint != nil {
		if _, err := tx.Exec(`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES(?, ?, ?, ?)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, rawCP); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) ListEvents(runID string, afterSeq int64) ([]EventEnvelope, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil, sql.ErrConnDone
	}
	// Verify run exists
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM runs WHERE run_id = ?`, runID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrNotFound
	}
	rows, err := s.db.Query(`SELECT payload_json FROM events WHERE run_id = ? AND sequence > ? ORDER BY sequence ASC`, runID, afterSeq)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]EventEnvelope, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ev EventEnvelope
		if err := json.Unmarshal(raw, &ev); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetLatestCheckpoint(runID string) (*Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw []byte
	err := s.db.QueryRow(`SELECT payload_json FROM checkpoints WHERE run_id = ? ORDER BY after_sequence DESC LIMIT 1`, runID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var cp Checkpoint
	if err := json.Unmarshal(raw, &cp); err != nil {
		return nil, err
	}
	return &cp, nil
}

func (s *SQLiteStore) ListCheckpoints(runID string) ([]Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT payload_json FROM checkpoints WHERE run_id = ? ORDER BY after_sequence ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Checkpoint
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var cp Checkpoint
		if err := json.Unmarshal(raw, &cp); err != nil {
			return nil, err
		}
		out = append(out, cp)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) UpsertOperation(op OperationRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rawOp, err := json.Marshal(op)
	if err != nil {
		return err
	}
	var rawRun, rawCP []byte
	if run != nil {
		if len(events) > 0 {
			last := events[len(events)-1]
			run.LastSequence = last.Sequence
			run.LastEventID = last.EventID
		}
		rawRun, err = json.Marshal(run)
		if err != nil {
			return err
		}
	}
	if checkpoint != nil {
		rawCP, err = json.Marshal(checkpoint)
		if err != nil {
			return err
		}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.checkEpochTx(tx, expectedEpoch); err != nil {
		return err
	}
	if err := s.appendEventsTx(tx, op.RunID, events); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO operations(operation_id, run_id, status, payload_json) VALUES(?, ?, ?, ?)
		ON CONFLICT(operation_id) DO UPDATE SET status=excluded.status, payload_json=excluded.payload_json`,
		op.OperationID, op.RunID, op.Status, rawOp); err != nil {
		return err
	}
	if run != nil {
		if _, err := tx.Exec(`UPDATE runs SET status = ?, owner_epoch = ?, last_sequence = ?, last_event_id = ?, payload_json = ? WHERE run_id = ?`,
			run.Status, run.OwnerEpoch, run.LastSequence, run.LastEventID, rawRun, run.RunID); err != nil {
			return err
		}
	}
	if checkpoint != nil {
		if _, err := tx.Exec(`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES(?, ?, ?, ?)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, rawCP); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) GetOperation(opID string) (OperationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw []byte
	err := s.db.QueryRow(`SELECT payload_json FROM operations WHERE operation_id = ?`, opID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return OperationRecord{}, ErrNotFound
	}
	if err != nil {
		return OperationRecord{}, err
	}
	var op OperationRecord
	if err := json.Unmarshal(raw, &op); err != nil {
		return OperationRecord{}, err
	}
	return op, nil
}

func (s *SQLiteStore) ListOperations(runID string) ([]OperationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT payload_json FROM operations WHERE run_id = ? ORDER BY operation_id ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OperationRecord
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var op OperationRecord
		if err := json.Unmarshal(raw, &op); err != nil {
			return nil, err
		}
		out = append(out, op)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) CreateApproval(rec ApprovalRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rawApp, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	var rawRun, rawCP []byte
	if run != nil {
		if len(events) > 0 {
			last := events[len(events)-1]
			run.LastSequence = last.Sequence
			run.LastEventID = last.EventID
		}
		rawRun, err = json.Marshal(run)
		if err != nil {
			return err
		}
	}
	if checkpoint != nil {
		rawCP, err = json.Marshal(checkpoint)
		if err != nil {
			return err
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.checkEpochTx(tx, expectedEpoch); err != nil {
		return err
	}
	if err := s.appendEventsTx(tx, rec.RunID, events); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO approvals(approval_id, run_id, status, binding_digest, payload_json) VALUES(?, ?, ?, ?, ?)`,
		rec.ApprovalID, rec.RunID, rec.Status, rec.BindingDigest, rawApp); err != nil {
		return err
	}
	if run != nil {
		if _, err := tx.Exec(`UPDATE runs SET status = ?, owner_epoch = ?, last_sequence = ?, last_event_id = ?, payload_json = ? WHERE run_id = ?`,
			run.Status, run.OwnerEpoch, run.LastSequence, run.LastEventID, rawRun, run.RunID); err != nil {
			return err
		}
	}
	if checkpoint != nil {
		if _, err := tx.Exec(`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES(?, ?, ?, ?)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, rawCP); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) GetApproval(approvalID string) (ApprovalRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw []byte
	err := s.db.QueryRow(`SELECT payload_json FROM approvals WHERE approval_id = ?`, approvalID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return ApprovalRecord{}, ErrNotFound
	}
	if err != nil {
		return ApprovalRecord{}, err
	}
	var rec ApprovalRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return ApprovalRecord{}, err
	}
	return rec, nil
}

func (s *SQLiteStore) ListApprovals(runID string, onlyPending bool) ([]ApprovalRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q := `SELECT payload_json FROM approvals`
	var args []any
	var conds []string
	if runID != "" {
		conds = append(conds, `run_id = ?`)
		args = append(args, runID)
	}
	if onlyPending {
		conds = append(conds, `status = 'pending'`)
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY approval_id ASC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ApprovalRecord{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var rec ApprovalRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) DecideApprovalCAS(approvalID, expectedBindingDigest string, decision ApprovalDecision, newStatus string,
	idempPrincipal, idempKey, idempReqDigest string, expectedEpoch int64, events []EventEnvelope, runUpdate *RunRecord, checkpoint *Checkpoint) (ApprovalRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return ApprovalRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.checkEpochTx(tx, expectedEpoch); err != nil {
		return ApprovalRecord{}, err
	}
	if idempKey != "" {
		var saved string
		err := tx.QueryRow(`SELECT req_digest FROM idempotency WHERE scope = ? AND principal_id = ? AND key = ?`,
			"approval:"+approvalID, idempPrincipal, idempKey).Scan(&saved)
		if err == nil {
			if saved != idempReqDigest {
				return ApprovalRecord{}, fmt.Errorf("%w: approval idempotency conflict", ErrConflict)
			}
			var raw []byte
			if err := tx.QueryRow(`SELECT payload_json FROM approvals WHERE approval_id = ?`, approvalID).Scan(&raw); err != nil {
				return ApprovalRecord{}, err
			}
			var existing ApprovalRecord
			_ = json.Unmarshal(raw, &existing)
			return existing, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return ApprovalRecord{}, err
		}
	}
	var raw []byte
	err = tx.QueryRow(`SELECT payload_json FROM approvals WHERE approval_id = ?`, approvalID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return ApprovalRecord{}, ErrNotFound
	}
	if err != nil {
		return ApprovalRecord{}, err
	}
	var rec ApprovalRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return ApprovalRecord{}, err
	}
	if rec.Status != "pending" {
		return ApprovalRecord{}, fmt.Errorf("%w: approval %s already %s", ErrConflict, approvalID, rec.Status)
	}
	if expectedBindingDigest != "" && rec.BindingDigest != expectedBindingDigest {
		return ApprovalRecord{}, fmt.Errorf("%w: approval binding_digest mismatch", ErrConflict)
	}
	rec.Status = newStatus
	dCopy := decision
	rec.Decision = &dCopy
	newRaw, err := json.Marshal(rec)
	if err != nil {
		return ApprovalRecord{}, err
	}
	res, err := tx.Exec(`UPDATE approvals SET status = ?, payload_json = ? WHERE approval_id = ? AND status = 'pending'`,
		newStatus, newRaw, approvalID)
	if err != nil {
		return ApprovalRecord{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ApprovalRecord{}, fmt.Errorf("%w: approval compare-and-swap failed", ErrConflict)
	}
	if idempKey != "" {
		if _, err := tx.Exec(`INSERT INTO idempotency(scope, principal_id, key, req_digest, result_json) VALUES(?, ?, ?, ?, ?)`,
			"approval:"+approvalID, idempPrincipal, idempKey, idempReqDigest, newRaw); err != nil {
			return ApprovalRecord{}, err
		}
	}
	if err := s.appendEventsTx(tx, rec.RunID, events); err != nil {
		return ApprovalRecord{}, err
	}
	if runUpdate != nil {
		if len(events) > 0 {
			last := events[len(events)-1]
			runUpdate.LastSequence = last.Sequence
			runUpdate.LastEventID = last.EventID
		}
		rawRun, err := json.Marshal(runUpdate)
		if err != nil {
			return ApprovalRecord{}, err
		}
		if _, err := tx.Exec(`UPDATE runs SET status = ?, owner_epoch = ?, last_sequence = ?, last_event_id = ?, payload_json = ? WHERE run_id = ?`,
			runUpdate.Status, runUpdate.OwnerEpoch, runUpdate.LastSequence, runUpdate.LastEventID, rawRun, runUpdate.RunID); err != nil {
			return ApprovalRecord{}, err
		}
	}
	if checkpoint != nil {
		rawCP, err := json.Marshal(checkpoint)
		if err != nil {
			return ApprovalRecord{}, err
		}
		if _, err := tx.Exec(`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES(?, ?, ?, ?)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, rawCP); err != nil {
			return ApprovalRecord{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ApprovalRecord{}, err
	}
	return rec, nil
}

func (s *SQLiteStore) RecordNodeValue(val RecordedNodeValue, expectedEpoch int64, event EventEnvelope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.checkEpochTx(tx, expectedEpoch); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO node_values(run_id, node_attempt_id, key, kind, value_json, value_digest) VALUES(?, ?, ?, ?, ?, ?)`,
		val.RunID, val.NodeAttemptID, val.Key, val.Kind, val.ValueJSON, val.ValueDigest); err != nil {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	if err := s.appendEventsTx(tx, val.RunID, []EventEnvelope{event}); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE runs SET last_sequence = ?, last_event_id = ? WHERE run_id = ?`,
		event.Sequence, event.EventID, val.RunID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) GetNodeValue(runID, nodeAttemptID, key string) (RecordedNodeValue, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var val RecordedNodeValue
	err := s.db.QueryRow(`SELECT run_id, node_attempt_id, key, kind, value_json, value_digest FROM node_values WHERE run_id = ? AND node_attempt_id = ? AND key = ?`,
		runID, nodeAttemptID, key).Scan(&val.RunID, &val.NodeAttemptID, &val.Key, &val.Kind, &val.ValueJSON, &val.ValueDigest)
	if errors.Is(err, sql.ErrNoRows) {
		return RecordedNodeValue{}, false, nil
	}
	if err != nil {
		return RecordedNodeValue{}, false, err
	}
	return val, true, nil
}

func (s *SQLiteStore) SaveToolOutcome(rec ToolOutcomeRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT OR REPLACE INTO tool_outcomes(outcome_id, run_id, operation_id, payload_json) VALUES(?, ?, ?, ?)`,
		rec.OutcomeID, rec.RunID, rec.OperationID, raw)
	return err
}

func (s *SQLiteStore) ListToolOutcomes(runID string) ([]ToolOutcomeRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT payload_json FROM tool_outcomes WHERE run_id = ? ORDER BY outcome_id ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ToolOutcomeRecord
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var rec ToolOutcomeRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// CommitArtifact implements WF-PERSIST-037..039:
// unguessable staging file (O_CREATE|O_EXCL), flush, hash/size verify, atomic no-clobber rename to content-addressed path,
// then short metadata transaction + artifact.committed event.
func (s *SQLiteStore) CommitArtifact(meta cap.ArtifactRefData, data []byte, expectedEpoch int64, event EventEnvelope) (cap.ArtifactRefData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	digest := canon.DigestBytes(data)
	hexHash := strings.TrimPrefix(digest, "sha256:")
	meta.Digest = digest
	meta.SizeBytes = int64(len(data))

	// 1. Stage to unguessable file with O_CREATE|O_EXCL on same volume
	var rnd [16]byte
	_, _ = rand.Read(rnd[:])
	stageDir := filepath.Join(s.artifactRoot, ".staging")
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return cap.ArtifactRefData{}, err
	}
	stagePath := filepath.Join(stageDir, hex.EncodeToString(rnd[:])+".tmp")
	f, err := os.OpenFile(stagePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return cap.ArtifactRefData{}, err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(stagePath)
		return cap.ArtifactRefData{}, err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(stagePath)
		return cap.ArtifactRefData{}, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(stagePath)
		return cap.ArtifactRefData{}, err
	}

	// 2. Content-addressed final path with no-clobber rename
	relLocator := hexHash[:2] + "/" + hexHash
	finalPath := filepath.Join(s.artifactRoot, filepath.FromSlash(relLocator))
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		_ = os.Remove(stagePath)
		return cap.ArtifactRefData{}, err
	}
	if _, statErr := os.Stat(finalPath); errors.Is(statErr, os.ErrNotExist) {
		if err := os.Rename(stagePath, finalPath); err != nil {
			_ = os.Remove(stagePath)
			return cap.ArtifactRefData{}, err
		}
	} else {
		// Content-addressed identical digest already exists; verify existing bytes match before dropping stage file.
		existing, rerr := os.ReadFile(finalPath)
		_ = os.Remove(stagePath)
		if rerr != nil || canon.DigestBytes(existing) != digest {
			return cap.ArtifactRefData{}, ErrArtifactCorrupt
		}
	}

	// 3. Short metadata transaction + artifact.committed event
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return cap.ArtifactRefData{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return cap.ArtifactRefData{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.checkEpochTx(tx, expectedEpoch); err != nil {
		return cap.ArtifactRefData{}, err
	}
	if _, err := tx.Exec(`INSERT INTO artifacts(artifact_id, version, run_id, digest, size_bytes, private_locator, meta_json) VALUES(?, ?, ?, ?, ?, ?, ?)`,
		meta.ArtifactID, meta.Version, meta.CreatedBy.RunID, meta.Digest, meta.SizeBytes, relLocator, metaJSON); err != nil {
		return cap.ArtifactRefData{}, fmt.Errorf("%w: %v", ErrConflict, err)
	}
	if err := s.appendEventsTx(tx, meta.CreatedBy.RunID, []EventEnvelope{event}); err != nil {
		return cap.ArtifactRefData{}, err
	}
	if _, err := tx.Exec(`UPDATE runs SET last_sequence = ?, last_event_id = ? WHERE run_id = ?`,
		event.Sequence, event.EventID, meta.CreatedBy.RunID); err != nil {
		return cap.ArtifactRefData{}, err
	}
	if err := tx.Commit(); err != nil {
		return cap.ArtifactRefData{}, err
	}
	return meta, nil
}

// ReadArtifact resolves the private locator, enforces maxBytes, and verifies digest & size (WF-ARTIFACT-004, WF-PERSIST-041).
func (s *SQLiteStore) ReadArtifact(artifactID string, version int64, expectedDigest string, maxBytes uint64) ([]byte, cap.ArtifactRefData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var locator string
	var metaJSON []byte
	err := s.db.QueryRow(`SELECT private_locator, meta_json FROM artifacts WHERE artifact_id = ? AND version = ?`,
		artifactID, version).Scan(&locator, &metaJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, cap.ArtifactRefData{}, ErrNotFound
	}
	if err != nil {
		return nil, cap.ArtifactRefData{}, err
	}
	var meta cap.ArtifactRefData
	if err := json.Unmarshal(metaJSON, &meta); err != nil {
		return nil, cap.ArtifactRefData{}, err
	}
	if uint64(meta.SizeBytes) > maxBytes {
		return nil, cap.ArtifactRefData{}, fmt.Errorf("artifact size %d exceeds max_bytes %d", meta.SizeBytes, maxBytes)
	}
	fullPath := filepath.Join(s.artifactRoot, filepath.FromSlash(locator))
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, cap.ArtifactRefData{}, fmt.Errorf("%w: %v", ErrArtifactCorrupt, err)
	}
	if uint64(len(raw)) > maxBytes {
		return nil, cap.ArtifactRefData{}, fmt.Errorf("artifact size %d exceeds max_bytes %d", len(raw), maxBytes)
	}
	actualDigest := canon.DigestBytes(raw)
	if actualDigest != meta.Digest || (expectedDigest != "" && actualDigest != expectedDigest) || int64(len(raw)) != meta.SizeBytes {
		return nil, cap.ArtifactRefData{}, ErrArtifactCorrupt
	}
	return raw, meta, nil
}

func (s *SQLiteStore) ListArtifacts(runID string) ([]cap.ArtifactRefData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT meta_json FROM artifacts WHERE run_id = ? ORDER BY artifact_id ASC, version ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []cap.ArtifactRefData
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var meta cap.ArtifactRefData
		if err := json.Unmarshal(raw, &meta); err != nil {
			return nil, err
		}
		out = append(out, meta)
	}
	return out, rows.Err()
}
