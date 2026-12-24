package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
)

// PostgresOptions configures an L3 PostgreSQL-backed Store + LeaseStore.
type PostgresOptions struct {
	DSN          string
	Schema       string // optional PostgreSQL schema (default: "public")
	ArtifactKind string // "postgres" (default) or "filesystem"
	ArtifactRoot string // required when ArtifactKind == "filesystem"
	WorkerID     string // unique worker identity (auto-generated if empty)
	MaxOpenConns int32
	ReadOnly     bool
}

// PostgresStore is the L3 distributed multi-worker store backed by PostgreSQL
// with row-level worker leases, heartbeats, and per-run owner_epoch fencing.
type PostgresStore struct {
	pool         *pgxpool.Pool
	workerID     string
	artifactKind string
	artifactRoot string
	readOnly     bool
}

var _ LeaseStore = (*PostgresStore)(nil)

// OpenPostgres connects to PostgreSQL, configures connection pooling and search_path,
// and applies (or verifies in read-only mode) the WayFoundry L3 store schema.
func OpenPostgres(ctx context.Context, opts PostgresOptions) (*PostgresStore, error) {
	if strings.TrimSpace(opts.DSN) == "" {
		return nil, errors.New("postgres store requires a non-empty DSN")
	}
	schema := strings.TrimSpace(opts.Schema)
	if schema == "" {
		schema = "public"
	}
	if !validPGSchemaRe.MatchString(schema) {
		return nil, fmt.Errorf("invalid postgres schema identifier %q", schema)
	}

	artKind := strings.TrimSpace(opts.ArtifactKind)
	if artKind == "" {
		artKind = "postgres"
	}
	if artKind != "postgres" && artKind != "filesystem" {
		return nil, fmt.Errorf("unsupported postgres artifact kind %q", artKind)
	}
	if artKind == "filesystem" {
		if strings.TrimSpace(opts.ArtifactRoot) == "" {
			return nil, errors.New("filesystem artifacts require non-empty ArtifactRoot")
		}
		if !opts.ReadOnly {
			if err := os.MkdirAll(filepath.Join(opts.ArtifactRoot, ".staging"), 0o755); err != nil {
				return nil, fmt.Errorf("create artifact staging dir: %w", err)
			}
		}
	}

	workerID := strings.TrimSpace(opts.WorkerID)
	if workerID == "" {
		host, _ := os.Hostname()
		var rnd [6]byte
		_, _ = rand.Read(rnd[:])
		if host == "" {
			host = "worker"
		}
		workerID = fmt.Sprintf("%s-%d-%s", host, os.Getpid(), hex.EncodeToString(rnd[:]))
	}

	poolCfg, err := pgxpool.ParseConfig(opts.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse postgres DSN: %w", err)
	}
	if opts.MaxOpenConns > 0 {
		poolCfg.MaxConns = opts.MaxOpenConns
	} else {
		poolCfg.MaxConns = 16
	}
	if schema != "public" {
		if poolCfg.ConnConfig.RuntimeParams == nil {
			poolCfg.ConnConfig.RuntimeParams = make(map[string]string)
		}
		poolCfg.ConnConfig.RuntimeParams["search_path"] = schema
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if opts.ReadOnly {
		if err := verifyPostgresSchemaVersion(ctx, pool); err != nil {
			pool.Close()
			return nil, err
		}
	} else {
		if err := migratePostgres(ctx, pool, schema); err != nil {
			pool.Close()
			return nil, err
		}
	}

	return &PostgresStore{
		pool:         pool,
		workerID:     workerID,
		artifactKind: artKind,
		artifactRoot: opts.ArtifactRoot,
		readOnly:     opts.ReadOnly,
	}, nil
}

func (s *PostgresStore) Profile() string   { return "L3" }
func (s *PostgresStore) OwnerEpoch() int64 { return 0 } // Per-run epochs are enforced on L3.
func (s *PostgresStore) WorkerID() string  { return s.workerID }

func (s *PostgresStore) Close() error {
	if s.pool != nil {
		s.pool.Close()
		s.pool = nil
	}
	return nil
}

func (s *PostgresStore) checkWritable() error {
	if s.readOnly {
		return errors.New("WF-PERSIST-010: read-only postgres store cannot mutate state")
	}
	return nil
}

func isPGUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func hydrateRunLeaseFields(rec *RunRecord, epoch int64, owner sql.NullString, expires sql.NullTime) {
	rec.OwnerEpoch = epoch
	if owner.Valid {
		rec.LeaseOwner = owner.String
	} else {
		rec.LeaseOwner = ""
	}
	if expires.Valid {
		str := canon.FormatTimestamp(expires.Time.UTC())
		rec.LeaseExpiresAt = &str
	} else {
		rec.LeaseExpiresAt = nil
	}
}

func (s *PostgresStore) checkRunEpochTx(ctx context.Context, tx pgx.Tx, runID string, expectedEpoch int64) (int64, int64, string, error) {
	var curEpoch, lastSeq int64
	var lastEvID string
	err := tx.QueryRow(ctx, `SELECT owner_epoch, last_sequence, last_event_id FROM runs WHERE run_id = $1 FOR UPDATE`, runID).
		Scan(&curEpoch, &lastSeq, &lastEvID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, "", ErrNotFound
	}
	if err != nil {
		return 0, 0, "", err
	}
	if expectedEpoch > 0 && curEpoch != expectedEpoch {
		return 0, 0, "", fmt.Errorf("%w: run %s expected epoch %d, store has %d", ErrStaleOwnerEpoch, runID, expectedEpoch, curEpoch)
	}
	return curEpoch, lastSeq, lastEvID, nil
}

func (s *PostgresStore) appendEventsTx(ctx context.Context, tx pgx.Tx, runID string, events []EventEnvelope) error {
	if len(events) == 0 {
		return nil
	}
	var lastSeq int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(sequence), 0) FROM events WHERE run_id = $1`, runID).Scan(&lastSeq); err != nil {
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
		if _, err := tx.Exec(ctx,
			`INSERT INTO events(run_id, sequence, event_id, type, payload_json) VALUES($1, $2, $3, $4, $5)`,
			ev.RunID, ev.Sequence, ev.EventID, ev.Type, raw); err != nil {
			if isPGUniqueViolation(err) {
				return fmt.Errorf("%w: %v", ErrConflict, err)
			}
			return err
		}
		expected++
	}
	return nil
}

// ClaimNextRun atomically claims one queued run or expired running run via FOR UPDATE SKIP LOCKED.
func (s *PostgresStore) ClaimNextRun(ctx context.Context, workerID string, leaseTTL time.Duration) (*ClaimedRun, error) {
	if err := s.checkWritable(); err != nil {
		return nil, err
	}
	if workerID == "" {
		workerID = s.workerID
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var runID, status string
	var prevOwner sql.NullString
	var prevEpoch int64
	var payload []byte
	err = tx.QueryRow(ctx, `
		SELECT run_id, status, lease_owner, owner_epoch, payload_json
		FROM runs
		WHERE (status = 'queued' AND (lease_expires_at IS NULL OR lease_expires_at <= NOW()))
		   OR (status = 'running' AND (lease_expires_at IS NULL OR lease_expires_at <= NOW()))
		ORDER BY created_at ASC, run_id ASC
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	`).Scan(&runID, &status, &prevOwner, &prevEpoch, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var rec RunRecord
	if err := json.Unmarshal(payload, &rec); err != nil {
		return nil, err
	}
	newEpoch := prevEpoch + 1
	var expTime time.Time
	err = tx.QueryRow(ctx, `
		UPDATE runs
		SET owner_epoch = $1,
		    lease_owner = $2,
		    lease_expires_at = NOW() + ($3 * INTERVAL '1 millisecond'),
		    updated_at = NOW()
		WHERE run_id = $4
		RETURNING lease_expires_at
	`, newEpoch, workerID, leaseTTL.Milliseconds(), runID).Scan(&expTime)
	if err != nil {
		return nil, err
	}

	expStr := canon.FormatTimestamp(expTime.UTC())
	rec.OwnerEpoch = newEpoch
	rec.LeaseOwner = workerID
	rec.LeaseExpiresAt = &expStr
	updatedPayload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE runs SET payload_json = $1 WHERE run_id = $2`, updatedPayload, runID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &ClaimedRun{
		Run:           rec,
		NeedsRecovery: status == "running",
		PreviousOwner: prevOwner.String,
	}, nil
}

// ClaimRun atomically claims a specific non-terminal run if no other worker holds a live lease.
func (s *PostgresStore) ClaimRun(ctx context.Context, runID, workerID string, leaseTTL time.Duration) (*ClaimedRun, error) {
	if err := s.checkWritable(); err != nil {
		return nil, err
	}
	if workerID == "" {
		workerID = s.workerID
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var prevOwner sql.NullString
	var prevExp sql.NullTime
	var prevEpoch int64
	var payload []byte
	var dbNow time.Time
	err = tx.QueryRow(ctx, `
		SELECT status, lease_owner, lease_expires_at, owner_epoch, payload_json, NOW()
		FROM runs
		WHERE run_id = $1
		FOR UPDATE
	`, runID).Scan(&status, &prevOwner, &prevExp, &prevEpoch, &payload, &dbNow)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if IsTerminalRunStatus(status) {
		return nil, fmt.Errorf("%w: run %s is terminal (%s)", ErrConflict, runID, status)
	}
	if prevOwner.Valid && prevOwner.String != "" && prevOwner.String != workerID && prevExp.Valid && prevExp.Time.After(dbNow) {
		return nil, fmt.Errorf("%w: run %s leased by %s until %s", ErrLeaseHeld, runID, prevOwner.String, canon.FormatTimestamp(prevExp.Time.UTC()))
	}

	var rec RunRecord
	if err := json.Unmarshal(payload, &rec); err != nil {
		return nil, err
	}
	newEpoch := prevEpoch + 1
	var expTime time.Time
	err = tx.QueryRow(ctx, `
		UPDATE runs
		SET owner_epoch = $1,
		    lease_owner = $2,
		    lease_expires_at = NOW() + ($3 * INTERVAL '1 millisecond'),
		    updated_at = NOW()
		WHERE run_id = $4
		RETURNING lease_expires_at
	`, newEpoch, workerID, leaseTTL.Milliseconds(), runID).Scan(&expTime)
	if err != nil {
		return nil, err
	}

	expStr := canon.FormatTimestamp(expTime.UTC())
	rec.OwnerEpoch = newEpoch
	rec.LeaseOwner = workerID
	rec.LeaseExpiresAt = &expStr
	updatedPayload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE runs SET payload_json = $1 WHERE run_id = $2`, updatedPayload, runID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &ClaimedRun{
		Run:           rec,
		NeedsRecovery: status == "running",
		PreviousOwner: prevOwner.String,
	}, nil
}

// RenewLease extends the lease deadline only if workerID still holds expectedEpoch.
func (s *PostgresStore) RenewLease(ctx context.Context, runID, workerID string, expectedEpoch int64, leaseTTL time.Duration) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	if workerID == "" {
		workerID = s.workerID
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE runs
		SET lease_expires_at = NOW() + ($1 * INTERVAL '1 millisecond'),
		    updated_at = NOW()
		WHERE run_id = $2
		  AND lease_owner = $3
		  AND owner_epoch = $4
	`, leaseTTL.Milliseconds(), runID, workerID, expectedEpoch)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: lease lost for run %s (worker=%s epoch=%d)", ErrStaleOwnerEpoch, runID, workerID, expectedEpoch)
	}
	return nil
}

// ReleaseLease clears the worker lease if still owned by workerID at expectedEpoch.
func (s *PostgresStore) ReleaseLease(ctx context.Context, runID, workerID string, expectedEpoch int64) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	if workerID == "" {
		workerID = s.workerID
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE runs
		SET lease_owner = NULL,
		    lease_expires_at = NULL,
		    updated_at = NOW()
		WHERE run_id = $1
		  AND lease_owner = $2
		  AND owner_epoch = $3
	`, runID, workerID, expectedEpoch)
	return err
}

func (s *PostgresStore) CheckIdempotency(scope, principalID, key, reqDigest string) ([]byte, bool, error) {
	if key == "" {
		return nil, false, nil
	}
	ctx := context.Background()
	var storedDigest string
	var resultJSON []byte
	err := s.pool.QueryRow(ctx,
		`SELECT req_digest, result_json FROM idempotency WHERE scope = $1 AND principal_id = $2 AND key = $3`,
		scope, principalID, key).Scan(&storedDigest, &resultJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if storedDigest != reqDigest {
		return nil, true, fmt.Errorf("%w: idempotency key reused with different arguments", ErrConflict)
	}
	return resultJSON, true, nil
}

func (s *PostgresStore) CreateRun(rec RunRecord, idempScope, idempKey, idempReqDigest string, idempResult []byte, events []EventEnvelope) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	ctx := context.Background()
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if idempKey != "" {
		var existingDigest string
		err := tx.QueryRow(ctx,
			`SELECT req_digest FROM idempotency WHERE scope = $1 AND principal_id = $2 AND key = $3`,
			idempScope, rec.Principal.PrincipalID, idempKey).Scan(&existingDigest)
		if err == nil {
			if existingDigest != idempReqDigest {
				return fmt.Errorf("%w: idempotency key conflict", ErrConflict)
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO idempotency(scope, principal_id, key, req_digest, result_json) VALUES($1, $2, $3, $4, $5)`,
			idempScope, rec.Principal.PrincipalID, idempKey, idempReqDigest, idempResult); err != nil {
			if isPGUniqueViolation(err) {
				return fmt.Errorf("%w: %v", ErrConflict, err)
			}
			return err
		}
	}

	if len(events) > 0 {
		last := events[len(events)-1]
		rec.LastSequence = last.Sequence
		rec.LastEventID = last.EventID
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO runs(run_id, workflow_id, status, created_at, owner_epoch, last_sequence, last_event_id, payload_json)
		 VALUES($1, $2, $3, $4, $5, $6, $7, $8)`,
		rec.RunID, rec.WorkflowID, rec.Status, rec.CreatedAt, rec.OwnerEpoch, rec.LastSequence, rec.LastEventID, raw); err != nil {
		if isPGUniqueViolation(err) {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		return err
	}
	if err := s.appendEventsTx(ctx, tx, rec.RunID, events); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) GetRun(runID string) (RunRecord, error) {
	ctx := context.Background()
	var raw []byte
	var epoch int64
	var owner sql.NullString
	var exp sql.NullTime
	err := s.pool.QueryRow(ctx,
		`SELECT payload_json, owner_epoch, lease_owner, lease_expires_at FROM runs WHERE run_id = $1`, runID).
		Scan(&raw, &epoch, &owner, &exp)
	if errors.Is(err, pgx.ErrNoRows) {
		return RunRecord{}, ErrNotFound
	}
	if err != nil {
		return RunRecord{}, err
	}
	var rec RunRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return RunRecord{}, err
	}
	hydrateRunLeaseFields(&rec, epoch, owner, exp)
	return rec, nil
}

func (s *PostgresStore) ListRuns() ([]RunRecord, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx,
		`SELECT payload_json, owner_epoch, lease_owner, lease_expires_at FROM runs ORDER BY created_at ASC, run_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunRecord
	for rows.Next() {
		var raw []byte
		var epoch int64
		var owner sql.NullString
		var exp sql.NullTime
		if err := rows.Scan(&raw, &epoch, &owner, &exp); err != nil {
			return nil, err
		}
		var rec RunRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, err
		}
		hydrateRunLeaseFields(&rec, epoch, owner, exp)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *PostgresStore) ListNonTerminalRuns() ([]RunRecord, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx,
		`SELECT payload_json, owner_epoch, lease_owner, lease_expires_at
		 FROM runs
		 WHERE status IN ('queued', 'running', 'waiting_approval', 'suspended')
		 ORDER BY run_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunRecord
	for rows.Next() {
		var raw []byte
		var epoch int64
		var owner sql.NullString
		var exp sql.NullTime
		if err := rows.Scan(&raw, &epoch, &owner, &exp); err != nil {
			return nil, err
		}
		var rec RunRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, err
		}
		hydrateRunLeaseFields(&rec, epoch, owner, exp)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *PostgresStore) UpdateRunAndAppendEvents(run RunRecord, expectedEpoch int64, events []EventEnvelope, checkpoint *Checkpoint) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	ctx := context.Background()
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	curEpoch, _, _, err := s.checkRunEpochTx(ctx, tx, run.RunID, expectedEpoch)
	if err != nil {
		return err
	}
	if err := s.appendEventsTx(ctx, tx, run.RunID, events); err != nil {
		return err
	}
	if len(events) > 0 {
		last := events[len(events)-1]
		run.LastSequence = last.Sequence
		run.LastEventID = last.EventID
	}
	run.OwnerEpoch = curEpoch
	raw, err := json.Marshal(run)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE runs SET status = $1, last_sequence = $2, last_event_id = $3, updated_at = NOW(), payload_json = $4 WHERE run_id = $5`,
		run.Status, run.LastSequence, run.LastEventID, raw, run.RunID); err != nil {
		return err
	}
	if checkpoint != nil {
		cpRaw, err := json.Marshal(checkpoint)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES($1, $2, $3, $4)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, cpRaw); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) ListEvents(runID string, afterSeq int64) ([]EventEnvelope, error) {
	ctx := context.Background()
	var exists int
	if err := s.pool.QueryRow(ctx, `SELECT 1 FROM runs WHERE run_id = $1`, runID).Scan(&exists); errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT payload_json FROM events WHERE run_id = $1 AND sequence > $2 ORDER BY sequence ASC`,
		runID, afterSeq)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EventEnvelope{}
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

func (s *PostgresStore) GetLatestCheckpoint(runID string) (*Checkpoint, error) {
	ctx := context.Background()
	var raw []byte
	err := s.pool.QueryRow(ctx,
		`SELECT payload_json FROM checkpoints WHERE run_id = $1 ORDER BY after_sequence DESC LIMIT 1`, runID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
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

func (s *PostgresStore) ListCheckpoints(runID string) ([]Checkpoint, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx,
		`SELECT payload_json FROM checkpoints WHERE run_id = $1 ORDER BY after_sequence ASC`, runID)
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

func (s *PostgresStore) UpsertOperation(op OperationRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	ctx := context.Background()
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	curEpoch, _, _, err := s.checkRunEpochTx(ctx, tx, op.RunID, expectedEpoch)
	if err != nil {
		return err
	}
	if err := s.appendEventsTx(ctx, tx, op.RunID, events); err != nil {
		return err
	}
	opRaw, err := json.Marshal(op)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO operations(operation_id, run_id, status, payload_json)
		 VALUES($1, $2, $3, $4)
		 ON CONFLICT (operation_id) DO UPDATE SET status = EXCLUDED.status, payload_json = EXCLUDED.payload_json`,
		op.OperationID, op.RunID, op.Status, opRaw); err != nil {
		return err
	}
	if run != nil {
		rCopy := *run
		rCopy.OwnerEpoch = curEpoch
		if len(events) > 0 {
			last := events[len(events)-1]
			rCopy.LastSequence = last.Sequence
			rCopy.LastEventID = last.EventID
		}
		runRaw, err := json.Marshal(rCopy)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE runs SET status = $1, last_sequence = $2, last_event_id = $3, updated_at = NOW(), payload_json = $4 WHERE run_id = $5`,
			rCopy.Status, rCopy.LastSequence, rCopy.LastEventID, runRaw, rCopy.RunID); err != nil {
			return err
		}
	}
	if checkpoint != nil {
		cpRaw, err := json.Marshal(checkpoint)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES($1, $2, $3, $4)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, cpRaw); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) GetOperation(opID string) (OperationRecord, error) {
	ctx := context.Background()
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT payload_json FROM operations WHERE operation_id = $1`, opID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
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

func (s *PostgresStore) ListOperations(runID string) ([]OperationRecord, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT payload_json FROM operations WHERE run_id = $1 ORDER BY operation_id ASC`, runID)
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

func (s *PostgresStore) CreateApproval(rec ApprovalRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	ctx := context.Background()
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	curEpoch, _, _, err := s.checkRunEpochTx(ctx, tx, rec.RunID, expectedEpoch)
	if err != nil {
		return err
	}
	if err := s.appendEventsTx(ctx, tx, rec.RunID, events); err != nil {
		return err
	}
	apRaw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO approvals(approval_id, run_id, status, binding_digest, payload_json) VALUES($1, $2, $3, $4, $5)`,
		rec.ApprovalID, rec.RunID, rec.Status, rec.BindingDigest, apRaw); err != nil {
		if isPGUniqueViolation(err) {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		return err
	}
	if run != nil {
		rCopy := *run
		rCopy.OwnerEpoch = curEpoch
		if len(events) > 0 {
			last := events[len(events)-1]
			rCopy.LastSequence = last.Sequence
			rCopy.LastEventID = last.EventID
		}
		runRaw, err := json.Marshal(rCopy)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE runs SET status = $1, last_sequence = $2, last_event_id = $3, updated_at = NOW(), payload_json = $4 WHERE run_id = $5`,
			rCopy.Status, rCopy.LastSequence, rCopy.LastEventID, runRaw, rCopy.RunID); err != nil {
			return err
		}
	}
	if checkpoint != nil {
		cpRaw, err := json.Marshal(checkpoint)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES($1, $2, $3, $4)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, cpRaw); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) GetApproval(approvalID string) (ApprovalRecord, error) {
	ctx := context.Background()
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT payload_json FROM approvals WHERE approval_id = $1`, approvalID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return ApprovalRecord{}, ErrNotFound
	}
	if err != nil {
		return ApprovalRecord{}, err
	}
	var ap ApprovalRecord
	if err := json.Unmarshal(raw, &ap); err != nil {
		return ApprovalRecord{}, err
	}
	return ap, nil
}

func (s *PostgresStore) ListApprovals(runID string, onlyPending bool) ([]ApprovalRecord, error) {
	ctx := context.Background()
	var (
		rows pgx.Rows
		err  error
	)
	switch {
	case runID != "" && onlyPending:
		rows, err = s.pool.Query(ctx, `SELECT payload_json FROM approvals WHERE run_id = $1 AND status = 'pending' ORDER BY approval_id ASC`, runID)
	case runID != "":
		rows, err = s.pool.Query(ctx, `SELECT payload_json FROM approvals WHERE run_id = $1 ORDER BY approval_id ASC`, runID)
	case onlyPending:
		rows, err = s.pool.Query(ctx, `SELECT payload_json FROM approvals WHERE status = 'pending' ORDER BY approval_id ASC`)
	default:
		rows, err = s.pool.Query(ctx, `SELECT payload_json FROM approvals ORDER BY approval_id ASC`)
	}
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
		var ap ApprovalRecord
		if err := json.Unmarshal(raw, &ap); err != nil {
			return nil, err
		}
		out = append(out, ap)
	}
	return out, rows.Err()
}

func (s *PostgresStore) DecideApprovalCAS(
	approvalID, expectedBindingDigest string,
	decision ApprovalDecision,
	newStatus string,
	idempPrincipal, idempKey, idempReqDigest string,
	expectedEpoch int64,
	events []EventEnvelope,
	runUpdate *RunRecord,
	checkpoint *Checkpoint,
) (ApprovalRecord, error) {
	if err := s.checkWritable(); err != nil {
		return ApprovalRecord{}, err
	}
	ctx := context.Background()
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return ApprovalRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if idempKey != "" {
		var prevDigest string
		var prevRes []byte
		err := tx.QueryRow(ctx,
			`SELECT req_digest, result_json FROM idempotency WHERE scope = 'decide_approval' AND principal_id = $1 AND key = $2`,
			idempPrincipal, idempKey).Scan(&prevDigest, &prevRes)
		if err == nil {
			if prevDigest != idempReqDigest {
				return ApprovalRecord{}, fmt.Errorf("%w: approval idempotency conflict", ErrConflict)
			}
			var prev ApprovalRecord
			if uerr := json.Unmarshal(prevRes, &prev); uerr == nil {
				return prev, nil
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return ApprovalRecord{}, err
		}
	}

	var apRaw []byte
	err = tx.QueryRow(ctx, `SELECT payload_json FROM approvals WHERE approval_id = $1 FOR UPDATE`, approvalID).Scan(&apRaw)
	if errors.Is(err, pgx.ErrNoRows) {
		return ApprovalRecord{}, ErrNotFound
	}
	if err != nil {
		return ApprovalRecord{}, err
	}
	var ap ApprovalRecord
	if err := json.Unmarshal(apRaw, &ap); err != nil {
		return ApprovalRecord{}, err
	}

	curEpoch, lastSeq, lastEvID, err := s.checkRunEpochTx(ctx, tx, ap.RunID, expectedEpoch)
	if err != nil {
		return ApprovalRecord{}, err
	}
	if ap.Status != "pending" {
		return ApprovalRecord{}, fmt.Errorf("%w: approval %s already %s", ErrConflict, approvalID, ap.Status)
	}
	if expectedBindingDigest != "" && ap.BindingDigest != expectedBindingDigest {
		return ApprovalRecord{}, fmt.Errorf("%w: binding_digest mismatch", ErrConflict)
	}

	// Rebase event sequence numbers inside the locked run transaction so concurrent API nodes stay strictly monotonic.
	rebased := make([]EventEnvelope, len(events))
	copy(rebased, events)
	seq := lastSeq
	lastEv := lastEvID
	for i := range rebased {
		seq++
		rebased[i].Sequence = seq
		if lastEv != "" {
			c := lastEv
			rebased[i].CausationEventID = &c
		}
		lastEv = rebased[i].EventID
	}
	if err := s.appendEventsTx(ctx, tx, ap.RunID, rebased); err != nil {
		return ApprovalRecord{}, err
	}

	decCopy := decision
	ap.Status = newStatus
	ap.Decision = &decCopy
	updatedApRaw, err := json.Marshal(ap)
	if err != nil {
		return ApprovalRecord{}, err
	}
	tag, err := tx.Exec(ctx,
		`UPDATE approvals SET status = $1, payload_json = $2 WHERE approval_id = $3 AND status = 'pending' AND binding_digest = $4`,
		newStatus, updatedApRaw, approvalID, ap.BindingDigest)
	if err != nil {
		return ApprovalRecord{}, err
	}
	if tag.RowsAffected() != 1 {
		return ApprovalRecord{}, fmt.Errorf("%w: approval CAS failed for %s", ErrConflict, approvalID)
	}

	if runUpdate != nil {
		rCopy := *runUpdate
		rCopy.OwnerEpoch = curEpoch
		if len(rebased) > 0 {
			rCopy.LastSequence = seq
			rCopy.LastEventID = lastEv
		}
		runRaw, err := json.Marshal(rCopy)
		if err != nil {
			return ApprovalRecord{}, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE runs SET status = $1, last_sequence = $2, last_event_id = $3, updated_at = NOW(), payload_json = $4 WHERE run_id = $5`,
			rCopy.Status, rCopy.LastSequence, rCopy.LastEventID, runRaw, rCopy.RunID); err != nil {
			return ApprovalRecord{}, err
		}
	} else if len(rebased) > 0 {
		var curPayload []byte
		if err := tx.QueryRow(ctx, `SELECT payload_json FROM runs WHERE run_id = $1`, ap.RunID).Scan(&curPayload); err == nil {
			var curRun RunRecord
			if json.Unmarshal(curPayload, &curRun) == nil {
				curRun.LastSequence = seq
				curRun.LastEventID = lastEv
				curRun.OwnerEpoch = curEpoch
				if rawRun, merr := json.Marshal(curRun); merr == nil {
					_, _ = tx.Exec(ctx,
						`UPDATE runs SET last_sequence = $1, last_event_id = $2, updated_at = NOW(), payload_json = $3 WHERE run_id = $4`,
						seq, lastEv, rawRun, ap.RunID)
				}
			}
		}
	}

	if checkpoint != nil {
		cpRaw, err := json.Marshal(checkpoint)
		if err != nil {
			return ApprovalRecord{}, err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO checkpoints(checkpoint_id, run_id, after_sequence, payload_json) VALUES($1, $2, $3, $4)`,
			checkpoint.CheckpointID, checkpoint.RunID, checkpoint.AfterSequence, cpRaw); err != nil {
			return ApprovalRecord{}, err
		}
	}
	if idempKey != "" {
		if _, err := tx.Exec(ctx,
			`INSERT INTO idempotency(scope, principal_id, key, req_digest, result_json) VALUES('decide_approval', $1, $2, $3, $4)`,
			idempPrincipal, idempKey, idempReqDigest, updatedApRaw); err != nil {
			if isPGUniqueViolation(err) {
				return ApprovalRecord{}, fmt.Errorf("%w: %v", ErrConflict, err)
			}
			return ApprovalRecord{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ApprovalRecord{}, err
	}
	return ap, nil
}

func (s *PostgresStore) RecordNodeValue(val RecordedNodeValue, expectedEpoch int64, event EventEnvelope) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	ctx := context.Background()
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, _, _, err := s.checkRunEpochTx(ctx, tx, val.RunID, expectedEpoch); err != nil {
		return err
	}
	var existing int
	err = tx.QueryRow(ctx,
		`SELECT 1 FROM node_values WHERE run_id = $1 AND node_attempt_id = $2 AND key = $3`,
		val.RunID, val.NodeAttemptID, val.Key).Scan(&existing)
	if err == nil {
		return nil // idempotent replay
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO node_values(run_id, node_attempt_id, key, kind, value_json, value_digest) VALUES($1, $2, $3, $4, $5, $6)`,
		val.RunID, val.NodeAttemptID, val.Key, val.Kind, val.ValueJSON, val.ValueDigest); err != nil {
		return err
	}
	if err := s.appendEventsTx(ctx, tx, val.RunID, []EventEnvelope{event}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE runs SET last_sequence = $1, last_event_id = $2, updated_at = NOW() WHERE run_id = $3`,
		event.Sequence, event.EventID, val.RunID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) GetNodeValue(runID, nodeAttemptID, key string) (RecordedNodeValue, bool, error) {
	ctx := context.Background()
	var val RecordedNodeValue
	val.RunID = runID
	val.NodeAttemptID = nodeAttemptID
	val.Key = key
	err := s.pool.QueryRow(ctx,
		`SELECT kind, value_json, value_digest FROM node_values WHERE run_id = $1 AND node_attempt_id = $2 AND key = $3`,
		runID, nodeAttemptID, key).Scan(&val.Kind, &val.ValueJSON, &val.ValueDigest)
	if errors.Is(err, pgx.ErrNoRows) {
		return RecordedNodeValue{}, false, nil
	}
	if err != nil {
		return RecordedNodeValue{}, false, err
	}
	return val, true, nil
}

func (s *PostgresStore) SaveToolOutcome(rec ToolOutcomeRecord) error {
	if err := s.checkWritable(); err != nil {
		return err
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(context.Background(),
		`INSERT INTO tool_outcomes(outcome_id, run_id, operation_id, payload_json)
		 VALUES($1, $2, $3, $4)
		 ON CONFLICT (outcome_id) DO UPDATE SET payload_json = EXCLUDED.payload_json`,
		rec.OutcomeID, rec.RunID, rec.OperationID, raw)
	return err
}

func (s *PostgresStore) ListToolOutcomes(runID string) ([]ToolOutcomeRecord, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT payload_json FROM tool_outcomes WHERE run_id = $1 ORDER BY outcome_id ASC`, runID)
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

func (s *PostgresStore) CommitArtifact(meta cap.ArtifactRefData, data []byte, expectedEpoch int64, event EventEnvelope) (cap.ArtifactRefData, error) {
	if err := s.checkWritable(); err != nil {
		return cap.ArtifactRefData{}, err
	}
	digest := canon.DigestBytes(data)
	hexHash := strings.TrimPrefix(digest, "sha256:")
	meta.Digest = digest
	meta.SizeBytes = int64(len(data))

	relLocator := "pgblob:" + digest
	if s.artifactKind == "filesystem" {
		relLocator = hexHash[:2] + "/" + hexHash
		if err := writeContentAddressedFile(s.artifactRoot, relLocator, digest, data); err != nil {
			return cap.ArtifactRefData{}, err
		}
	}

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return cap.ArtifactRefData{}, err
	}

	ctx := context.Background()
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return cap.ArtifactRefData{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, _, _, err := s.checkRunEpochTx(ctx, tx, meta.CreatedBy.RunID, expectedEpoch); err != nil {
		return cap.ArtifactRefData{}, err
	}
	if s.artifactKind == "postgres" {
		if _, err := tx.Exec(ctx,
			`INSERT INTO artifact_blobs(digest, size_bytes, data) VALUES($1, $2, $3) ON CONFLICT (digest) DO NOTHING`,
			meta.Digest, meta.SizeBytes, data); err != nil {
			return cap.ArtifactRefData{}, err
		}
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO artifacts(artifact_id, version, run_id, digest, size_bytes, private_locator, meta_json)
		 VALUES($1, $2, $3, $4, $5, $6, $7)`,
		meta.ArtifactID, meta.Version, meta.CreatedBy.RunID, meta.Digest, meta.SizeBytes, relLocator, metaJSON); err != nil {
		if isPGUniqueViolation(err) {
			return cap.ArtifactRefData{}, fmt.Errorf("%w: %v", ErrConflict, err)
		}
		return cap.ArtifactRefData{}, err
	}
	if err := s.appendEventsTx(ctx, tx, meta.CreatedBy.RunID, []EventEnvelope{event}); err != nil {
		return cap.ArtifactRefData{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE runs SET last_sequence = $1, last_event_id = $2, updated_at = NOW() WHERE run_id = $3`,
		event.Sequence, event.EventID, meta.CreatedBy.RunID); err != nil {
		return cap.ArtifactRefData{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return cap.ArtifactRefData{}, err
	}
	return meta, nil
}

func (s *PostgresStore) ReadArtifact(artifactID string, version int64, expectedDigest string, maxBytes uint64) ([]byte, cap.ArtifactRefData, error) {
	ctx := context.Background()
	var locator string
	var metaJSON []byte
	err := s.pool.QueryRow(ctx,
		`SELECT private_locator, meta_json FROM artifacts WHERE artifact_id = $1 AND version = $2`,
		artifactID, version).Scan(&locator, &metaJSON)
	if errors.Is(err, pgx.ErrNoRows) {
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

	var raw []byte
	if strings.HasPrefix(locator, "pgblob:") {
		err = s.pool.QueryRow(ctx, `SELECT data FROM artifact_blobs WHERE digest = $1`, meta.Digest).Scan(&raw)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, cap.ArtifactRefData{}, ErrArtifactCorrupt
		}
		if err != nil {
			return nil, cap.ArtifactRefData{}, err
		}
	} else {
		fullPath := filepath.Join(s.artifactRoot, filepath.FromSlash(locator))
		raw, err = os.ReadFile(fullPath)
		if err != nil {
			return nil, cap.ArtifactRefData{}, fmt.Errorf("%w: %v", ErrArtifactCorrupt, err)
		}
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

func (s *PostgresStore) ListArtifacts(runID string) ([]cap.ArtifactRefData, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx,
		`SELECT meta_json FROM artifacts WHERE run_id = $1 ORDER BY artifact_id ASC, version ASC`, runID)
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

func writeContentAddressedFile(artifactRoot, relLocator, digest string, data []byte) error {
	var rnd [16]byte
	_, _ = rand.Read(rnd[:])
	stageDir := filepath.Join(artifactRoot, ".staging")
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return err
	}
	stagePath := filepath.Join(stageDir, hex.EncodeToString(rnd[:])+".tmp")
	f, err := os.OpenFile(stagePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(stagePath)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(stagePath)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(stagePath)
		return err
	}
	finalPath := filepath.Join(artifactRoot, filepath.FromSlash(relLocator))
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		_ = os.Remove(stagePath)
		return err
	}
	if _, statErr := os.Stat(finalPath); errors.Is(statErr, os.ErrNotExist) {
		if err := os.Rename(stagePath, finalPath); err != nil {
			_ = os.Remove(stagePath)
			return err
		}
		return nil
	}
	existing, rerr := os.ReadFile(finalPath)
	_ = os.Remove(stagePath)
	if rerr != nil || canon.DigestBytes(existing) != digest {
		return ErrArtifactCorrupt
	}
	return nil
}
