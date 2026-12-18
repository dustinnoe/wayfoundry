package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
)

func runStoreConformance(t *testing.T, st Store) {
	t.Helper()
	runID := "01950000-0000-7000-8000-000000000001"
	wfID := "01950000-0000-7000-8000-000000000002"
	now := "2026-12-10T00:00:00Z"

	epoch := st.OwnerEpoch()
	rec := RunRecord{
		WorkflowID:         wfID,
		RunID:              runID,
		GraphID:            "demo/task/test/v1",
		Environment:        "test",
		Durability:         st.Profile(),
		ApplicationID:      "demo",
		RuntimeSpecVersion: "0.1.0-alpha",
		DefinitionDigest:   "sha256:1111111111111111111111111111111111111111111111111111111111111111",
		Status:             "queued",
		Principal:          config.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		InputJSON:          []byte(`{"x":1}`),
		AttemptNumber:      1,
		AttemptID:          "01950000-0000-7000-8000-000000000003",
		OwnerEpoch:         epoch,
		LastSequence:       1,
		LastEventID:        "01950000-0000-7000-8000-000000000010",
		CreatedAt:          now,
		DeadlineAt:         "2026-12-10T01:00:00Z",
	}
	ev1 := EventEnvelope{
		SchemaVersion: "0.1.0-alpha",
		EventID:       rec.LastEventID,
		RunID:         runID,
		Sequence:      1,
		OccurredAt:    now,
		Type:          "run.created",
		Subject:       EventSubject{Kind: "run", ID: runID},
		Data:          map[string]any{"status": "queued"},
		Redaction:     EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	if err := st.CreateRun(rec, "start_run", "idem-1", "sha256:abc", []byte(`{"run_id":"`+runID+`"}`), []EventEnvelope{ev1}); err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	// Idempotency lookup
	cached, found, err := st.CheckIdempotency("start_run", "user:op", "idem-1", "sha256:abc")
	if err != nil || !found || len(cached) == 0 {
		t.Fatalf("CheckIdempotency match failed: found=%v err=%v", found, err)
	}
	if _, _, err := st.CheckIdempotency("start_run", "user:op", "idem-1", "sha256:different"); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict on idempotency mismatch, got %v", err)
	}

	// Claim run on LeaseStore so epoch > 0 for fencing test
	if ls, ok := st.(LeaseStore); ok {
		claimed, err := ls.ClaimRun(context.Background(), runID, ls.WorkerID(), 30*time.Second)
		if err != nil {
			t.Fatalf("ClaimRun: %v", err)
		}
		epoch = claimed.Run.OwnerEpoch
		rec = claimed.Run
	}

	// Update + checkpoint
	ev2 := EventEnvelope{
		SchemaVersion: "0.1.0-alpha",
		EventID:       "01950000-0000-7000-8000-000000000011",
		RunID:         runID,
		Sequence:      2,
		OccurredAt:    now,
		Type:          "run.status_changed",
		Subject:       EventSubject{Kind: "run", ID: runID},
		Data:          map[string]any{"from": "queued", "to": "running"},
		Redaction:     EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rec.Status = "running"
	cp := &Checkpoint{
		SchemaVersion:  "0.1.0-alpha",
		CheckpointID:   "01950000-0000-7000-8000-000000000020",
		RunID:          runID,
		AttemptID:      rec.AttemptID,
		AfterSequence:  2,
		LastEventID:    ev2.EventID,
		CommittedAt:    now,
		RunStatus:      "running",
		SnapshotDigest: "sha256:2222222222222222222222222222222222222222222222222222222222222222",
	}
	if err := st.UpdateRunAndAppendEvents(rec, epoch, []EventEnvelope{ev2}, cp); err != nil {
		t.Fatalf("UpdateRunAndAppendEvents: %v", err)
	}

	// Stale epoch rejection
	if err := st.UpdateRunAndAppendEvents(rec, epoch+99, nil, nil); !errors.Is(err, ErrStaleOwnerEpoch) {
		t.Fatalf("expected ErrStaleOwnerEpoch, got %v", err)
	}

	// Approval creation + CAS decision + idempotency
	apID := "01950000-0000-7000-8000-000000000030"
	ap := ApprovalRecord{
		SchemaVersion: "0.1.0-alpha",
		ApprovalID:    apID,
		RunID:         runID,
		RequestedAt:   now,
		ExpiresAt:     "2026-12-10T02:00:00Z",
		BindingDigest: "sha256:bind1",
		Status:        "pending",
	}
	ev3 := EventEnvelope{
		SchemaVersion: "0.1.0-alpha",
		EventID:       "01950000-0000-7000-8000-000000000012",
		RunID:         runID,
		Sequence:      3,
		OccurredAt:    now,
		Type:          "approval.requested",
		Subject:       EventSubject{Kind: "approval", ID: apID},
		Data:          map[string]any{"status": "pending"},
		Redaction:     EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	if err := st.CreateApproval(ap, epoch, []EventEnvelope{ev3}, &rec, nil); err != nil {
		t.Fatalf("CreateApproval: %v", err)
	}
	ev4 := EventEnvelope{
		SchemaVersion: "0.1.0-alpha",
		EventID:       "01950000-0000-7000-8000-000000000013",
		RunID:         runID,
		Sequence:      4,
		OccurredAt:    now,
		Type:          "approval.decided",
		Subject:       EventSubject{Kind: "approval", ID: apID},
		Data:          map[string]any{"status": "approved"},
		Redaction:     EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	dec := ApprovalDecision{Status: "approved", DecidedAt: now, Source: "authenticated_principal", BindingDigest: "sha256:bind1"}
	updatedAp, err := st.DecideApprovalCAS(apID, "sha256:bind1", dec, "approved", "user:rev", "ap-idem-1", "sha256:req1", epoch, []EventEnvelope{ev4}, &rec, nil)
	if err != nil || updatedAp.Status != "approved" {
		t.Fatalf("DecideApprovalCAS: status=%s err=%v", updatedAp.Status, err)
	}
	// Duplicate CAS with different idempotency key must conflict
	if _, err := st.DecideApprovalCAS(apID, "sha256:bind1", dec, "rejected", "user:rev2", "ap-idem-2", "sha256:req2", epoch, nil, nil, nil); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict on second approval decision, got %v", err)
	}

	// Recorded node value
	ev5 := EventEnvelope{
		SchemaVersion: "0.1.0-alpha",
		EventID:       "01950000-0000-7000-8000-000000000014",
		RunID:         runID,
		Sequence:      5,
		OccurredAt:    now,
		Type:          "node.value_recorded",
		Subject:       EventSubject{Kind: "node", ID: "n1"},
		Data:          map[string]any{"key": "ts", "kind": "clock"},
		Redaction:     EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	nv := RecordedNodeValue{RunID: runID, NodeAttemptID: "att1", Key: "ts", Kind: "clock", ValueJSON: []byte(`"2026-12-10T00:00:00Z"`), ValueDigest: canon.DigestBytes([]byte(`"2026-12-10T00:00:00Z"`))}
	if err := st.RecordNodeValue(nv, epoch, ev5); err != nil {
		t.Fatalf("RecordNodeValue: %v", err)
	}
	gotNV, ok, err := st.GetNodeValue(runID, "att1", "ts")
	if err != nil || !ok || string(gotNV.ValueJSON) != string(nv.ValueJSON) {
		t.Fatalf("GetNodeValue: ok=%v err=%v val=%s", ok, err, string(gotNV.ValueJSON))
	}

	// Content-addressed artifact commit + read
	artData := []byte(`{"report":"ok"}`)
	ev6 := EventEnvelope{
		SchemaVersion: "0.1.0-alpha",
		EventID:       "01950000-0000-7000-8000-000000000015",
		RunID:         runID,
		Sequence:      6,
		OccurredAt:    now,
		Type:          "artifact.committed",
		Subject:       EventSubject{Kind: "artifact", ID: "art-1"},
		Data:          map[string]any{"artifact_id": "art-1"},
		Redaction:     EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	meta, err := st.CommitArtifact(cap.ArtifactRefData{
		SchemaVersion: "0.1.0-alpha",
		ArtifactID:    "art-1",
		Version:       1,
		MediaType:     "application/json",
		CreatedBy:     cap.ArtifactCreatedBy{RunID: runID, GraphID: rec.GraphID, NodeID: "n1"},
	}, artData, epoch, ev6)
	if err != nil {
		t.Fatalf("CommitArtifact: %v", err)
	}
	readBack, _, err := st.ReadArtifact("art-1", 1, meta.Digest, 1024)
	if err != nil || string(readBack) != string(artData) {
		t.Fatalf("ReadArtifact: data=%q err=%v", string(readBack), err)
	}

	evs, err := st.ListEvents(runID, 0)
	if err != nil || len(evs) != 6 {
		t.Fatalf("ListEvents: len=%d err=%v", len(evs), err)
	}
}

func TestStoreConformance_MemorySQLiteAndMemoryLease(t *testing.T) {
	t.Run("L1_MemoryStore", func(t *testing.T) {
		st := NewMemoryStore()
		defer st.Close()
		runStoreConformance(t, st)
	})
	t.Run("L2_SQLiteStore", func(t *testing.T) {
		dir := t.TempDir()
		st, err := OpenSQLite(filepath.Join(dir, "runtime.db"), filepath.Join(dir, "artifacts"), false)
		if err != nil {
			t.Fatalf("OpenSQLite: %v", err)
		}
		defer st.Close()
		runStoreConformance(t, st)
	})
	t.Run("L3_MemoryLeaseStore", func(t *testing.T) {
		b := NewMemoryLeaseBackend(nil)
		st := b.Handle("worker-1")
		defer st.Close()
		runStoreConformance(t, st)
	})
	t.Run("L3_PostgresStore_Live", func(t *testing.T) {
		dsn := os.Getenv("WAYFOUNDRY_TEST_POSTGRES_DSN")
		if dsn == "" {
			t.Skip("WAYFOUNDRY_TEST_POSTGRES_DSN not set; skipping live PostgreSQL conformance test")
		}
		schema := "wf_test_" + time.Now().UTC().Format("20060102150405")
		st, err := OpenPostgres(context.Background(), PostgresOptions{
			DSN:          dsn,
			Schema:       schema,
			ArtifactKind: "postgres",
			WorkerID:     "pg-worker-1",
		})
		if err != nil {
			t.Fatalf("OpenPostgres: %v", err)
		}
		defer st.Close()
		runStoreConformance(t, st)
	})
}

func TestMemoryLeaseStore_ExpiryTakeoverAndFencing(t *testing.T) {
	cur := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	b := NewMemoryLeaseBackend(func() time.Time { return cur })
	w1 := b.Handle("worker-1")
	w2 := b.Handle("worker-2")

	runID := "01950000-0000-7000-8000-000000000101"
	err := w1.CreateRun(RunRecord{
		WorkflowID: "wf-1", RunID: runID, GraphID: "g1", Status: "queued",
		Principal: config.Principal{PrincipalID: "user:op", PrincipalClass: "operator"},
		CreatedAt: "2026-12-10T00:00:00Z", DeadlineAt: "2026-12-10T01:00:00Z",
	}, "", "", "", nil, nil)
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	// Worker 1 claims run.
	c1, err := w1.ClaimNextRun(context.Background(), "worker-1", 10*time.Second)
	if err != nil || c1 == nil || c1.Run.OwnerEpoch != 1 || c1.NeedsRecovery {
		t.Fatalf("unexpected c1: %+v err=%v", c1, err)
	}

	// Worker 2 sees no claimable work while lease is live.
	c2, err := w2.ClaimNextRun(context.Background(), "worker-2", 10*time.Second)
	if err != nil || c2 != nil {
		t.Fatalf("expected no claimable run while lease active, got %+v err=%v", c2, err)
	}

	// Worker 1 marks run running.
	r1 := c1.Run
	r1.Status = "running"
	if err := w1.UpdateRunAndAppendEvents(r1, c1.Run.OwnerEpoch, nil, nil); err != nil {
		t.Fatalf("w1 update running: %v", err)
	}

	// Advance clock past lease expiry: Worker 2 takes over with epoch 2 and NeedsRecovery=true.
	cur = cur.Add(15 * time.Second)
	c2, err = w2.ClaimNextRun(context.Background(), "worker-2", 10*time.Second)
	if err != nil || c2 == nil || c2.Run.OwnerEpoch != 2 || !c2.NeedsRecovery || c2.PreviousOwner != "worker-1" {
		t.Fatalf("expected takeover with epoch 2 & NeedsRecovery=true, got %+v err=%v", c2, err)
	}

	// Stale Worker 1 heartbeat and writes MUST fail closed with ErrStaleOwnerEpoch.
	if err := w1.RenewLease(context.Background(), runID, "worker-1", c1.Run.OwnerEpoch, 10*time.Second); !errors.Is(err, ErrStaleOwnerEpoch) {
		t.Fatalf("expected stale RenewLease error, got %v", err)
	}
	if err := w1.UpdateRunAndAppendEvents(r1, c1.Run.OwnerEpoch, nil, nil); !errors.Is(err, ErrStaleOwnerEpoch) {
		t.Fatalf("expected stale UpdateRunAndAppendEvents error, got %v", err)
	}

	// Worker 2 renews and releases cleanly.
	if err := w2.RenewLease(context.Background(), runID, "worker-2", c2.Run.OwnerEpoch, 10*time.Second); err != nil {
		t.Fatalf("w2 RenewLease: %v", err)
	}
	if err := w2.ReleaseLease(context.Background(), runID, "worker-2", c2.Run.OwnerEpoch); err != nil {
		t.Fatalf("w2 ReleaseLease: %v", err)
	}
}
