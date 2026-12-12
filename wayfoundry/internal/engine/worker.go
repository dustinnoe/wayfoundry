package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
)

// WorkerOptions configures an L3 multi-worker polling and execution loop.
type WorkerOptions struct {
	WorkerID          string
	MaxConcurrentRuns int
	LeaseTTL          time.Duration
	HeartbeatInterval time.Duration
	PollInterval      time.Duration
}

func (e *Engine) effectiveLeaseTimings() (leaseTTL, heartbeat, poll time.Duration) {
	if e.cfg != nil && e.cfg.Storage != nil {
		return e.cfg.Storage.Metadata.EffectiveLeaseTimings()
	}
	return time.Duration(config.DefaultLeaseTTLMS) * time.Millisecond,
		time.Duration(config.DefaultHeartbeatMS) * time.Millisecond,
		time.Duration(config.DefaultPollIntervalMS) * time.Millisecond
}

// executeClaimedRun executes (and if needed, recovers) an L3 run under an active lease
// with a background heartbeat loop that cancels execution immediately on ErrStaleOwnerEpoch.
func (e *Engine) executeClaimedRun(parentCtx context.Context, claimed *store.ClaimedRun, leaseTTL, heartbeat time.Duration) error {
	ls, ok := e.store.(store.LeaseStore)
	if !ok {
		return e.executeRunCore(parentCtx, claimed.Run.RunID, e.store.OwnerEpoch())
	}

	defTTL, defHB, _ := e.effectiveLeaseTimings()
	if leaseTTL <= 0 {
		leaseTTL = defTTL
	}
	if heartbeat <= 0 {
		heartbeat = defHB
	}
	if heartbeat >= leaseTTL {
		heartbeat = leaseTTL / 3
		if heartbeat < 10*time.Millisecond {
			heartbeat = 10 * time.Millisecond
		}
	}
	workerID := claimed.Run.LeaseOwner
	if workerID == "" {
		workerID = ls.WorkerID()
	}
	epoch := claimed.Run.OwnerEpoch
	runID := claimed.Run.RunID

	runCtx, cancelRun := context.WithCancel(parentCtx)
	defer cancelRun()

	// Lease heartbeat goroutine: renew periodically; cancel runCtx immediately if lease is lost/fenced.
	hbStop := make(chan struct{})
	hbDone := make(chan struct{})
	go func() {
		defer close(hbDone)
		ticker := time.NewTicker(heartbeat)
		defer ticker.Stop()
		for {
			select {
			case <-hbStop:
				return
			case <-runCtx.Done():
				return
			case <-ticker.C:
				if err := ls.RenewLease(runCtx, runID, workerID, epoch, leaseTTL); err != nil {
					if errors.Is(err, store.ErrStaleOwnerEpoch) {
						cancelRun()
						return
					}
				}
			}
		}
	}()

	defer func() {
		close(hbStop)
		<-hbDone
		_ = ls.ReleaseLease(context.Background(), runID, workerID, epoch)
	}()

	// If claimed from an expired 'running' lease, run per-run crash recovery under the newly acquired epoch.
	if claimed.NeedsRecovery {
		if err := e.recoverOneRun(runCtx, claimed.Run); err != nil {
			return err
		}
		cur, err := e.store.GetRun(runID)
		if err != nil {
			return err
		}
		if cur.Status != "suspended" || cur.Failure != nil {
			// Recovery reached terminal, waiting_approval, or suspended due to incompatible definition.
			return nil
		}
		// Transition recovered suspended run -> queued -> running with incremented attempt number.
		nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
		evID := e.uuids.NewUUIDv7()
		cause := cur.LastEventID
		cur.Status = "queued"
		cur.AttemptNumber++
		cur.AttemptID = e.uuids.NewUUIDv7()
		ev := store.EventEnvelope{
			SchemaVersion:    wayfoundry.SpecVersion,
			EventID:          evID,
			RunID:            runID,
			Sequence:         cur.LastSequence + 1,
			OccurredAt:       nowStr,
			Type:             "run.status_changed",
			Subject:          store.EventSubject{Kind: "run", ID: runID},
			Execution:        store.EventExecution{GraphID: cur.GraphID, Attempt: cur.AttemptNumber},
			Data:             map[string]any{"from": "suspended", "to": "queued", "attempt_id": cur.AttemptID},
			CausationEventID: &cause,
			CorrelationID:    cur.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		if err := e.store.UpdateRunAndAppendEvents(cur, epoch, []store.EventEnvelope{ev}, nil); err != nil {
			return err
		}
	}

	return e.executeRunCore(runCtx, runID, epoch)
}

// RunWorker runs a continuous L3 multi-worker scheduling loop that claims queued runs
// and crash-orphaned expired leases, executes them concurrently up to MaxConcurrentRuns,
// maintains per-run heartbeats, and drains gracefully when ctx is cancelled.
func (e *Engine) RunWorker(ctx context.Context, opts WorkerOptions) error {
	ls, ok := e.store.(store.LeaseStore)
	if !ok {
		return fmt.Errorf("WF-PROFILE-005: RunWorker requires an L3 LeaseStore backend (got profile %s)", e.store.Profile())
	}

	defTTL, defHB, defPoll := e.effectiveLeaseTimings()
	leaseTTL := opts.LeaseTTL
	if leaseTTL <= 0 {
		leaseTTL = defTTL
	}
	heartbeat := opts.HeartbeatInterval
	if heartbeat <= 0 {
		heartbeat = defHB
	}
	pollInterval := opts.PollInterval
	if pollInterval <= 0 {
		pollInterval = defPoll
	}
	workerID := opts.WorkerID
	if workerID == "" {
		workerID = ls.WorkerID()
	}
	maxConc := opts.MaxConcurrentRuns
	if maxConc < 1 {
		maxConc = 4
	}

	sem := make(chan struct{}, maxConc)
	var wg sync.WaitGroup

	for {
		e.mu.Lock()
		shutting := e.shuttingDown
		e.mu.Unlock()
		if shutting || ctx.Err() != nil {
			break
		}

		// Acquire worker slot before claiming so we never hold leases we cannot immediately execute.
		select {
		case <-ctx.Done():
			wg.Wait()
			return ctx.Err()
		case sem <- struct{}{}:
		}

		claimed, err := ls.ClaimNextRun(ctx, workerID, leaseTTL)
		if err != nil {
			<-sem
			if ctx.Err() != nil {
				break
			}
			timer := time.NewTimer(pollInterval)
			select {
			case <-ctx.Done():
				timer.Stop()
				wg.Wait()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}
		if claimed == nil {
			<-sem
			timer := time.NewTimer(pollInterval)
			select {
			case <-ctx.Done():
				timer.Stop()
				wg.Wait()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}

		wg.Add(1)
		go func(c *store.ClaimedRun) {
			defer wg.Done()
			defer func() { <-sem }()
			_ = e.executeClaimedRun(ctx, c, leaseTTL, heartbeat)
		}(claimed)
	}

	wg.Wait()
	return ctx.Err()
}
