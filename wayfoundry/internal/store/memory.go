package store

import (
	"fmt"
	"sort"
	"sync"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
)

type idempRecord struct {
	reqDigest  string
	resultJSON []byte
}

type memArtifact struct {
	meta cap.ArtifactRefData
	data []byte
}

// MemoryStore is the built-in L1 in-memory metadata + artifact store (WF-PERSIST-005..008).
type MemoryStore struct {
	mu           sync.RWMutex
	epoch        int64
	runs         map[string]RunRecord
	events       map[string][]EventEnvelope
	checkpoints  map[string][]Checkpoint
	operations   map[string]OperationRecord
	approvals    map[string]ApprovalRecord
	nodeValues   map[string]RecordedNodeValue
	toolOutcomes map[string][]ToolOutcomeRecord
	idempotency  map[string]idempRecord
	artifacts    map[string]memArtifact // key: artifactID:version
}

// NewMemoryStore creates an L1 in-memory Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		epoch:        1,
		runs:         make(map[string]RunRecord),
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

func (m *MemoryStore) Profile() string   { return "L1" }
func (m *MemoryStore) OwnerEpoch() int64 { return m.epoch }
func (m *MemoryStore) Close() error      { return nil }

func idempMapKey(scope, principalID, key string) string {
	return scope + "|" + principalID + "|" + key
}

func (m *MemoryStore) CheckIdempotency(scope, principalID, key, reqDigest string) ([]byte, bool, error) {
	if key == "" {
		return nil, false, nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.idempotency[idempMapKey(scope, principalID, key)]
	if !ok {
		return nil, false, nil
	}
	if rec.reqDigest != reqDigest {
		return nil, true, fmt.Errorf("%w: idempotency key reused with different request arguments", ErrConflict)
	}
	return append([]byte(nil), rec.resultJSON...), true, nil
}

func (m *MemoryStore) CreateRun(rec RunRecord, idempScope, idempKey, idempReqDigest string, idempResult []byte, events []EventEnvelope) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if idempKey != "" {
		k := idempMapKey(idempScope, rec.Principal.PrincipalID, idempKey)
		if existing, ok := m.idempotency[k]; ok {
			if existing.reqDigest != idempReqDigest {
				return fmt.Errorf("%w: idempotency key conflict", ErrConflict)
			}
			return nil
		}
		m.idempotency[k] = idempRecord{reqDigest: idempReqDigest, resultJSON: append([]byte(nil), idempResult...)}
	}
	if _, exists := m.runs[rec.RunID]; exists {
		return fmt.Errorf("%w: duplicate run_id %s", ErrConflict, rec.RunID)
	}
	if err := m.appendEventsLocked(rec.RunID, events); err != nil {
		return err
	}
	if len(events) > 0 {
		last := events[len(events)-1]
		rec.LastSequence = last.Sequence
		rec.LastEventID = last.EventID
	}
	m.runs[rec.RunID] = rec
	return nil
}

func (m *MemoryStore) GetRun(runID string) (RunRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.runs[runID]
	if !ok {
		return RunRecord{}, ErrNotFound
	}
	return r, nil
}

func (m *MemoryStore) ListRuns() ([]RunRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]RunRecord, 0, len(m.runs))
	for _, r := range m.runs {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out, nil
}

func (m *MemoryStore) ListNonTerminalRuns() ([]RunRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []RunRecord
	for _, r := range m.runs {
		if !IsTerminalRunStatus(r.Status) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RunID < out[j].RunID })
	return out, nil
}

func (m *MemoryStore) UpdateRunAndAppendEvents(run RunRecord, expectedEpoch int64, events []EventEnvelope, checkpoint *Checkpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expectedEpoch > 0 && expectedEpoch != m.epoch {
		return ErrStaleOwnerEpoch
	}
	if _, ok := m.runs[run.RunID]; !ok {
		return ErrNotFound
	}
	if err := m.appendEventsLocked(run.RunID, events); err != nil {
		return err
	}
	if len(events) > 0 {
		last := events[len(events)-1]
		run.LastSequence = last.Sequence
		run.LastEventID = last.EventID
	}
	if checkpoint != nil {
		m.checkpoints[run.RunID] = append(m.checkpoints[run.RunID], *checkpoint)
	}
	m.runs[run.RunID] = run
	return nil
}

func (m *MemoryStore) appendEventsLocked(runID string, events []EventEnvelope) error {
	existing := m.events[runID]
	expectedSeq := int64(len(existing)) + 1
	for _, ev := range events {
		if ev.Sequence != expectedSeq {
			return fmt.Errorf("%w: event sequence gap for run %s: expected %d, got %d", ErrConflict, runID, expectedSeq, ev.Sequence)
		}
		expectedSeq++
	}
	m.events[runID] = append(existing, events...)
	return nil
}

func (m *MemoryStore) ListEvents(runID string, afterSeq int64) ([]EventEnvelope, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	all, ok := m.events[runID]
	if !ok {
		if _, runExists := m.runs[runID]; !runExists {
			return nil, ErrNotFound
		}
		return []EventEnvelope{}, nil
	}
	out := []EventEnvelope{}
	for _, ev := range all {
		if ev.Sequence > afterSeq {
			out = append(out, ev)
		}
	}
	return out, nil
}

func (m *MemoryStore) GetLatestCheckpoint(runID string) (*Checkpoint, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cps := m.checkpoints[runID]
	if len(cps) == 0 {
		return nil, ErrNotFound
	}
	cp := cps[len(cps)-1]
	return &cp, nil
}

func (m *MemoryStore) ListCheckpoints(runID string) ([]Checkpoint, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cps := m.checkpoints[runID]
	out := make([]Checkpoint, len(cps))
	copy(out, cps)
	return out, nil
}

func (m *MemoryStore) UpsertOperation(op OperationRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expectedEpoch > 0 && expectedEpoch != m.epoch {
		return ErrStaleOwnerEpoch
	}
	if err := m.appendEventsLocked(op.RunID, events); err != nil {
		return err
	}
	m.operations[op.OperationID] = op
	if run != nil {
		if len(events) > 0 {
			last := events[len(events)-1]
			run.LastSequence = last.Sequence
			run.LastEventID = last.EventID
		}
		m.runs[run.RunID] = *run
	}
	if checkpoint != nil {
		m.checkpoints[op.RunID] = append(m.checkpoints[op.RunID], *checkpoint)
	}
	return nil
}

func (m *MemoryStore) GetOperation(opID string) (OperationRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	op, ok := m.operations[opID]
	if !ok {
		return OperationRecord{}, ErrNotFound
	}
	return op, nil
}

func (m *MemoryStore) ListOperations(runID string) ([]OperationRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []OperationRecord
	for _, op := range m.operations {
		if op.RunID == runID {
			out = append(out, op)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OperationID < out[j].OperationID })
	return out, nil
}

func (m *MemoryStore) CreateApproval(rec ApprovalRecord, expectedEpoch int64, events []EventEnvelope, run *RunRecord, checkpoint *Checkpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expectedEpoch > 0 && expectedEpoch != m.epoch {
		return ErrStaleOwnerEpoch
	}
	if _, exists := m.approvals[rec.ApprovalID]; exists {
		return fmt.Errorf("%w: duplicate approval_id %s", ErrConflict, rec.ApprovalID)
	}
	if err := m.appendEventsLocked(rec.RunID, events); err != nil {
		return err
	}
	m.approvals[rec.ApprovalID] = rec
	if run != nil {
		if len(events) > 0 {
			last := events[len(events)-1]
			run.LastSequence = last.Sequence
			run.LastEventID = last.EventID
		}
		m.runs[run.RunID] = *run
	}
	if checkpoint != nil {
		m.checkpoints[rec.RunID] = append(m.checkpoints[rec.RunID], *checkpoint)
	}
	return nil
}

func (m *MemoryStore) GetApproval(approvalID string) (ApprovalRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.approvals[approvalID]
	if !ok {
		return ApprovalRecord{}, ErrNotFound
	}
	return rec, nil
}

func (m *MemoryStore) ListApprovals(runID string, onlyPending bool) ([]ApprovalRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []ApprovalRecord{}
	for _, a := range m.approvals {
		if runID != "" && a.RunID != runID {
			continue
		}
		if onlyPending && a.Status != "pending" {
			continue
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ApprovalID < out[j].ApprovalID })
	return out, nil
}

func (m *MemoryStore) DecideApprovalCAS(approvalID, expectedBindingDigest string, decision ApprovalDecision, newStatus string,
	idempPrincipal, idempKey, idempReqDigest string, expectedEpoch int64, events []EventEnvelope, runUpdate *RunRecord, checkpoint *Checkpoint) (ApprovalRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expectedEpoch > 0 && expectedEpoch != m.epoch {
		return ApprovalRecord{}, ErrStaleOwnerEpoch
	}
	if idempKey != "" {
		k := idempMapKey("approval:"+approvalID, idempPrincipal, idempKey)
		if existing, ok := m.idempotency[k]; ok {
			if existing.reqDigest != idempReqDigest {
				return ApprovalRecord{}, fmt.Errorf("%w: approval decision idempotency conflict", ErrConflict)
			}
			return m.approvals[approvalID], nil
		}
	}
	rec, ok := m.approvals[approvalID]
	if !ok {
		return ApprovalRecord{}, ErrNotFound
	}
	if rec.Status != "pending" {
		return ApprovalRecord{}, fmt.Errorf("%w: approval %s already %s", ErrConflict, approvalID, rec.Status)
	}
	if expectedBindingDigest != "" && rec.BindingDigest != expectedBindingDigest {
		return ApprovalRecord{}, fmt.Errorf("%w: approval binding_digest mismatch", ErrConflict)
	}
	if err := m.appendEventsLocked(rec.RunID, events); err != nil {
		return ApprovalRecord{}, err
	}
	rec.Status = newStatus
	dCopy := decision
	rec.Decision = &dCopy
	m.approvals[approvalID] = rec
	if idempKey != "" {
		k := idempMapKey("approval:"+approvalID, idempPrincipal, idempKey)
		m.idempotency[k] = idempRecord{reqDigest: idempReqDigest}
	}
	if runUpdate != nil {
		if len(events) > 0 {
			last := events[len(events)-1]
			runUpdate.LastSequence = last.Sequence
			runUpdate.LastEventID = last.EventID
		}
		m.runs[runUpdate.RunID] = *runUpdate
	}
	if checkpoint != nil {
		m.checkpoints[rec.RunID] = append(m.checkpoints[rec.RunID], *checkpoint)
	}
	return rec, nil
}

func (m *MemoryStore) RecordNodeValue(val RecordedNodeValue, expectedEpoch int64, event EventEnvelope) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expectedEpoch > 0 && expectedEpoch != m.epoch {
		return ErrStaleOwnerEpoch
	}
	k := val.RunID + "|" + val.NodeAttemptID + "|" + val.Key
	if _, exists := m.nodeValues[k]; exists {
		return fmt.Errorf("%w: node value key %q already recorded", ErrConflict, val.Key)
	}
	if err := m.appendEventsLocked(val.RunID, []EventEnvelope{event}); err != nil {
		return err
	}
	m.nodeValues[k] = val
	if r, ok := m.runs[val.RunID]; ok {
		r.LastSequence = event.Sequence
		r.LastEventID = event.EventID
		m.runs[val.RunID] = r
	}
	return nil
}

func (m *MemoryStore) GetNodeValue(runID, nodeAttemptID, key string) (RecordedNodeValue, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.nodeValues[runID+"|"+nodeAttemptID+"|"+key]
	return v, ok, nil
}

func (m *MemoryStore) SaveToolOutcome(rec ToolOutcomeRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.toolOutcomes[rec.RunID] = append(m.toolOutcomes[rec.RunID], rec)
	return nil
}

func (m *MemoryStore) ListToolOutcomes(runID string) ([]ToolOutcomeRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	src := m.toolOutcomes[runID]
	out := make([]ToolOutcomeRecord, len(src))
	copy(out, src)
	return out, nil
}

func (m *MemoryStore) CommitArtifact(meta cap.ArtifactRefData, data []byte, expectedEpoch int64, event EventEnvelope) (cap.ArtifactRefData, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expectedEpoch > 0 && expectedEpoch != m.epoch {
		return cap.ArtifactRefData{}, ErrStaleOwnerEpoch
	}
	k := fmt.Sprintf("%s:%d", meta.ArtifactID, meta.Version)
	if _, exists := m.artifacts[k]; exists {
		return cap.ArtifactRefData{}, fmt.Errorf("%w: artifact %s already committed", ErrConflict, k)
	}
	digest := canon.DigestBytes(data)
	meta.Digest = digest
	meta.SizeBytes = int64(len(data))
	if err := m.appendEventsLocked(meta.CreatedBy.RunID, []EventEnvelope{event}); err != nil {
		return cap.ArtifactRefData{}, err
	}
	if r, ok := m.runs[meta.CreatedBy.RunID]; ok {
		r.LastSequence = event.Sequence
		r.LastEventID = event.EventID
		m.runs[meta.CreatedBy.RunID] = r
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	m.artifacts[k] = memArtifact{meta: meta, data: cp}
	return meta, nil
}

func (m *MemoryStore) ReadArtifact(artifactID string, version int64, expectedDigest string, maxBytes uint64) ([]byte, cap.ArtifactRefData, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	k := fmt.Sprintf("%s:%d", artifactID, version)
	a, ok := m.artifacts[k]
	if !ok {
		return nil, cap.ArtifactRefData{}, ErrNotFound
	}
	if uint64(len(a.data)) > maxBytes {
		return nil, cap.ArtifactRefData{}, fmt.Errorf("artifact size %d exceeds max_bytes %d", len(a.data), maxBytes)
	}
	actualDigest := canon.DigestBytes(a.data)
	if actualDigest != a.meta.Digest || (expectedDigest != "" && actualDigest != expectedDigest) || int64(len(a.data)) != a.meta.SizeBytes {
		return nil, cap.ArtifactRefData{}, ErrArtifactCorrupt
	}
	cp := make([]byte, len(a.data))
	copy(cp, a.data)
	return cp, a.meta, nil
}

func (m *MemoryStore) ListArtifacts(runID string) ([]cap.ArtifactRefData, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []cap.ArtifactRefData
	for _, a := range m.artifacts {
		if a.meta.CreatedBy.RunID == runID {
			out = append(out, a.meta)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ArtifactID < out[j].ArtifactID })
	return out, nil
}

// IsTerminalRunStatus reports whether status is a terminal run status.
func IsTerminalRunStatus(status string) bool {
	switch status {
	case "succeeded", "empty", "failed", "partially_completed", "outcome_unknown", "cancelled":
		return true
	default:
		return false
	}
}
