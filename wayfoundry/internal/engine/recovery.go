package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
)

// RecoverAll implements L2 startup recovery (WF-RECOVERY-001..016, WF-APPROVAL-010, WF-EFFECT-010..017).
// It is idempotent and safe to run multiple times before scheduling work (WF-RECOVERY-007).
func (e *Engine) RecoverAll(ctx context.Context) error {
	runs, err := e.store.ListNonTerminalRuns()
	if err != nil {
		return err
	}
	for _, run := range runs {
		if e.isAlreadySettledForRecovery(run) {
			continue
		}
		if err := e.recoverOneRun(ctx, run); err != nil {
			return err
		}
	}
	return nil
}

// isAlreadySettledForRecovery prevents redundant recovery.started/recovery.completed
// event-log bloat on unrelated CLI commands for runs that are already durably settled
// (e.g. already suspended for the same INCOMPATIBLE_DEFINITION, or cleanly waiting_approval
// with valid definition, unexpired deadline/approvals, and no crashed in-flight operations).
func (e *Engine) isAlreadySettledForRecovery(run store.RunRecord) bool {
	now := e.clock.Now().UTC()
	hasActiveOp := func() bool {
		ops, err := e.store.ListOperations(run.RunID)
		if err != nil {
			return true
		}
		for _, op := range ops {
			if op.Status == "started" || op.Status == "reconciling" {
				return true
			}
		}
		return false
	}
	deadlineExpired := func() bool {
		if run.DeadlineAt == "" {
			return false
		}
		dl, err := time.Parse(time.RFC3339Nano, run.DeadlineAt)
		return err == nil && now.After(dl)
	}
	switch run.Status {
	case "queued":
		if e.checkRunCompatibility(run) != nil || deadlineExpired() || hasActiveOp() {
			return false
		}
		return true
	case "suspended":
		if run.Failure != nil && run.Failure.Code == "INCOMPATIBLE_DEFINITION" {
			if e.checkRunCompatibility(run) != nil {
				return true
			}
			return false
		}
		if e.checkRunCompatibility(run) != nil || deadlineExpired() || hasActiveOp() {
			return false
		}
		return true
	case "waiting_approval":
		if e.checkRunCompatibility(run) != nil || deadlineExpired() || hasActiveOp() {
			return false
		}
		apps, err := e.store.ListApprovals(run.RunID, true)
		if err != nil || len(apps) == 0 {
			return false
		}
		for _, ap := range apps {
			if ap.ExpiresAt != "" {
				if exp, err := time.Parse(time.RFC3339Nano, ap.ExpiresAt); err == nil && now.After(exp) {
					return false
				}
			}
		}
		return true
	default:
		return false
	}
}

func (e *Engine) epochForRunRecord(run store.RunRecord) int64 {
	if e.store.Profile() == "L3" {
		return run.OwnerEpoch
	}
	return e.store.OwnerEpoch()
}

func (e *Engine) recoverOneRun(ctx context.Context, run store.RunRecord) error {
	now := e.clock.Now().UTC()
	nowStr := canon.FormatTimestamp(now)
	recoveryID := e.uuids.NewUUIDv7()
	epoch := e.epochForRunRecord(run)

	// Emit recovery.started (WF-RECOVERY-006)
	evStartID := e.uuids.NewUUIDv7()
	cause0 := run.LastEventID
	startEv := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          evStartID,
		RunID:            run.RunID,
		Sequence:         run.LastSequence + 1,
		OccurredAt:       nowStr,
		Type:             "recovery.started",
		Subject:          store.EventSubject{Kind: "recovery", ID: recoveryID},
		Execution:        store.EventExecution{GraphID: run.GraphID, Attempt: run.AttemptNumber},
		Data:             map[string]any{"recovery_id": recoveryID, "owner_epoch": epoch},
		CausationEventID: &cause0,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	run.OwnerEpoch = epoch
	if err := e.store.UpdateRunAndAppendEvents(run, epoch, []store.EventEnvelope{startEv}, nil); err != nil {
		return err
	}
	run, _ = e.store.GetRun(run.RunID)

	// 1. Check definition/configuration compatibility (WF-RECOVERY-008..011)
	if err := e.checkRunCompatibility(run); err != nil {
		return e.finishRecovery(run, recoveryID, "suspended", "suspended", &cap.FailureData{
			Kind:    "incompatible_definition",
			Code:    "INCOMPATIBLE_DEFINITION",
			Message: err.Error(),
		})
	}

	// 2. Verify checkpoints (fallback to older verified checkpoint if newest corrupt per WF-RECOVERY-002..004)
	events, err := e.store.ListEvents(run.RunID, 0)
	if err != nil {
		return err
	}
	evBySeq := make(map[int64]store.EventEnvelope, len(events))
	for _, ev := range events {
		evBySeq[ev.Sequence] = ev
	}
	cps, _ := e.store.ListCheckpoints(run.RunID)
	var validCP *store.Checkpoint
	for i := len(cps) - 1; i >= 0; i-- {
		cp := cps[i]
		expectedDigest := computeCheckpointDigest(cp)
		evAtSeq, hasEv := evBySeq[cp.AfterSequence]
		if cp.SnapshotDigest == expectedDigest && hasEv && evAtSeq.EventID == cp.LastEventID {
			validCP = &cp
			break
		}
	}
	// If checkpoints exist but ALL are corrupt, check for in-doubt external effects (WF-RECOVERY-004)
	if len(cps) > 0 && validCP == nil {
		ops, _ := e.store.ListOperations(run.RunID)
		hasInDoubt := false
		for _, op := range ops {
			if op.Status == "started" || op.Status == "unknown" || op.Status == "reconciling" {
				hasInDoubt = true
				break
			}
		}
		if hasInDoubt {
			return e.finishRecovery(run, recoveryID, "outcome_unknown", "outcome_unknown", &cap.FailureData{
				Kind:    "dependency",
				Code:    "CORRUPT_CHECKPOINT_IN_DOUBT_EFFECT",
				Message: "all checkpoints corrupt while an external effect was in doubt",
			})
		}
		return e.finishRecovery(run, recoveryID, "failed", "failed", &cap.FailureData{
			Kind:    "dependency",
			Code:    "CORRUPT_CHECKPOINT",
			Message: "no valid checkpoint available for recovery",
		})
	}

	// 3. Expire overdue pending approvals before scheduling effects (WF-APPROVAL-010)
	pendingApprovals, _ := e.store.ListApprovals(run.RunID, true)
	stillPendingApproval := false
	expiredAny := false
	for _, ap := range pendingApprovals {
		expT, perr := time.Parse(time.RFC3339Nano, ap.ExpiresAt)
		if perr == nil && now.After(expT) {
			if _, eerr := e.expireApproval(ap, now); eerr == nil {
				expiredAny = true
				run, _ = e.store.GetRun(run.RunID)
			}
		} else {
			stillPendingApproval = true
		}
	}
	if expiredAny && !stillPendingApproval {
		return e.finishRecovery(run, recoveryID, "failed", "failed", &cap.FailureData{
			Kind:    "approval_required",
			Code:    "APPROVAL_EXPIRED",
			Message: "pending approval expired during downtime",
		})
	}

	// 4. Inspect in-doubt external operations (WF-EFFECT-010..017, WF-RECOVERY-013..015)
	ops, _ := e.store.ListOperations(run.RunID)
	hasUnknown := false
	hasCompleted := false
	for _, op := range ops {
		if op.Status == "completed" && op.OutcomeStatus == "ok" {
			hasCompleted = true
			continue
		}
		if op.Status == "unknown" {
			hasUnknown = true
			continue
		}
		if op.Status == "started" || op.Status == "reconciling" {
			// Idempotency guard (WF-RECOVERY-007): if a prior startup recovery already ran
			// probe #1 and deferred remaining probes to ResumeRun while the run is suspended,
			// do not re-probe again on repeated RecoverAll calls.
			if op.Status == "reconciling" && op.ReconcileAttempts > 0 && run.Status == "suspended" {
				continue
			}

			switch op.RetryPolicy {
			case "never_auto_retry":
				// WF-RECOVERY-013: immediately becomes unknown and emits explicit effect.completed(unknown).
				op.Status = "unknown"
				fail := &cap.FailureData{
					Kind:      "dependency",
					Code:      "EFFECT_IN_DOUBT_NEVER_AUTO_RETRY",
					Message:   "operation was started before crash and policy is never_auto_retry",
					Retryable: false,
				}
				e.persistRecoveryEffectOutcome(&run, &op, "unknown", nil, fail)
				hasUnknown = true

			case "reconcile":
				// WF-EFFECT-014..017: invoke read-only reconcile handler (immediate probe #1;
				// if still pending within settle bounds, stays reconciling for ResumeRun).
				resolved, rerr := e.reconcileOperation(ctx, &run, op)
				if rerr != nil || resolved.Status == "unknown" {
					hasUnknown = true
				} else if resolved.Status == "completed" && resolved.OutcomeStatus == "ok" {
					hasCompleted = true
				}

			case "idempotency_key", "safe_retry":
				// Check remote idempotency key retention window before allowing blind replay.
				toolRec, _ := e.manifest.FindTool(op.ToolID)
				bound, hasBound := e.registry.Tools[op.ToolID]
				if op.RetryPolicy == "idempotency_key" && hasBound && isIdempotencyRetentionExpired(toolRec, bound.Spec, op, now) {
					if bound.Spec.ReconcileFn != nil {
						resolved, rerr := e.reconcileOperation(ctx, &run, op)
						if rerr != nil || resolved.Status == "unknown" {
							hasUnknown = true
						} else if resolved.Status == "completed" && resolved.OutcomeStatus == "ok" {
							hasCompleted = true
						}
					} else {
						op.Status = "unknown"
						fail := &cap.FailureData{
							Kind:      "dependency",
							Code:      "IDEMPOTENCY_KEY_EXPIRED",
							Message:   "idempotency key retention window expired during downtime; blind replay forbidden",
							Retryable: false,
						}
						e.persistRecoveryEffectOutcome(&run, &op, "unknown", nil, fail)
						hasUnknown = true
					}
					continue
				}

				// WF-RECOVERY-014: may proceed if deadline & budgets permit; otherwise becomes unknown
				dl, derr := time.Parse(time.RFC3339Nano, run.DeadlineAt)
				if (derr == nil && now.After(dl)) || run.BudgetUsed.ToolCallsUsed >= run.Limits.ToolCalls {
					op.Status = "unknown"
					fail := &cap.FailureData{
						Kind:      "budget_exhausted",
						Code:      "IN_DOUBT_BUDGET_EXHAUSTED",
						Message:   "in-doubt operation cannot retry because deadline or budget is exhausted",
						Retryable: false,
					}
					e.persistRecoveryEffectOutcome(&run, &op, "unknown", nil, fail)
					hasUnknown = true
				} else {
					// Mark ready for idempotent retry on resume
					op.Status = "ready"
					_ = e.store.UpsertOperation(op, epoch, nil, nil, nil)
				}
			}
		}
	}

	if hasUnknown {
		targetRunStatus := "outcome_unknown"
		if hasCompleted {
			targetRunStatus = "partially_completed"
		}
		return e.finishRecovery(run, recoveryID, "outcome_unknown", targetRunStatus, &cap.FailureData{
			Kind:      "dependency",
			Code:      "EFFECT_OUTCOME_UNKNOWN",
			Message:   "one or more external effects remained in doubt after recovery",
			Retryable: false,
		})
	}

	// 5. Preserve waiting_approval business status if still awaiting approval (WF-EVENT-018)
	if stillPendingApproval {
		return e.finishRecovery(run, recoveryID, "succeeded", "waiting_approval", nil)
	}

	// 6. Check absolute wall-clock deadline (WF-RECOVERY-012)
	if dl, perr := time.Parse(time.RFC3339Nano, run.DeadlineAt); perr == nil && now.After(dl) {
		return e.finishRecovery(run, recoveryID, "failed", "failed", &cap.FailureData{
			Kind:    "budget_exhausted",
			Code:    "WALL_CLOCK_EXHAUSTED",
			Message: "absolute wall-clock deadline expired across downtime",
		})
	}

	// Mark run suspended so ResumeRun (or scheduler) can cleanly transition suspended -> queued -> running
	if run.Status == "running" {
		return e.finishRecovery(run, recoveryID, "succeeded", "suspended", nil)
	}
	return e.finishRecovery(run, recoveryID, "succeeded", run.Status, nil)
}

func (e *Engine) persistRecoveryEffectOutcome(run *store.RunRecord, op *store.OperationRecord, outcomeStatus string, outputJSON []byte, fail *cap.FailureData) {
	epoch := e.epochForRunRecord(*run)
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	outcomeID := op.OutcomeID
	if outcomeID == "" {
		outcomeID = e.uuids.NewUUIDv7()
		op.OutcomeID = outcomeID
	}
	op.OutcomeStatus = outcomeStatus
	op.OutcomeOutputJSON = outputJSON
	op.Failure = fail

	var outVal any
	if len(outputJSON) > 0 {
		_ = json.Unmarshal(outputJSON, &outVal)
	}
	toRec := store.ToolOutcomeRecord{
		SchemaVersion:  wayfoundry.SpecVersion,
		OutcomeID:      outcomeID,
		OperationID:    op.OperationID,
		RunID:          run.RunID,
		ToolID:         op.ToolID,
		Status:         outcomeStatus,
		Effects:        op.Effects,
		ResourceScopes: op.Scopes,
		ObservedAt:     nowStr,
		Output:         outVal,
		Failure:        fail,
		Retry: store.ToolOutcomeRetry{
			Policy:                op.RetryPolicy,
			Attempt:               op.Attempt,
			MayRetryAutomatically: false,
		},
	}
	_ = e.store.SaveToolOutcome(toRec)

	evID := e.uuids.NewUUIDv7()
	cause := run.LastEventID
	ev := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       evID,
		RunID:         run.RunID,
		Sequence:      run.LastSequence + 1,
		OccurredAt:    nowStr,
		Type:          "effect.completed",
		Subject:       store.EventSubject{Kind: "effect", ID: op.OperationID},
		Execution: store.EventExecution{
			GraphID:         op.GraphID,
			NodeID:          op.NodeID,
			ToolID:          op.ToolID,
			GraphInstanceID: op.GraphInstanceID,
			NodeAttemptID:   op.NodeAttemptID,
			OperationID:     op.OperationID,
			Attempt:         run.AttemptNumber,
		},
		Data: map[string]any{
			"operation_attempt": int64(op.Attempt),
			"outcome_id":        outcomeID,
			"status":            outcomeStatus,
		},
		CausationEventID: &cause,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	run.LastSequence++
	run.LastEventID = evID
	_ = e.store.UpsertOperation(*op, epoch, []store.EventEnvelope{ev}, run, nil)
}

func (e *Engine) reconcileOperation(ctx context.Context, run *store.RunRecord, op store.OperationRecord) (store.OperationRecord, error) {
	bound, ok := e.registry.Tools[op.ToolID]
	if !ok || bound.Spec.ReconcileFn == nil {
		op.Status = "unknown"
		fail := &cap.FailureData{Kind: "incompatible_definition", Code: "RECONCILE_HANDLER_MISSING", Message: "reconcile handler unavailable"}
		e.persistRecoveryEffectOutcome(run, &op, "unknown", nil, fail)
		return op, nil
	}

	toolRec, hasTool := e.manifest.FindTool(op.ToolID)
	eff := resolveEffectiveTarget(toolRec, bound.Spec)
	isEventual := eff.consistency == "eventual"
	now := e.clock.Now().UTC()

	if op.ReconcileAttempts >= eff.maxReconcileAttempts || (op.ReconcileAttempts > 0 && isSettleWindowExpired(eff, op, now)) {
		op.Status = "unknown"
		fail := &cap.FailureData{
			Kind:      "dependency",
			Code:      "RECONCILIATION_WINDOW_EXHAUSTED",
			Message:   "reconciliation probes or settle window exhausted during recovery",
			Retryable: false,
		}
		e.persistRecoveryEffectOutcome(run, &op, "unknown", nil, fail)
		return op, nil
	}

	epoch := e.epochForRunRecord(*run)
	nowStr := canon.FormatTimestamp(now)
	op.Status = "reconciling"
	op.ReconcileAttempts++
	ev1ID := e.uuids.NewUUIDv7()
	cause1 := run.LastEventID
	ev1 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev1ID,
		RunID:            run.RunID,
		Sequence:         run.LastSequence + 1,
		OccurredAt:       nowStr,
		Type:             "effect.reconciliation_started",
		Subject:          store.EventSubject{Kind: "effect", ID: op.OperationID},
		Execution:        store.EventExecution{GraphID: op.GraphID, NodeID: op.NodeID, ToolID: op.ToolID, GraphInstanceID: op.GraphInstanceID, NodeAttemptID: op.NodeAttemptID, OperationID: op.OperationID, Attempt: run.AttemptNumber},
		Data:             map[string]any{"reconciliation_attempt": int64(op.ReconcileAttempts)},
		CausationEventID: &cause1,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	run.LastSequence++
	run.LastEventID = ev1ID
	run.BudgetUsed.ToolCallsUsed++
	_ = e.store.UpsertOperation(op, epoch, []store.EventEnvelope{ev1}, run, nil)

	tctx := &toolCtx{
		ctx:     ctx,
		opID:    op.OperationID,
		attempt: op.ReconcileAttempts,
		effects: toToolEffects(op.Effects),
		scopes:  op.Scopes,
		idemKey: op.IdempotencyKey,
		hasIdem: op.IdempotencyKey != "",
		adapter: bound.Adapter,
	}
	status, outcome, pendingReason, fail := bound.Spec.ReconcileFn(tctx, op.OperationID, op.ArgumentsJSON, op.IdempotencyDigest, op.ReconcileAttempts)

	if status == "absent" && isEventual {
		status = "unknown"
		fail = &cap.FailureData{
			Kind:      "bug",
			Code:      "EVENTUAL_ABSENT_FORBIDDEN",
			Message:   "reconcile returned absent for an eventually consistent target; auto-retry forbidden",
			Retryable: false,
		}
	}

	doneTime := e.clock.Now().UTC()
	doneNow := canon.FormatTimestamp(doneTime)
	ev2ID := e.uuids.NewUUIDv7()
	cause2 := run.LastEventID
	compData := map[string]any{"status": status}

	var termOutcomeStatus string
	var termOutputJSON []byte
	var termFail *cap.FailureData

	switch status {
	case "completed":
		outcomeID := e.uuids.NewUUIDv7()
		op.Status = "completed"
		op.OutcomeID = outcomeID
		termOutcomeStatus = "ok"
		if outcome != nil {
			termOutcomeStatus = outcome.Status
			termOutputJSON = outcome.OutputJSON
			termFail = outcome.Failure
			if hasTool && (termOutcomeStatus == "ok" || termOutcomeStatus == "partial") {
				if verr := e.validateContract(toolRec.OutputSchema, termOutputJSON); verr != nil {
					termOutcomeStatus = "failed"
					termOutputJSON = nil
					termFail = &cap.FailureData{Kind: "validation", Code: "TOOL_OUTPUT_SCHEMA_FAILED", Message: verr.Error()}
				}
			}
		}
		op.OutcomeStatus = termOutcomeStatus
		op.OutcomeOutputJSON = termOutputJSON
		op.Failure = termFail
		compData["outcome_id"] = outcomeID
	case "absent":
		op.Status = "ready"
	case "pending":
		if pendingReason != "" {
			pendingReason, _ = canon.RedactString(pendingReason)
			compData["reason"] = pendingReason
		}
		if op.ReconcileAttempts < eff.maxReconcileAttempts && !isSettleWindowExpired(eff, op, doneTime) && run.BudgetUsed.ToolCallsUsed < run.Limits.ToolCalls {
			// Keep op in reconciling so ResumeRun performs remaining bounded backoff probes without blocking startup.
			op.Status = "reconciling"
		} else {
			op.Status = "unknown"
			termOutcomeStatus = "unknown"
			termFail = &cap.FailureData{
				Kind:      "dependency",
				Code:      "RECONCILIATION_WINDOW_EXHAUSTED",
				Message:   "reconciliation remained pending past max probes or settle window",
				Retryable: false,
			}
			op.Failure = termFail
		}
	default:
		if fail == nil {
			fail = &cap.FailureData{Kind: "dependency", Code: "RECONCILIATION_UNKNOWN", Message: "reconciliation could not prove outcome"}
		}
		compData["failure"] = fail
		if e.cfg != nil && e.cfg.OutagePolicy == "suspend" && isRecoverableReconcileOutageFailure(fail) {
			op.Status = "reconciling"
			op.Failure = fail
		} else {
			op.Status = "unknown"
			termOutcomeStatus = "unknown"
			termFail = fail
			op.Failure = fail
		}
	}

	ev2 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev2ID,
		RunID:            run.RunID,
		Sequence:         run.LastSequence + 1,
		OccurredAt:       doneNow,
		Type:             "effect.reconciliation_completed",
		Subject:          store.EventSubject{Kind: "effect", ID: op.OperationID},
		Execution:        store.EventExecution{GraphID: op.GraphID, NodeID: op.NodeID, ToolID: op.ToolID, GraphInstanceID: op.GraphInstanceID, NodeAttemptID: op.NodeAttemptID, OperationID: op.OperationID, Attempt: run.AttemptNumber},
		Data:             compData,
		CausationEventID: &cause2,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	run.LastSequence++
	run.LastEventID = ev2ID
	_ = e.store.UpsertOperation(op, epoch, []store.EventEnvelope{ev2}, run, nil)

	if termOutcomeStatus != "" {
		e.persistRecoveryEffectOutcome(run, &op, termOutcomeStatus, termOutputJSON, termFail)
	}
	return op, nil
}

func (e *Engine) finishRecovery(run store.RunRecord, recoveryID, recoveryStatus, targetRunStatus string, fail *cap.FailureData) error {
	now := e.clock.Now().UTC()
	nowStr := canon.FormatTimestamp(now)
	epoch := e.epochForRunRecord(run)
	var evs []store.EventEnvelope
	seq := run.LastSequence
	lastEv := run.LastEventID

	// WF-PERSIST-018: When recovery terminates a run (e.g. WALL_CLOCK_EXHAUSTED, APPROVAL_EXPIRED,
	// CORRUPT_CHECKPOINT, EFFECT_OUTCOME_UNKNOWN), close any open node visits and graph instances
	// before run.status_changed/run.completed and update wall_clock_ms_used.
	if store.IsTerminalRunStatus(targetRunStatus) {
		closeEvs, nextSeq, nextLastEv := e.buildCloseOpenNodesAndGraphsEvents(run, targetRunStatus, fail, nowStr, seq, lastEv)
		evs = append(evs, closeEvs...)
		seq = nextSeq
		lastEv = nextLastEv
		run.BudgetUsed.WallClockMSUsed = computeWallClockMSUsed(run, now)
	}

	if run.Status != targetRunStatus {
		seq++
		evID := e.uuids.NewUUIDv7()
		cause := lastEv
		scData := map[string]any{"from": run.Status, "to": targetRunStatus, "attempt_id": run.AttemptID}
		if fail != nil {
			scData["reason"] = fail.Kind
			scData["failure"] = fail
		}
		evs = append(evs, store.EventEnvelope{
			SchemaVersion:    wayfoundry.SpecVersion,
			EventID:          evID,
			RunID:            run.RunID,
			Sequence:         seq,
			OccurredAt:       nowStr,
			Type:             "run.status_changed",
			Subject:          store.EventSubject{Kind: "run", ID: run.RunID},
			Execution:        store.EventExecution{GraphID: run.GraphID, Attempt: run.AttemptNumber},
			Data:             scData,
			CausationEventID: &cause,
			CorrelationID:    run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		})
		lastEv = evID
		run.Status = targetRunStatus
	}

	if store.IsTerminalRunStatus(targetRunStatus) {
		seq++
		evID := e.uuids.NewUUIDv7()
		cause := lastEv
		compData := map[string]any{"status": targetRunStatus}
		if fail != nil {
			compData["failure"] = fail
		}
		evs = append(evs, store.EventEnvelope{
			SchemaVersion:    wayfoundry.SpecVersion,
			EventID:          evID,
			RunID:            run.RunID,
			Sequence:         seq,
			OccurredAt:       nowStr,
			Type:             "run.completed",
			Subject:          store.EventSubject{Kind: "run", ID: run.RunID},
			Execution:        store.EventExecution{GraphID: run.GraphID, Attempt: run.AttemptNumber},
			Data:             compData,
			CausationEventID: &cause,
			CorrelationID:    run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		})
		lastEv = evID
		run.CompletedAt = &nowStr
		run.Failure = fail
	} else if fail != nil {
		run.Failure = fail
	}

	seq++
	evRecID := e.uuids.NewUUIDv7()
	causeRec := lastEv
	recData := map[string]any{"recovery_id": recoveryID, "status": recoveryStatus}
	if fail != nil {
		recData["reason"] = fail.Kind
		recData["failure"] = fail
	}
	evs = append(evs, store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          evRecID,
		RunID:            run.RunID,
		Sequence:         seq,
		OccurredAt:       nowStr,
		Type:             "recovery.completed",
		Subject:          store.EventSubject{Kind: "recovery", ID: recoveryID},
		Execution:        store.EventExecution{GraphID: run.GraphID, Attempt: run.AttemptNumber},
		Data:             recData,
		CausationEventID: &causeRec,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	})
	return e.store.UpdateRunAndAppendEvents(run, epoch, evs, nil)
}

func (e *Engine) expireApproval(ap store.ApprovalRecord, now time.Time) (store.ApprovalRecord, error) {
	run, err := e.store.GetRun(ap.RunID)
	if err != nil {
		return store.ApprovalRecord{}, err
	}
	nowStr := canon.FormatTimestamp(now.UTC())
	evID := e.uuids.NewUUIDv7()
	cause := run.LastEventID
	execToolID := ap.Proposal.ToolID
	if ap.IsWorkflowGate || ap.MatchedRuleID == "workflow_approve_gate" {
		execToolID = ""
	}
	ev := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       evID,
		RunID:         ap.RunID,
		Sequence:      run.LastSequence + 1,
		OccurredAt:    nowStr,
		Type:          "approval.decided",
		Subject:       store.EventSubject{Kind: "approval", ID: ap.ApprovalID},
		Execution:     store.EventExecution{GraphID: ap.RequestedBy.GraphID, NodeID: ap.RequestedBy.NodeID, ToolID: execToolID, OperationID: ap.Proposal.OperationID, Attempt: run.AttemptNumber},
		Data: map[string]any{
			"status":                "expired",
			"source":                "runtime",
			"binding_digest":        ap.BindingDigest,
			"resume_id":             nil,
			"principal":             nil,
			"policy_digest":         nil,
			"authorization_rule_id": nil,
			"reason":                "approval deadline expired",
		},
		CausationEventID: &cause,
		CorrelationID:    run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	dec := store.ApprovalDecision{
		Status:        "expired",
		DecidedAt:     nowStr,
		Source:        "runtime",
		Reason:        "approval deadline expired",
		BindingDigest: ap.BindingDigest,
	}
	return e.store.DecideApprovalCAS(ap.ApprovalID, ap.BindingDigest, dec, "expired",
		"runtime", "", "", e.epochForRunRecord(run), []store.EventEnvelope{ev}, &run, nil)
}

// RunProjection matches docs/reference/schemas/run-projection.schema.json (WF-INSPECT-001..007).
type RunProjection struct {
	SchemaVersion            string                `json:"schema_version"`
	ProjectionID             string                `json:"projection_id"`
	WorkflowID               string                `json:"workflow_id"`
	RunID                    string                `json:"run_id"`
	DefinitionDigest         string                `json:"definition_digest"`
	GraphDefinitionDigest    string                `json:"graph_definition_digest,omitempty"`
	GraphConfigurationDigest string                `json:"graph_configuration_digest,omitempty"`
	BuildID                  string                `json:"build_id,omitempty"`
	Status                   string                `json:"status"`
	Principal                *config.Principal     `json:"principal,omitempty"`
	IdempotencyKey           string                `json:"idempotency_key,omitempty"`
	CancelledBy              *config.Principal     `json:"cancelled_by,omitempty"`
	CancelReason             string                `json:"cancel_reason,omitempty"`
	ObservedThroughSequence  int64                 `json:"observed_through_sequence"`
	CreatedAt                string                `json:"created_at"`
	StartedAt                *string               `json:"started_at"`
	CompletedAt              *string               `json:"completed_at"`
	Attempts                 []ProjectionAttempt   `json:"attempts"`
	Current                  ProjectionCurrent     `json:"current"`
	GraphInstances           []ProjectionGraphInst `json:"graph_instances"`
	NodeVisits               []ProjectionNodeVisit `json:"node_visits"`
	EdgeTraversals           []ProjectionEdgeTrav  `json:"edge_traversals"`
	ToolOutcomeIDs           []string              `json:"tool_outcome_ids"`
	ApprovalIDs              []string              `json:"approval_ids"`
	ArtifactRefs             []cap.ArtifactRefData `json:"artifact_refs"`
	LastCheckpointID         *string               `json:"last_checkpoint_id"`
	Terminal                 *ProjectionTerminal   `json:"terminal"`
	SuspensionFailure        *cap.FailureData      `json:"suspension_failure,omitempty"`
	HistoryComplete          bool                  `json:"history_complete"`
	ObservationGaps          []ProjectionGap       `json:"observation_gaps"`
	Budgets                  *store.BudgetUsage    `json:"budgets,omitempty"`
	Checkpoints              []store.Checkpoint    `json:"checkpoints,omitempty"`
}

type ProjectionAttempt struct {
	AttemptID string  `json:"attempt_id"`
	Number    int64   `json:"number"`
	StartedAt string  `json:"started_at"`
	EndedAt   *string `json:"ended_at"`
	Result    string  `json:"result"`
}

type ProjectionCurrent struct {
	ActiveGraphInstanceIDs []string `json:"active_graph_instance_ids"`
	ActiveNodeIDs          []string `json:"active_node_ids"`
	WaitingApprovalIDs     []string `json:"waiting_approval_ids"`
}

type ProjectionGraphInst struct {
	GraphInstanceID       string  `json:"graph_instance_id"`
	GraphID               string  `json:"graph_id"`
	ParentGraphInstanceID *string `json:"parent_graph_instance_id"`
	ParentNodeID          string  `json:"parent_node_id,omitempty"`
	Status                string  `json:"status"`
	StartedAt             string  `json:"started_at"`
	CompletedAt           *string `json:"completed_at"`
}

type ProjectionNodeVisit struct {
	NodeAttemptID   string  `json:"node_attempt_id"`
	GraphInstanceID string  `json:"graph_instance_id"`
	NodeID          string  `json:"node_id"`
	ItemKey         string  `json:"item_key,omitempty"`
	Attempt         int64   `json:"attempt"`
	Status          string  `json:"status"`
	StartedAt       string  `json:"started_at"`
	CompletedAt     *string `json:"completed_at"`
	RetryCount      int64   `json:"retry_count,omitempty"`
}

type ProjectionEdgeTrav struct {
	EdgeID      string `json:"edge_id"`
	On          string `json:"on"`
	RouteKey    string `json:"route_key,omitempty"`
	Sequence    int64  `json:"sequence"`
	TraversedAt string `json:"traversed_at"`
}

type ProjectionTerminal struct {
	Status  string           `json:"status"`
	Output  any              `json:"output,omitempty"`
	Failure *cap.FailureData `json:"failure,omitempty"`
}

type ProjectionGap struct {
	FromSequence    int64  `json:"from_sequence"`
	ThroughSequence int64  `json:"through_sequence"`
	Reason          string `json:"reason"`
}

// BuildProjection deterministically rebuilds a RunProjection from sequence 1 (WF-INSPECT-003..004).
func BuildProjection(
	projectionID string,
	run store.RunRecord,
	events []store.EventEnvelope,
	approvals []store.ApprovalRecord,
	outcomes []store.ToolOutcomeRecord,
	artifacts []cap.ArtifactRefData,
) (*RunProjection, error) {
	proj := &RunProjection{
		SchemaVersion:            wayfoundry.SpecVersion,
		ProjectionID:             projectionID,
		WorkflowID:               run.WorkflowID,
		RunID:                    run.RunID,
		DefinitionDigest:         run.DefinitionDigest,
		GraphDefinitionDigest:    run.GraphDefinitionDigest,
		GraphConfigurationDigest: run.GraphConfigurationDigest,
		BuildID:                  run.BuildID,
		Status:                   run.Status,
		IdempotencyKey:           run.IdempotencyKey,
		CreatedAt:                run.CreatedAt,
		StartedAt:                run.StartedAt,
		CompletedAt:              run.CompletedAt,
		Attempts:                 []ProjectionAttempt{},
		Current: ProjectionCurrent{
			ActiveGraphInstanceIDs: []string{},
			ActiveNodeIDs:          []string{},
			WaitingApprovalIDs:     []string{},
		},
		GraphInstances:  []ProjectionGraphInst{},
		NodeVisits:      []ProjectionNodeVisit{},
		EdgeTraversals:  []ProjectionEdgeTrav{},
		ToolOutcomeIDs:  []string{},
		ApprovalIDs:     []string{},
		ArtifactRefs:    artifacts,
		HistoryComplete: true,
		ObservationGaps: []ProjectionGap{},
		Budgets: &store.BudgetUsage{
			WallClockMSUsed: run.BudgetUsed.WallClockMSUsed,
			TransitionsUsed: run.BudgetUsed.TransitionsUsed,
			ModelCallsUsed:  run.BudgetUsed.ModelCallsUsed,
			ToolCallsUsed:   run.BudgetUsed.ToolCallsUsed,
			RetriesUsed:     run.BudgetUsed.RetriesUsed,
		},
	}
	if run.Principal.PrincipalID != "" {
		pCopy := run.Principal
		proj.Principal = &pCopy
	}
	if proj.ArtifactRefs == nil {
		proj.ArtifactRefs = []cap.ArtifactRefData{}
	}

	var lastSeq int64
	attemptsByNum := make(map[int64]int)
	graphIdx := make(map[string]int)
	nodeIdx := make(map[string]int)
	activeGraphs := make(map[string]bool)
	activeNodes := make(map[string]bool)
	waitingApps := make(map[string]bool)

	for _, ev := range events {
		if ev.Sequence <= lastSeq {
			continue // idempotent reapply (WF-INSPECT-003)
		}
		if ev.Sequence != lastSeq+1 {
			return nil, fmt.Errorf("WF-INSPECT-003: sequence gap between %d and %d", lastSeq, ev.Sequence)
		}
		lastSeq = ev.Sequence

		switch ev.Type {
		case "run.started":
			attID, _ := ev.Data["attempt_id"].(string)
			num := ev.Execution.Attempt
			if num < 1 {
				num = 1
			}
			attemptsByNum[num] = len(proj.Attempts)
			proj.Attempts = append(proj.Attempts, ProjectionAttempt{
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
			if cr := strVal(ev.Data["cancel_reason"]); cr != "" {
				proj.CancelReason = cr
			}
			if cp := decodePrincipalMap(ev.Data["principal"]); cp != nil {
				proj.CancelledBy = cp
			}
			if to, ok := ev.Data["to"].(string); ok {
				proj.Status = to
				if to == "running" {
					for i := range proj.NodeVisits {
						if (proj.NodeVisits[i].Status == "waiting_approval" || proj.NodeVisits[i].Status == "suspended") && proj.NodeVisits[i].CompletedAt == nil {
							proj.NodeVisits[i].Status = "running"
						}
					}
					for i := range proj.GraphInstances {
						if (proj.GraphInstances[i].Status == "waiting_approval" || proj.GraphInstances[i].Status == "suspended") && proj.GraphInstances[i].CompletedAt == nil {
							proj.GraphInstances[i].Status = "running"
						}
					}
				} else if to == "suspended" {
					for i := range proj.NodeVisits {
						if proj.NodeVisits[i].Status == "running" && proj.NodeVisits[i].CompletedAt == nil {
							proj.NodeVisits[i].Status = "suspended"
						}
					}
					for i := range proj.GraphInstances {
						if proj.GraphInstances[i].Status == "running" && proj.GraphInstances[i].CompletedAt == nil {
							proj.GraphInstances[i].Status = "suspended"
						}
					}
				}
				if idx, ok := attemptsByNum[ev.Execution.Attempt]; ok {
					if to == "suspended" || store.IsTerminalRunStatus(to) {
						proj.Attempts[idx].Result = to
						t := ev.OccurredAt
						proj.Attempts[idx].EndedAt = &t
					}
				}
			}

		case "run.completed":
			if cr := strVal(ev.Data["cancel_reason"]); cr != "" {
				proj.CancelReason = cr
			}
			if cp := decodePrincipalMap(ev.Data["principal"]); cp != nil {
				proj.CancelledBy = cp
			}
			if st, ok := ev.Data["status"].(string); ok {
				proj.Status = st
				t := ev.OccurredAt
				proj.CompletedAt = &t
				if store.IsTerminalRunStatus(st) {
					for i := range proj.NodeVisits {
						if proj.NodeVisits[i].CompletedAt == nil {
							proj.NodeVisits[i].Status = st
							ts := ev.OccurredAt
							proj.NodeVisits[i].CompletedAt = &ts
						}
					}
					for i := range proj.GraphInstances {
						if proj.GraphInstances[i].CompletedAt == nil {
							proj.GraphInstances[i].Status = st
							ts := ev.OccurredAt
							proj.GraphInstances[i].CompletedAt = &ts
						}
					}
					activeNodes = make(map[string]bool)
					activeGraphs = make(map[string]bool)
				}
			}

		case "graph.started":
			var parent *string
			if p, ok := ev.Data["parent_graph_instance_id"].(string); ok && p != "" {
				parent = &p
			}
			gid := ev.Execution.GraphInstanceID
			graphIdx[gid] = len(proj.GraphInstances)
			proj.GraphInstances = append(proj.GraphInstances, ProjectionGraphInst{
				GraphInstanceID:       gid,
				GraphID:               ev.Execution.GraphID,
				ParentGraphInstanceID: parent,
				ParentNodeID:          strVal(ev.Data["call_node_id"]),
				Status:                "running",
				StartedAt:             ev.OccurredAt,
			})
			activeGraphs[gid] = true

		case "graph.completed":
			gid := ev.Execution.GraphInstanceID
			if idx, ok := graphIdx[gid]; ok {
				if st, ok := ev.Data["status"].(string); ok {
					proj.GraphInstances[idx].Status = st
				}
				t := ev.OccurredAt
				proj.GraphInstances[idx].CompletedAt = &t
			}
			delete(activeGraphs, gid)

		case "node.started":
			naID := ev.Execution.NodeAttemptID
			nodeIdx[naID] = len(proj.NodeVisits)
			nodeAttempt := ev.Execution.Attempt
			if naVal, ok := jsonInt64(ev.Data["node_attempt"]); ok && naVal > 0 {
				nodeAttempt = naVal
			}
			proj.NodeVisits = append(proj.NodeVisits, ProjectionNodeVisit{
				NodeAttemptID:   naID,
				GraphInstanceID: ev.Execution.GraphInstanceID,
				NodeID:          ev.Execution.NodeID,
				ItemKey:         strVal(ev.Data["item_key"]),
				Attempt:         nodeAttempt,
				Status:          "running",
				StartedAt:       ev.OccurredAt,
			})
			activeNodes[ev.Execution.NodeID] = true

		case "node.completed":
			naID := ev.Execution.NodeAttemptID
			if idx, ok := nodeIdx[naID]; ok {
				if st, ok := ev.Data["status"].(string); ok {
					proj.NodeVisits[idx].Status = st
				}
				t := ev.OccurredAt
				proj.NodeVisits[idx].CompletedAt = &t
			}
			delete(activeNodes, ev.Execution.NodeID)

		case "edge.traversed":
			et := ProjectionEdgeTrav{
				EdgeID:      strVal(ev.Data["edge_id"]),
				On:          strVal(ev.Data["on"]),
				RouteKey:    strVal(ev.Data["route_key"]),
				Sequence:    ev.Sequence,
				TraversedAt: ev.OccurredAt,
			}
			proj.EdgeTraversals = append(proj.EdgeTraversals, et)

		case "node.retry_scheduled":
			if idx, ok := nodeIdx[ev.Execution.NodeAttemptID]; ok {
				proj.NodeVisits[idx].RetryCount++
			}

		case "approval.requested":
			waitingApps[ev.Subject.ID] = true
			if idx, ok := nodeIdx[ev.Execution.NodeAttemptID]; ok && proj.NodeVisits[idx].CompletedAt == nil {
				proj.NodeVisits[idx].Status = "waiting_approval"
			}
			if idx, ok := graphIdx[ev.Execution.GraphInstanceID]; ok && proj.GraphInstances[idx].CompletedAt == nil {
				proj.GraphInstances[idx].Status = "waiting_approval"
			}

		case "approval.decided":
			delete(waitingApps, ev.Subject.ID)
			if st, _ := ev.Data["status"].(string); st == "approved" {
				if idx, ok := nodeIdx[ev.Execution.NodeAttemptID]; ok && proj.NodeVisits[idx].Status == "waiting_approval" && proj.NodeVisits[idx].CompletedAt == nil {
					proj.NodeVisits[idx].Status = "running"
				}
				if idx, ok := graphIdx[ev.Execution.GraphInstanceID]; ok && proj.GraphInstances[idx].Status == "waiting_approval" && proj.GraphInstances[idx].CompletedAt == nil {
					proj.GraphInstances[idx].Status = "running"
				}
			}

		case "checkpoint.committed":
			if cid, ok := ev.Data["checkpoint_id"].(string); ok && cid != "" {
				c := cid
				proj.LastCheckpointID = &c
			}

		case "observation.gap":
			proj.HistoryComplete = false
			proj.ObservationGaps = append(proj.ObservationGaps, ProjectionGap{
				FromSequence:    ev.Sequence,
				ThroughSequence: ev.Sequence,
				Reason:          strVal(ev.Data["reason"]),
			})
		}
	}

	proj.ObservedThroughSequence = lastSeq
	if len(proj.Attempts) == 0 {
		proj.Attempts = append(proj.Attempts, ProjectionAttempt{
			AttemptID: run.AttemptID,
			Number:    run.AttemptNumber,
			StartedAt: run.CreatedAt,
			Result:    "running",
		})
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

	for _, o := range outcomes {
		proj.ToolOutcomeIDs = append(proj.ToolOutcomeIDs, o.OutcomeID)
	}
	for _, a := range approvals {
		proj.ApprovalIDs = append(proj.ApprovalIDs, a.ApprovalID)
	}

	if store.IsTerminalRunStatus(run.Status) {
		term := &ProjectionTerminal{
			Status:  run.Status,
			Failure: run.Failure,
		}
		if run.Status == "succeeded" && len(run.OutputJSON) > 0 {
			var outVal any
			_ = json.Unmarshal(run.OutputJSON, &outVal)
			term.Output = outVal
		}
		proj.Terminal = term
	} else if run.Status == "suspended" && run.Failure != nil {
		fCopy := *run.Failure
		proj.SuspensionFailure = &fCopy
	}
	return proj, nil
}

func strVal(v any) string {
	s, _ := v.(string)
	return s
}

func decodePrincipalMap(v any) *config.Principal {
	if v == nil {
		return nil
	}
	if p, ok := v.(config.Principal); ok && p.PrincipalID != "" {
		cp := p
		return &cp
	}
	if p, ok := v.(*config.Principal); ok && p != nil && p.PrincipalID != "" {
		cp := *p
		return &cp
	}
	if m, ok := v.(map[string]any); ok {
		p := config.Principal{
			PrincipalID:          strVal(m["principal_id"]),
			PrincipalClass:       strVal(m["principal_class"]),
			AuthenticationMethod: strVal(m["authentication_method"]),
			Assurance:            strVal(m["assurance"]),
		}
		if p.PrincipalID != "" {
			return &p
		}
	}
	return nil
}
