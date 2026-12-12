package store

import (
	"context"
	"time"
)

// ClaimedRun is returned when an L3 worker acquires an exclusive per-run lease
// and incremented owner_epoch on a runnable or crash-orphaned run.
type ClaimedRun struct {
	Run           RunRecord
	NeedsRecovery bool   // true when claimed from an expired lease on a "running" run
	PreviousOwner string // previous lease_owner when taking over an expired lease
}

// LeaseStore extends Store with per-run worker leases, heartbeats, and owner_epoch
// fencing for L3 multi-active distributed execution.
type LeaseStore interface {
	Store

	// WorkerID returns the unique identity of this worker process.
	WorkerID() string

	// ClaimNextRun atomically claims one eligible queued run or expired running run
	// (using SELECT ... FOR UPDATE SKIP LOCKED on PostgreSQL), increments its
	// per-run owner_epoch, and sets lease_owner + lease_expires_at.
	// Returns (nil, nil) when no claimable work is currently available.
	ClaimNextRun(ctx context.Context, workerID string, leaseTTL time.Duration) (*ClaimedRun, error)

	// ClaimRun atomically claims a specific run by ID if it is claimable (queued,
	// waiting_approval with no active lease, or expired running lease).
	// Returns ErrLeaseHeld if another worker currently holds a valid lease.
	ClaimRun(ctx context.Context, runID, workerID string, leaseTTL time.Duration) (*ClaimedRun, error)

	// RenewLease extends lease_expires_at for a run currently leased to workerID at expectedEpoch.
	// Returns ErrStaleOwnerEpoch if ownership or epoch no longer matches.
	RenewLease(ctx context.Context, runID, workerID string, expectedEpoch int64, leaseTTL time.Duration) error

	// ReleaseLease clears lease_owner and lease_expires_at if still held by workerID at expectedEpoch.
	// Safe and idempotent if already released or superseded.
	ReleaseLease(ctx context.Context, runID, workerID string, expectedEpoch int64) error
}
