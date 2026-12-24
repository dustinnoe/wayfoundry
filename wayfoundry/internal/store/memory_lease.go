package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
)

// MemoryLeaseBackend is a thread-safe in-memory L3 backend supporting multiple
// concurrent worker handles with per-run leases, injectable clock, and strict
// per-run owner_epoch fencing. Intended for deterministic multi-worker L3 testing.
type MemoryLeaseBackend struct {
	mu           sync.RWMutex
	nowFn        func() time.Time
	runs         map[string]RunRecord
	leaseExpiry  map[string]time.Time
	events       map[string][]EventEnvelope
	checkpoints  map[string][]Checkpoint
	operations   map[string]OperationRecord
	approvals    map[string]ApprovalRecord
	nodeValues   map[string]RecordedNodeValue
	toolOutcomes map[string][]ToolOutcomeRecord
	idempotency  map[string]idempRecord
	artifacts    map[string]memArtifact
}

// NewMemoryLeaseBackend constructs a shared in-memory L3 store backend.
func NewMemoryLeaseBackend(nowFn func() time.Time) *MemoryLeaseBackend {
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &MemoryLeaseBackend{
		nowFn:        nowFn,
		runs:         make(map[string]RunRecord),
		leaseExpiry:  make(map[string]time.Time),
		events:       make(map[string][]EventEnvelope),
		checkpoints:  make(map[string][]Checkpoint),
		operations:   make(map[string]OperationRecord),
		approvals:    make(map[string]ApprovalRecord),
		nodeValues:   make(map[string]RecordedNodeValue),
		toolOutcomes: make(map[string][]ToolOutcomeRecord),
		idempotency:  make(map[string]idempRecord),
		artifacts:    make(map[string]memArtifact),
	}
}

// Handle creates a worker-scoped LeaseStore view sharing this backend.
func (b *MemoryLeaseBackend) Handle(workerID string) *MemoryLeaseStore {
	if workerID == "" {
		workerID = "worker-mem-1"
	}
	return &MemoryLeaseStore{backend: b, workerID: workerID}
}

// MemoryLeaseStore is one worker's LeaseStore handle onto a shared MemoryLeaseBackend.
type MemoryLeaseStore struct {
	backend  *MemoryLeaseBackend
	workerID string
}

var _ LeaseStore = (*MemoryLeaseStore)(nil)

func (s *MemoryLeaseStore) Profile() string   { return "L3" }
func (s *MemoryLeaseStore) OwnerEpoch() int64 { return 0 } // Per-run epochs are used on L3.
func (s *MemoryLeaseStore) WorkerID() string  { return s.workerID }
func (s *MemoryLeaseStore) Close() error      { return nil }

func (b *MemoryLeaseBackend) checkRunEpochLocked(runID string, expectedEpoch int64) error {
	run, ok := b.runs[runID]
	if !ok {
		return ErrNotFound
	}
	if expectedEpoch > 0 && run.OwnerEpoch != expectedEpoch {
		return fmt.Errorf("%w: run %s expected epoch %d, store has %d", ErrStaleOwnerEpoch, runID, expectedEpoch, run.OwnerEpoch)
	}
	return nil
}

func (b *MemoryLeaseBackend) appendEventsLocked(runID string, events []EventEnvelope) error {
	if len(events) == 0 {
		return nil
	}
	existing := b.events[runID]
	expected := int64(len(existing)) + 1
	for _, ev := range events {
		if ev.Sequence != expected {
			return fmt.Errorf("%w: sequence mismatch for run %s: expected %d, got %d", ErrConflict, runID, expected, ev.Sequence)
		}
		existing = append(existing, ev)
		expected++
	}
	b.events[runID] = existing
	return nil
}

func (s *MemoryLeaseStore) ClaimNextRun(_ context.Context, workerID string, leaseTTL time.Duration) (*ClaimedRun, error) {
	if workerID == "" {
		workerID = s.workerID
	}
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.nowFn().UTC()

	var candidates []RunRecord
	for _, r := range b.runs {
		if r.Status == "queued" {
			exp, hasExp := b.leaseExpiry[r.RunID]
			if r.LeaseOwner == "" || !hasExp || !exp.After(now) {
				candidates = append(candidates, r)
			}
		} else if r.Status == "running" {
			exp, hasExp := b.leaseExpiry[r.RunID]
			if r.LeaseOwner == "" || !hasExp || !exp.After(now) {
				candidates = append(candidates, r)
			}
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].CreatedAt != candidates[j].CreatedAt {
			return candidates[i].CreatedAt < candidates[j].CreatedAt
		}
		return candidates[i].RunID < candidates[j].RunID
	})
	chosen := candidates[0]
	return b.claimLocked(chosen.RunID, workerID, leaseTTL, now)
}

func (s *MemoryLeaseStore) ClaimRun(_ context.Context, runID, workerID string, leaseTTL time.Duration) (*ClaimedRun, error) {
	if workerID == "" {
		workerID = s.workerID
	}
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.nowFn().UTC()
	return b.claimLocked(runID, workerID, leaseTTL, now)
}

func (b *MemoryLeaseBackend) claimLocked(runID, workerID string, leaseTTL time.Duration, now time.Time) (*ClaimedRun, error) {
	r, ok := b.runs[runID]
	if !ok {
		return nil, ErrNotFound
	}
	if IsTerminalRunStatus(r.Status) {
		return nil, fmt.Errorf("%w: run %s is terminal (%s)", ErrConflict, runID, r.Status)
	}
	if r.LeaseOwner != "" && r.LeaseOwner != workerID {
		if exp, hasExp := b.leaseExpiry[runID]; hasExp && exp.After(now) {
			return nil, fmt.Errorf("%w: run %s leased by %s until %s", ErrLeaseHeld, runID, r.LeaseOwner, canon.FormatTimestamp(exp))
		}
	}
	prevOwner := r.LeaseOwner
	needsRecovery := r.Status == "running"
	r.OwnerEpoch++
	r.LeaseOwner = workerID
	expTime := now.Add(leaseTTL)
	expStr := canon.FormatTimestamp(expTime)
	r.LeaseExpiresAt = &expStr
	b.runs[runID] = r
	b.leaseExpiry[runID] = expTime
	return &ClaimedRun{
		Run:           r,
		NeedsRecovery: needsRecovery,
		PreviousOwner: prevOwner,
	}, nil
}

func (s *MemoryLeaseStore) RenewLease(_ context.Context, runID, workerID string, expectedEpoch int64, leaseTTL time.Duration) error {
	if workerID == "" {
		workerID = s.workerID
	}
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.runs[runID]
	if !ok {
		return ErrNotFound
	}
	if r.OwnerEpoch != expectedEpoch || r.LeaseOwner != workerID {
		return fmt.Errorf("%w: lease lost for run %s (worker=%s epoch=%d, current owner=%s epoch=%d)",
			ErrStaleOwnerEpoch, runID, workerID, expectedEpoch, r.LeaseOwner, r.OwnerEpoch)
	}
	expTime := b.nowFn().UTC().Add(leaseTTL)
	expStr := canon.FormatTimestamp(expTime)
	r.LeaseExpiresAt = &expStr
	b.runs[runID] = r
	b.leaseExpiry[runID] = expTime
	return nil
}

func (s *MemoryLeaseStore) ReleaseLease(_ context.Context, runID, workerID string, expectedEpoch int64) error {
	if workerID == "" {
		workerID = s.workerID
	}
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.runs[runID]
	if !ok {
		return nil
	}
	if r.OwnerEpoch == expectedEpoch && r.LeaseOwner == workerID {
		r.LeaseOwner = ""
		r.LeaseExpiresAt = nil
		b.runs[runID] = r
		delete(b.leaseExpiry, runID)
	}
	return nil
}

func (s *MemoryLeaseStore) CheckIdempotency(scope, principalID, key, reqDigest string) ([]byte, bool, error) {
	if key == "" {
		return nil, false, nil
	}
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	rec, ok := b.idempotency[idempMapKey(scope, principalID, key)]
	if !ok {
		return nil, false, nil
	}
	if rec.reqDigest != reqDigest {
		return nil, true, fmt.Errorf("%w: idempotency key reused with different request arguments", ErrConflict)
	}
	return append([]byte(nil), rec.resultJSON...), true, nil
}

func (s *MemoryLeaseStore) CreateRun(rec RunRecord, idempScope, idempKey, idempReqDigest string, idempResult []byte, events []EventEnvelope) error {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	if idempKey != "" {
		k := idempMapKey(idempScope, rec.Principal.PrincipalID, idempKey)
		if existing, ok := b.idempotency[k]; ok {
			if existing.reqDigest != idempReqDigest {
				return fmt.Errorf("%w: idempotency key conflict", ErrConflict)
			}
			return nil
		}
		b.idempotency[k] = idempRecord{reqDigest: idempReqDigest, resultJSON: append([]byte(nil), idempResult...)}
	}
	if _, exists := b.runs[rec.RunID]; exists {
		return fmt.Errorf("%w: duplicate run_id %s", ErrConflict, rec.RunID)
	}
	if err := b.appendEventsLocked(rec.RunID, events); err != nil {
		return err
	}
	if len(events) > 0 {
		last := events[len(events)-1]
		rec.LastSequence = last.Sequence
		rec.LastEventID = last.EventID
	}
	b.runs[rec.RunID] = rec
	return nil
}

func (s *MemoryLeaseStore) GetRun(runID string) (RunRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	r, ok := b.runs[runID]
	if !ok {
		return RunRecord{}, ErrNotFound
	}
	return r, nil
}

func (s *MemoryLeaseStore) ListRuns() ([]RunRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]RunRecord, 0, len(b.runs))
	for _, r := range b.runs {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out, nil
}

func (s *MemoryLeaseStore) ListNonTerminalRuns() ([]RunRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	var out []RunRecord
	for _, r := range b.runs {
		if !IsTerminalRunStatus(r.Status) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RunID < out[j].RunID })
	return out, nil
}

func (s *MemoryLeaseStore) UpdateRunAndAppendEvents(run RunRecord, expectedEpoch int64, events []EventEnvelope, checkpoint *Checkpoint) error {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.checkRunEpochLocked(run.RunID, expectedEpoch); err != nil {
		return err
	}
	existing := b.runs[run.RunID]
	if err := b.appendEventsLocked(run.RunID, events); err != nil {
		return err
	}
	if len(events) > 0 {
		last := events[len(events)-1]
		run.LastSequence = last.Sequence
		run.LastEventID = last.EventID
	}
	run.OwnerEpoch = existing.OwnerEpoch
	run.LeaseOwner = existing.LeaseOwner
	run.LeaseExpiresAt = existing.LeaseExpiresAt
	if checkpoint != nil {
		b.checkpoints[run.RunID] = append(b.checkpoints[run.RunID], *checkpoint)
	}
	b.runs[run.RunID] = run
	return nil
}

func (s *MemoryLeaseStore) ListEvents(runID string, afterSeq int64) ([]EventEnvelope, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	if _, ok := b.runs[runID]; !ok {
		return nil, ErrNotFound
	}
	evs := b.events[runID]
	out := []EventEnvelope{}
	for _, ev := range evs {
		if ev.Sequence > afterSeq {
			out = append(out, ev)
		}
	}
	return out, nil
}

func (s *MemoryLeaseStore) GetLatestCheckpoint(runID string) (*Checkpoint, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	cps := b.checkpoints[runID]
	if len(cps) == 0 {
		return nil, ErrNotFound
	}
	cp := cps[len(cps)-1]
	return &cp, nil
}

func (s *MemoryLeaseStore) ListCheckpoints(runID string) ([]Checkpoint, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	cps := b.checkpoints[runID]
	out := make([]Checkpoint, len(cps))
	copy(out, cps)
	return out, nil
}

func (s *MemoryLeaseStore) UpsertOperation(op OperationRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.checkRunEpochLocked(op.RunID, expectedEpoch); err != nil {
		return err
	}
	if err := b.appendEventsLocked(op.RunID, events); err != nil {
		return err
	}
	b.operations[op.OperationID] = op
	if run != nil {
		existing := b.runs[run.RunID]
		rCopy := *run
		if len(events) > 0 {
			last := events[len(events)-1]
			rCopy.LastSequence = last.Sequence
			rCopy.LastEventID = last.EventID
		}
		rCopy.OwnerEpoch = existing.OwnerEpoch
		rCopy.LeaseOwner = existing.LeaseOwner
		rCopy.LeaseExpiresAt = existing.LeaseExpiresAt
		b.runs[rCopy.RunID] = rCopy
	}
	if checkpoint != nil {
		b.checkpoints[op.RunID] = append(b.checkpoints[op.RunID], *checkpoint)
	}
	return nil
}

func (s *MemoryLeaseStore) GetOperation(opID string) (OperationRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	op, ok := b.operations[opID]
	if !ok {
		return OperationRecord{}, ErrNotFound
	}
	return op, nil
}

func (s *MemoryLeaseStore) ListOperations(runID string) ([]OperationRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	var out []OperationRecord
	for _, op := range b.operations {
		if op.RunID == runID {
			out = append(out, op)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OperationID < out[j].OperationID })
	return out, nil
}

func (s *MemoryLeaseStore) CreateApproval(rec ApprovalRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.checkRunEpochLocked(rec.RunID, expectedEpoch); err != nil {
		return err
	}
	if _, exists := b.approvals[rec.ApprovalID]; exists {
		return fmt.Errorf("%w: duplicate approval_id %s", ErrConflict, rec.ApprovalID)
	}
	if err := b.appendEventsLocked(rec.RunID, events); err != nil {
		return err
	}
	b.approvals[rec.ApprovalID] = rec
	if run != nil {
		existing := b.runs[run.RunID]
		rCopy := *run
		if len(events) > 0 {
			last := events[len(events)-1]
			rCopy.LastSequence = last.Sequence
			rCopy.LastEventID = last.EventID
		}
		rCopy.OwnerEpoch = existing.OwnerEpoch
		rCopy.LeaseOwner = existing.LeaseOwner
		rCopy.LeaseExpiresAt = existing.LeaseExpiresAt
		b.runs[rCopy.RunID] = rCopy
	}
	if checkpoint != nil {
		b.checkpoints[rec.RunID] = append(b.checkpoints[rec.RunID], *checkpoint)
	}
	return nil
}

func (s *MemoryLeaseStore) GetApproval(approvalID string) (ApprovalRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	ap, ok := b.approvals[approvalID]
	if !ok {
		return ApprovalRecord{}, ErrNotFound
	}
	return ap, nil
}

func (s *MemoryLeaseStore) ListApprovals(runID string, onlyPending bool) ([]ApprovalRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := []ApprovalRecord{}
	for _, ap := range b.approvals {
		if runID != "" && ap.RunID != runID {
			continue
		}
		if onlyPending && ap.Status != "pending" {
			continue
		}
		out = append(out, ap)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ApprovalID < out[j].ApprovalID })
	return out, nil
}

func (s *MemoryLeaseStore) DecideApprovalCAS(
	approvalID, expectedBindingDigest string,
	decision ApprovalDecision,
	newStatus string,
	idempPrincipal, idempKey, idempReqDigest string,
	expectedEpoch int64,
	events []EventEnvelope,
	runUpdate *RunRecord,
	checkpoint *Checkpoint,
) (ApprovalRecord, error) {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	if idempKey != "" {
		k := idempMapKey("decide_approval", idempPrincipal, idempKey)
		if existing, ok := b.idempotency[k]; ok {
			if existing.reqDigest != idempReqDigest {
				return ApprovalRecord{}, fmt.Errorf("%w: approval idempotency conflict", ErrConflict)
			}
			var prev ApprovalRecord
			if err := json.Unmarshal(existing.resultJSON, &prev); err == nil {
				return prev, nil
			}
		}
	}
	ap, ok := b.approvals[approvalID]
	if !ok {
		return ApprovalRecord{}, ErrNotFound
	}
	if err := b.checkRunEpochLocked(ap.RunID, expectedEpoch); err != nil {
		return ApprovalRecord{}, err
	}
	if ap.Status != "pending" {
		return ApprovalRecord{}, fmt.Errorf("%w: approval %s already %s", ErrConflict, approvalID, ap.Status)
	}
	if expectedBindingDigest != "" && ap.BindingDigest != expectedBindingDigest {
		return ApprovalRecord{}, fmt.Errorf("%w: binding_digest mismatch", ErrConflict)
	}
	// Rebase event sequence against authoritative run LastSequence inside the lock so concurrent control-plane calls stay monotonic.
	runCur := b.runs[ap.RunID]
	rebased := make([]EventEnvelope, len(events))
	copy(rebased, events)
	seq := runCur.LastSequence
	lastEv := runCur.LastEventID
	for i := range rebased {
		seq++
		rebased[i].Sequence = seq
		if lastEv != "" {
			c := lastEv
			rebased[i].CausationEventID = &c
		}
		lastEv = rebased[i].EventID
	}
	if err := b.appendEventsLocked(ap.RunID, rebased); err != nil {
		return ApprovalRecord{}, err
	}
	decCopy := decision
	ap.Status = newStatus
	ap.Decision = &decCopy
	b.approvals[approvalID] = ap

	if runUpdate != nil {
		rCopy := *runUpdate
		rCopy.OwnerEpoch = runCur.OwnerEpoch
		rCopy.LeaseOwner = runCur.LeaseOwner
		rCopy.LeaseExpiresAt = runCur.LeaseExpiresAt
		if len(rebased) > 0 {
			rCopy.LastSequence = seq
			rCopy.LastEventID = lastEv
		}
		b.runs[rCopy.RunID] = rCopy
	} else if len(rebased) > 0 {
		runCur.LastSequence = seq
		runCur.LastEventID = lastEv
		b.runs[runCur.RunID] = runCur
	}
	if checkpoint != nil {
		b.checkpoints[ap.RunID] = append(b.checkpoints[ap.RunID], *checkpoint)
	}
	if idempKey != "" {
		raw, _ := json.Marshal(ap)
		b.idempotency[idempMapKey("decide_approval", idempPrincipal, idempKey)] = idempRecord{reqDigest: idempReqDigest, resultJSON: raw}
	}
	return ap, nil
}

func (s *MemoryLeaseStore) RecordNodeValue(val RecordedNodeValue, expectedEpoch int64, event EventEnvelope) error {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.checkRunEpochLocked(val.RunID, expectedEpoch); err != nil {
		return err
	}
	key := val.RunID + "|" + val.NodeAttemptID + "|" + val.Key
	if _, exists := b.nodeValues[key]; exists {
		return nil
	}
	if err := b.appendEventsLocked(val.RunID, []EventEnvelope{event}); err != nil {
		return err
	}
	b.nodeValues[key] = val
	r := b.runs[val.RunID]
	r.LastSequence = event.Sequence
	r.LastEventID = event.EventID
	b.runs[val.RunID] = r
	return nil
}

func (s *MemoryLeaseStore) GetNodeValue(runID, nodeAttemptID, key string) (RecordedNodeValue, bool, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	v, ok := b.nodeValues[runID+"|"+nodeAttemptID+"|"+key]
	return v, ok, nil
}

func (s *MemoryLeaseStore) SaveToolOutcome(rec ToolOutcomeRecord) error {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	b.toolOutcomes[rec.RunID] = append(b.toolOutcomes[rec.RunID], rec)
	return nil
}

func (s *MemoryLeaseStore) ListToolOutcomes(runID string) ([]ToolOutcomeRecord, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	list := b.toolOutcomes[runID]
	out := make([]ToolOutcomeRecord, len(list))
	copy(out, list)
	return out, nil
}

func (s *MemoryLeaseStore) CommitArtifact(meta cap.ArtifactRefData, data []byte, expectedEpoch int64, event EventEnvelope) (cap.ArtifactRefData, error) {
	b := s.backend
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.checkRunEpochLocked(meta.CreatedBy.RunID, expectedEpoch); err != nil {
		return cap.ArtifactRefData{}, err
	}
	meta.Digest = canon.DigestBytes(data)
	meta.SizeBytes = int64(len(data))
	k := fmt.Sprintf("%s:%d", meta.ArtifactID, meta.Version)
	if _, exists := b.artifacts[k]; exists {
		return cap.ArtifactRefData{}, fmt.Errorf("%w: artifact %s v%d already exists", ErrConflict, meta.ArtifactID, meta.Version)
	}
	if err := b.appendEventsLocked(meta.CreatedBy.RunID, []EventEnvelope{event}); err != nil {
		return cap.ArtifactRefData{}, err
	}
	dataCopy := make([]byte, len(data))
	copy(dataCopy, data)
	b.artifacts[k] = memArtifact{meta: meta, data: dataCopy}
	r := b.runs[meta.CreatedBy.RunID]
	r.LastSequence = event.Sequence
	r.LastEventID = event.EventID
	b.runs[meta.CreatedBy.RunID] = r
	return meta, nil
}

func (s *MemoryLeaseStore) ReadArtifact(artifactID string, version int64, expectedDigest string, maxBytes uint64) ([]byte, cap.ArtifactRefData, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	k := fmt.Sprintf("%s:%d", artifactID, version)
	art, ok := b.artifacts[k]
	if !ok {
		return nil, cap.ArtifactRefData{}, ErrNotFound
	}
	if uint64(len(art.data)) > maxBytes {
		return nil, cap.ArtifactRefData{}, errors.New("artifact exceeds max_bytes ceiling")
	}
	actualDigest := canon.DigestBytes(art.data)
	if actualDigest != art.meta.Digest || (expectedDigest != "" && actualDigest != expectedDigest) || int64(len(art.data)) != art.meta.SizeBytes {
		return nil, cap.ArtifactRefData{}, ErrArtifactCorrupt
	}
	out := make([]byte, len(art.data))
	copy(out, art.data)
	return out, art.meta, nil
}

func (s *MemoryLeaseStore) ListArtifacts(runID string) ([]cap.ArtifactRefData, error) {
	b := s.backend
	b.mu.RLock()
	defer b.mu.RUnlock()
	var out []cap.ArtifactRefData
	for _, a := range b.artifacts {
		if a.meta.CreatedBy.RunID == runID {
			out = append(out, a.meta)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ArtifactID < out[j].ArtifactID })
	return out, nil
}
