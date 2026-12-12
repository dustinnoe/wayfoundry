package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pgMigrationLockKey int64 = 0x57464d4947520001 // "WFMIGR\x00\x01"

var validPGSchemaRe = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

const postgresSchemaDDL = `
CREATE TABLE IF NOT EXISTS store_meta (
	key TEXT PRIMARY KEY,
	value BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS runs (
	run_id TEXT PRIMARY KEY,
	workflow_id TEXT NOT NULL,
	status TEXT NOT NULL,
	created_at TEXT NOT NULL,
	owner_epoch BIGINT NOT NULL DEFAULT 0,
	lease_owner TEXT,
	lease_expires_at TIMESTAMPTZ,
	last_sequence BIGINT NOT NULL,
	last_event_id TEXT NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	payload_json BYTEA NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_runs_claimable
	ON runs (status, lease_expires_at, created_at)
	WHERE status IN ('queued', 'running');

CREATE TABLE IF NOT EXISTS events (
	run_id TEXT NOT NULL REFERENCES runs(run_id),
	sequence BIGINT NOT NULL,
	event_id TEXT NOT NULL UNIQUE,
	type TEXT NOT NULL,
	payload_json BYTEA NOT NULL,
	PRIMARY KEY (run_id, sequence)
);

CREATE TABLE IF NOT EXISTS checkpoints (
	checkpoint_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL REFERENCES runs(run_id),
	after_sequence BIGINT NOT NULL,
	payload_json BYTEA NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_checkpoints_run_seq
	ON checkpoints (run_id, after_sequence DESC);

CREATE TABLE IF NOT EXISTS operations (
	operation_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL REFERENCES runs(run_id),
	status TEXT NOT NULL,
	payload_json BYTEA NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_operations_run_status
	ON operations (run_id, status);

CREATE TABLE IF NOT EXISTS approvals (
	approval_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL REFERENCES runs(run_id),
	status TEXT NOT NULL,
	binding_digest TEXT NOT NULL,
	payload_json BYTEA NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_approvals_run_status
	ON approvals (run_id, status);

CREATE TABLE IF NOT EXISTS node_values (
	run_id TEXT NOT NULL REFERENCES runs(run_id),
	node_attempt_id TEXT NOT NULL,
	key TEXT NOT NULL,
	kind TEXT NOT NULL,
	value_json BYTEA NOT NULL,
	value_digest TEXT NOT NULL,
	PRIMARY KEY (run_id, node_attempt_id, key)
);

CREATE TABLE IF NOT EXISTS tool_outcomes (
	outcome_id TEXT PRIMARY KEY,
	run_id TEXT NOT NULL REFERENCES runs(run_id),
	operation_id TEXT NOT NULL,
	payload_json BYTEA NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tool_outcomes_run
	ON tool_outcomes (run_id, outcome_id);

CREATE TABLE IF NOT EXISTS idempotency (
	scope TEXT NOT NULL,
	principal_id TEXT NOT NULL,
	key TEXT NOT NULL,
	req_digest TEXT NOT NULL,
	result_json BYTEA,
	PRIMARY KEY (scope, principal_id, key)
);

CREATE TABLE IF NOT EXISTS artifact_blobs (
	digest TEXT PRIMARY KEY,
	size_bytes BIGINT NOT NULL,
	data BYTEA NOT NULL
);

CREATE TABLE IF NOT EXISTS artifacts (
	artifact_id TEXT NOT NULL,
	version BIGINT NOT NULL,
	run_id TEXT NOT NULL REFERENCES runs(run_id),
	digest TEXT NOT NULL,
	size_bytes BIGINT NOT NULL,
	private_locator TEXT NOT NULL,
	meta_json BYTEA NOT NULL,
	PRIMARY KEY (artifact_id, version)
);

CREATE INDEX IF NOT EXISTS idx_artifacts_run
	ON artifacts (run_id, artifact_id, version);
`

func migratePostgres(ctx context.Context, pool *pgxpool.Pool, schema string) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin postgres migration tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize concurrent worker startups cleanly using a transaction-scoped advisory lock.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, pgMigrationLockKey); err != nil {
		return fmt.Errorf("acquire postgres migration advisory lock: %w", err)
	}

	if schema != "" && schema != "public" {
		if _, err := tx.Exec(ctx, fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS %s`, pgx.Identifier{schema}.Sanitize())); err != nil {
			return fmt.Errorf("create postgres schema %q: %w", schema, err)
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf(`SET LOCAL search_path TO %s`, pgx.Identifier{schema}.Sanitize())); err != nil {
			return fmt.Errorf("set local search_path %q: %w", schema, err)
		}
	}

	if _, err := tx.Exec(ctx, postgresSchemaDDL); err != nil {
		return fmt.Errorf("apply postgres store schema: %w", err)
	}

	var ver int
	err = tx.QueryRow(ctx, `SELECT value FROM store_meta WHERE key = 'schema_version'`).Scan(&ver)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := tx.Exec(ctx, `INSERT INTO store_meta(key, value) VALUES('schema_version', $1)`, CurrentStoreSchemaVersion); err != nil {
			return fmt.Errorf("init postgres schema_version: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("read postgres schema_version: %w", err)
	} else if ver > CurrentStoreSchemaVersion {
		return fmt.Errorf("%w: postgres store schema version %d > supported %d", ErrUnsupportedSchema, ver, CurrentStoreSchemaVersion)
	}

	return tx.Commit(ctx)
}

func verifyPostgresSchemaVersion(ctx context.Context, pool *pgxpool.Pool) error {
	var ver int
	err := pool.QueryRow(ctx, `SELECT value FROM store_meta WHERE key = 'schema_version'`).Scan(&ver)
	if err != nil {
		return fmt.Errorf("verify postgres schema_version: %w", err)
	}
	if ver > CurrentStoreSchemaVersion {
		return fmt.Errorf("%w: postgres store version %d > supported %d", ErrUnsupportedSchema, ver, CurrentStoreSchemaVersion)
	}
	return nil
}
