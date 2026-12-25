package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/schema"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func validateSchemaMap(sch map[string]any, raw []byte) error {
	return schema.ValidateJSON(sch, raw)
}

// maxInlineRetryAfter bounds server-supplied Retry-After sleeps during inline retries.
// Longer Retry-After hints suspend immediately when outage_policy is "suspend".
const maxInlineRetryAfter = 60 * time.Second

// errApprovalPaused is an internal sentinel indicating execution cleanly paused
// either for one or more durable approval gates or for a recoverable dependency/model outage.
type errApprovalPaused struct {
	ApprovalID      string
	OperationID     string
	ModelCallID     string
	ApprovalIDs     []string
	SuspendedOutage *cap.FailureData
	OutageReason    string // "dependency_outage" | "model_outage"
}

func (e *errApprovalPaused) Error() string {
	if e.SuspendedOutage != nil && e.ApprovalID == "" && len(e.ApprovalIDs) == 0 {
		if e.OutageReason == "model_outage" {
			return "suspended on model outage: " + e.SuspendedOutage.Message
		}
		return "suspended on dependency outage: " + e.SuspendedOutage.Message
	}
	return "waiting for approval " + e.ApprovalID
}

func mergeApprovalPaused(list []*errApprovalPaused) *errApprovalPaused {
	if len(list) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(list))
	var ids []string
	var firstOp string
	var firstModelCall string
	var firstOutage *cap.FailureData
	var firstOutageReason string
	for _, p := range list {
		if p == nil {
			continue
		}
		if firstOp == "" && p.OperationID != "" {
			firstOp = p.OperationID
		}
		if firstModelCall == "" && p.ModelCallID != "" {
			firstModelCall = p.ModelCallID
		}
		if firstOutage == nil && p.SuspendedOutage != nil {
			fCopy := *p.SuspendedOutage
			firstOutage = &fCopy
			firstOutageReason = p.OutageReason
		}
		if len(p.ApprovalIDs) > 0 {
			for _, id := range p.ApprovalIDs {
				if id != "" && !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
		} else if p.ApprovalID != "" && !seen[p.ApprovalID] {
			seen[p.ApprovalID] = true
			ids = append(ids, p.ApprovalID)
		}
	}
	if len(ids) == 0 && firstOutage == nil {
		return list[0]
	}
	firstID := ""
	if len(ids) > 0 {
		firstID = ids[0]
	}
	return &errApprovalPaused{
		ApprovalID:      firstID,
		OperationID:     firstOp,
		ModelCallID:     firstModelCall,
		ApprovalIDs:     ids,
		SuspendedOutage: firstOutage,
		OutageReason:    firstOutageReason,
	}
}

func isRecoverableOutageFailure(f *cap.FailureData) bool {
	if f == nil || !f.Retryable {
		return false
	}
	return f.Kind == "dependency" || f.Kind == "timeout" || f.Kind == "rate_limited"
}

func isRecoverableReconcileOutageFailure(f *cap.FailureData) bool {
	if f == nil {
		return false
	}
	return f.Kind == "dependency" || f.Kind == "timeout" || f.Kind == "rate_limited"
}

func isRecoverableModelOutage(pErr *model.ProviderError, fail *cap.FailureData) bool {
	if pErr == nil || !pErr.Retryable || fail == nil {
		return false
	}
	switch pErr.Kind {
	case model.ErrUnavailable, model.ErrTimeout, model.ErrRateLimited:
		return true
	default:
		return false
	}
}

func (n *nodeCtx) shouldSuspendOnOutage(toolRec manifest.ToolRecord, fail *cap.FailureData) bool {
	if n.eng.cfg == nil || n.eng.cfg.OutagePolicy != "suspend" {
		return false
	}
	if n.rs.run.Durability == "L1" {
		return false
	}
	if toolRec.RetryPolicy == "never_auto_retry" {
		return false
	}
	return isRecoverableOutageFailure(fail)
}

func (n *nodeCtx) shouldSuspendOnReconcileOutage(toolRec manifest.ToolRecord, fail *cap.FailureData) bool {
	if n.eng.cfg == nil || n.eng.cfg.OutagePolicy != "suspend" {
		return false
	}
	if n.rs.run.Durability == "L1" {
		return false
	}
	if toolRec.RetryPolicy == "never_auto_retry" {
		return false
	}
	return isRecoverableReconcileOutageFailure(fail)
}

func (n *nodeCtx) canResumeModelCall(profileName string, prof config.ModelProfile) bool {
	if n.ctx.Err() != nil {
		return false
	}
	n.rs.mu.Lock()
	defer n.rs.mu.Unlock()
	if n.eng.clock.Now().UTC().After(n.rs.deadline) {
		return false
	}
	if n.rs.run.BudgetUsed.ModelCallsUsed >= n.rs.run.Limits.ModelCalls {
		return false
	}
	if prof.TokenCeiling > 0 && n.rs.modelTokensUsed[profileName] >= prof.TokenCeiling {
		return false
	}
	if (prof.CostCeilingMicrounits > 0 && n.rs.modelCostUsed[profileName] >= prof.CostCeilingMicrounits) ||
		(prof.CostCeilingMicrounits == 0 && n.rs.modelCostUsed[profileName] > 0) {
		return false
	}
	return true
}

func (n *nodeCtx) shouldSuspendOnModelOutage(profileName string, prof config.ModelProfile, pErr *model.ProviderError, fail *cap.FailureData) bool {
	if n.eng.cfg == nil || n.rs.run.Durability == "L1" {
		return false
	}
	if n.eng.cfg.EffectiveModelOutagePolicy(prof) != "suspend" {
		return false
	}
	if !isRecoverableModelOutage(pErr, fail) {
		return false
	}
	return n.canResumeModelCall(profileName, prof)
}

func (n *nodeCtx) suspendForOutage(op *store.OperationRecord, nextOpStatus string, fail *cap.FailureData) cap.ToolOutcomeData {
	if fail != nil {
		fCopy := *fail
		fCopy.Message, _ = canon.RedactString(fCopy.Message)
		fail = &fCopy
	}
	op.Status = nextOpStatus
	op.Failure = fail
	n.rs.mu.Lock()
	runSnap := n.rs.run
	_ = n.eng.store.UpsertOperation(*op, n.rs.ownerEpoch, nil, &runSnap, nil)
	n.rs.mu.Unlock()
	n.pausedApproval = &errApprovalPaused{
		OperationID:     op.OperationID,
		SuspendedOutage: fail,
		OutageReason:    "dependency_outage",
	}
	return cap.ToolOutcomeData{Status: "failed", Failure: fail}
}

func (n *nodeCtx) suspendForModelOutage(modelCallID string, fail *cap.FailureData) ([]byte, *cap.FailureData) {
	if fail != nil {
		fCopy := *fail
		fCopy.Message, _ = canon.RedactString(fCopy.Message)
		if len(fail.Details) > 0 {
			fCopy.Details = make(map[string]string, len(fail.Details))
			for k, v := range fail.Details {
				fCopy.Details[k] = v
			}
		}
		fail = &fCopy
	}
	n.pausedApproval = &errApprovalPaused{
		ModelCallID:     modelCallID,
		SuspendedOutage: fail,
		OutageReason:    "model_outage",
	}
	return nil, fail
}

// concurrentScopeGuard proves pairwise disjoint resource scopes across concurrent mutating branches (WF-DSL-011).
type concurrentScopeGuard struct {
	mu           sync.Mutex
	allowMutate  bool
	branchScopes map[int][]string // branchOrdinal -> normalized mutating scopes
}

func (g *concurrentScopeGuard) claim(branchOrd int, effects []string, scopes []string) error {
	isMutating := false
	for _, eff := range effects {
		if eff == "write" || eff == "communicate" || eff == "destroy" {
			isMutating = true
			break
		}
	}
	if !isMutating {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.allowMutate {
		return fmt.Errorf("WF-DSL-011: concurrent mutating effect forbidden without IndependentEffects()")
	}
	for otherOrd, otherScopes := range g.branchScopes {
		if otherOrd == branchOrd {
			continue
		}
		for _, s1 := range scopes {
			for _, s2 := range otherScopes {
				if canon.ScopesOverlap(s1, s2) {
					return fmt.Errorf("WF-DSL-011: concurrent branches %d and %d have overlapping mutating scopes %q and %q", otherOrd, branchOrd, s1, s2)
				}
			}
		}
	}
	g.branchScopes[branchOrd] = append(g.branchScopes[branchOrd], scopes...)
	return nil
}

// runState holds in-memory coordination for one active run attempt.
type runState struct {
	mu                sync.Mutex
	run               store.RunRecord
	ownerEpoch        int64
	graphStates       map[string][]byte // graphInstanceID -> canonical state JSON
	graphStatuses     map[string]string // graphInstanceID -> status
	graphParents      map[string]*string
	graphIDs          map[string]string                // graphInstanceID -> graphID
	graphCallPaths    map[string][]store.CallPathFrame // graphInstanceID -> call path frames
	claimedGraphInsts map[string]bool                  // graphInstanceIDs already claimed by this active run attempt
	activeNodes       map[string]map[string]bool
	doneNodes         map[string]map[string]bool
	nodeAttempts      map[string]store.NodeAttemptSnap // nodeAttemptID -> latest snapshot
	nodeCause         map[string]string                // nodeAttemptID -> latest event_id for true causal chaining (WF-EVENT-007)
	readyWork         map[string]store.ReadyWorkItem   // graphInstanceID|nodeID -> ready item
	attemptCounts     map[string]int64                 // graphInstanceID|nodeID -> attempt counter
	loopVisits        map[string]int64                 // graphInstanceID|loopID -> count
	opIDsByRun        []string
	pendingApps       map[string]bool
	modelTokensUsed   map[string]int64 // profileName -> cumulative input+output tokens
	modelCostUsed     map[string]int64 // profileName -> cumulative cost microunits
	deadline          time.Time
	prng              *rand.Rand
	sem               chan struct{} // concurrency limiter per run (WF-SCHEDULE-007)
}

func (rs *runState) nextSeqLocked() (int64, *string) {
	rs.run.LastSequence++
	var cause *string
	if rs.run.LastEventID != "" {
		c := rs.run.LastEventID
		cause = &c
	}
	return rs.run.LastSequence, cause
}

func (rs *runState) nextSeqForNodeLocked(nodeAttemptID string) (int64, *string) {
	rs.run.LastSequence++
	var causeID string
	if nodeAttemptID != "" && rs.nodeCause != nil {
		causeID = rs.nodeCause[nodeAttemptID]
	}
	if causeID == "" {
		causeID = rs.run.LastEventID
	}
	var cause *string
	if causeID != "" {
		c := causeID
		cause = &c
	}
	return rs.run.LastSequence, cause
}

func (rs *runState) recordNodeEventLocked(nodeAttemptID, evID string) {
	rs.run.LastEventID = evID
	if nodeAttemptID != "" {
		if rs.nodeCause == nil {
			rs.nodeCause = make(map[string]string)
		}
		rs.nodeCause[nodeAttemptID] = evID
	}
}

func (n *nodeCtx) nextSeqLocked() (int64, *string) {
	return n.rs.nextSeqForNodeLocked(n.nodeAttemptID)
}

func (n *nodeCtx) recordEventLocked(evID string) {
	n.rs.recordNodeEventLocked(n.nodeAttemptID, evID)
}

func (n *nodeCtx) toolAttemptContext(toolID string) (context.Context, time.Time, context.CancelFunc) {
	now := n.eng.clock.Now().UTC()
	dl := n.rs.deadline
	if ms, ok := n.eng.cfg.AdapterTimeoutForTool(toolID); ok {
		adDL := now.Add(time.Duration(ms) * time.Millisecond)
		if dl.IsZero() || adDL.Before(dl) {
			dl = adDL
		}
	}
	if !dl.IsZero() {
		remaining := dl.Sub(now)
		if remaining < 0 {
			remaining = 0
		}
		ctx, cancel := context.WithTimeout(n.ctx, remaining)
		return ctx, dl, cancel
	}
	return n.ctx, dl, func() {}
}

// nodeCtx implements flow.NodeContext, tool.Invoker, model.Invoker, artifact.Invoker.
type nodeCtx struct {
	ctx              context.Context
	eng              *Engine
	rs               *runState
	graphRec         manifest.GraphRecord
	nodeRec          manifest.NodeRecord
	graphInstanceID  string
	nodeAttemptID    string
	allowTools       bool
	allowModels      bool
	allowArtifacts   bool
	allowClockRand   bool
	scopeGuard       *concurrentScopeGuard
	branchOrd        int
	pausedApproval   *errApprovalPaused
	crashErr         error
	readArtifactIDs  []string
	readArtifactSeen map[string]bool
}

func (n *nodeCtx) NodeContextSeal(cap.Seal) {}

func (n *nodeCtx) Deadline() (time.Time, bool) {
	if !n.rs.deadline.IsZero() {
		return n.rs.deadline, true
	}
	return n.ctx.Deadline()
}

func (n *nodeCtx) Done() <-chan struct{} { return n.ctx.Done() }
func (n *nodeCtx) Err() error            { return n.ctx.Err() }

func (n *nodeCtx) ToolRuntime(cap.Seal) cap.ToolRuntime {
	if !n.allowTools {
		return nil
	}
	return n
}

func (n *nodeCtx) ModelRuntime(cap.Seal) cap.ModelRuntime {
	if !n.allowModels {
		return nil
	}
	return n
}

func (n *nodeCtx) ArtifactRuntime(cap.Seal) cap.ArtifactRuntime {
	if !n.allowArtifacts {
		return nil
	}
	return n
}

// Now records and replays deterministic wall-clock timestamps (WF-STATE-004, WF-AUTHOR-013).
func (n *nodeCtx) Now(key string) (time.Time, error) {
	if !n.allowClockRand {
		return time.Time{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind: "authorization", Code: "CLOCK_FORBIDDEN", Message: "clock access is forbidden in pure control handlers",
		}}
	}
	if key == "" {
		return time.Time{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind: "validation", Code: "INVALID_CLOCK_KEY", Message: "clock key must be nonempty",
		}}
	}
	if prev, found, err := n.eng.store.GetNodeValue(n.rs.run.RunID, n.nodeAttemptID, key); err == nil && found {
		var ts string
		if uerr := json.Unmarshal(prev.ValueJSON, &ts); uerr == nil {
			if t, perr := time.Parse(time.RFC3339Nano, ts); perr == nil {
				return t, nil
			}
		}
	}
	t := n.eng.clock.Now().UTC()
	ts := canon.FormatTimestamp(t)
	valJSON, _ := json.Marshal(ts)
	valDigest := canon.DigestBytes(valJSON)

	n.rs.mu.Lock()
	seq, cause := n.nextSeqLocked()
	evID := n.eng.uuids.NewUUIDv7()
	ev := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       evID,
		RunID:         n.rs.run.RunID,
		Sequence:      seq,
		OccurredAt:    ts,
		Type:          "node.value_recorded",
		Subject:       store.EventSubject{Kind: "node", ID: n.nodeRec.NodeID},
		Execution: store.EventExecution{
			GraphID:         n.graphRec.GraphID,
			NodeID:          n.nodeRec.NodeID,
			GraphInstanceID: n.graphInstanceID,
			NodeAttemptID:   n.nodeAttemptID,
			Attempt:         n.rs.run.AttemptNumber,
		},
		Data:             map[string]any{"key": key, "kind": "clock", "value_digest": valDigest},
		CausationEventID: cause,
		CorrelationID:    n.rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	n.recordEventLocked(evID)
	err := n.eng.store.RecordNodeValue(store.RecordedNodeValue{
		RunID:         n.rs.run.RunID,
		NodeAttemptID: n.nodeAttemptID,
		Key:           key,
		Kind:          "clock",
		ValueJSON:     valJSON,
		ValueDigest:   valDigest,
	}, n.rs.ownerEpoch, ev)
	n.rs.mu.Unlock()

	if err != nil {
		return time.Time{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind: "dependency", Code: "NODE_VALUE_PERSIST_FAILED", Message: err.Error(),
		}}
	}
	return t, nil
}

// RandomUint64 records and replays deterministic random numbers (WF-STATE-004, WF-AUTHOR-013).
func (n *nodeCtx) RandomUint64(key string, upperExclusive uint64) (uint64, error) {
	if !n.allowClockRand {
		return 0, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind: "authorization", Code: "RANDOM_FORBIDDEN", Message: "randomness is forbidden in pure control handlers",
		}}
	}
	if key == "" || upperExclusive == 0 {
		return 0, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind: "validation", Code: "INVALID_RANDOM_ARGS", Message: "key must be nonempty and upperExclusive > 0",
		}}
	}
	if prev, found, err := n.eng.store.GetNodeValue(n.rs.run.RunID, n.nodeAttemptID, key); err == nil && found {
		var v uint64
		if uerr := json.Unmarshal(prev.ValueJSON, &v); uerr == nil {
			return v, nil
		}
	}
	n.rs.mu.Lock()
	v := n.rs.prng.Uint64N(upperExclusive)
	nowStr := canon.FormatTimestamp(n.eng.clock.Now().UTC())
	valJSON, _ := json.Marshal(v)
	valDigest := canon.DigestBytes(valJSON)
	seq, cause := n.nextSeqLocked()
	evID := n.eng.uuids.NewUUIDv7()
	ev := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       evID,
		RunID:         n.rs.run.RunID,
		Sequence:      seq,
		OccurredAt:    nowStr,
		Type:          "node.value_recorded",
		Subject:       store.EventSubject{Kind: "node", ID: n.nodeRec.NodeID},
		Execution: store.EventExecution{
			GraphID:         n.graphRec.GraphID,
			NodeID:          n.nodeRec.NodeID,
			GraphInstanceID: n.graphInstanceID,
			NodeAttemptID:   n.nodeAttemptID,
			Attempt:         n.rs.run.AttemptNumber,
		},
		Data:             map[string]any{"key": key, "kind": "random", "value_digest": valDigest},
		CausationEventID: cause,
		CorrelationID:    n.rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	n.recordEventLocked(evID)
	err := n.eng.store.RecordNodeValue(store.RecordedNodeValue{
		RunID:         n.rs.run.RunID,
		NodeAttemptID: n.nodeAttemptID,
		Key:           key,
		Kind:          "random",
		ValueJSON:     valJSON,
		ValueDigest:   valDigest,
	}, n.rs.ownerEpoch, ev)
	n.rs.mu.Unlock()

	if err != nil {
		return 0, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind: "dependency", Code: "NODE_VALUE_PERSIST_FAILED", Message: err.Error(),
		}}
	}
	return v, nil
}

// CommitArtifactBytes commits a run-owned artifact and appends artifact.committed (WF-ARTIFACT-001..006, WF-PERSIST-037..039).
func (n *nodeCtx) CommitArtifactBytes(logicalRole, mediaType, sensitivity string, data []byte) (cap.ArtifactRefData, *cap.FailureData) {
	// If JSON, canonicalize first per WF-AUTHOR-063.
	if mediaType == "application/json" {
		_, cBytes, err := canon.DigestRawJSON(data)
		if err != nil {
			return cap.ArtifactRefData{}, &cap.FailureData{
				Kind: "validation", Code: "ARTIFACT_INVALID_JSON", Message: err.Error(),
			}
		}
		data = cBytes
	}
	digest := canon.DigestBytes(data)
	nowStr := canon.FormatTimestamp(n.eng.clock.Now().UTC())
	artID := n.eng.uuids.NewUUIDv7()

	n.rs.mu.Lock()
	opIDs := append([]string(nil), n.rs.opIDsByRun...)
	if opIDs == nil {
		opIDs = []string{}
	}
	inputArtIDs := append([]string(nil), n.readArtifactIDs...)
	if inputArtIDs == nil {
		inputArtIDs = []string{}
	}
	meta := cap.ArtifactRefData{
		SchemaVersion:             wayfoundry.SpecVersion,
		ArtifactID:                artID,
		Version:                   1,
		MediaType:                 mediaType,
		SizeBytes:                 int64(len(data)),
		Digest:                    digest,
		LogicalRole:               logicalRole,
		SensitivityClassification: sensitivity,
		CreatedAt:                 nowStr,
		CreatedBy: cap.ArtifactCreatedBy{
			RunID:   n.rs.run.RunID,
			GraphID: n.graphRec.GraphID,
			NodeID:  n.nodeRec.NodeID,
		},
		AccessScope: []string{"run:" + n.rs.run.RunID},
		Provenance: cap.ArtifactProvenance{
			OperationIDs:     opIDs,
			InputArtifactIDs: inputArtIDs,
		},
	}
	seq, cause := n.nextSeqLocked()
	evID := n.eng.uuids.NewUUIDv7()
	ev := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       evID,
		RunID:         n.rs.run.RunID,
		Sequence:      seq,
		OccurredAt:    nowStr,
		Type:          "artifact.committed",
		Subject:       store.EventSubject{Kind: "artifact", ID: artID},
		Execution: store.EventExecution{
			GraphID:         n.graphRec.GraphID,
			NodeID:          n.nodeRec.NodeID,
			GraphInstanceID: n.graphInstanceID,
			NodeAttemptID:   n.nodeAttemptID,
			Attempt:         n.rs.run.AttemptNumber,
		},
		Data: map[string]any{
			"artifact_id": artID,
			"version":     int64(1),
			"digest":      digest,
		},
		CausationEventID: cause,
		CorrelationID:    n.rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: sensitivity, RedactedFields: []string{}},
	}
	n.recordEventLocked(evID)
	if err := n.eng.triggerFault("before_artifact_commit"); err != nil {
		n.rs.mu.Unlock()
		return cap.ArtifactRefData{}, &cap.FailureData{Kind: "dependency", Code: "FAULT_INJECTED", Message: err.Error()}
	}
	committed, err := n.eng.store.CommitArtifact(meta, data, n.rs.ownerEpoch, ev)
	n.rs.mu.Unlock()
	if err != nil {
		return cap.ArtifactRefData{}, &cap.FailureData{Kind: "dependency", Code: "ARTIFACT_COMMIT_FAILED", Message: err.Error()}
	}
	return committed, nil
}

// ReadArtifactBytes verifies digest and byte size on read; mismatch is dependency failure (WF-ARTIFACT-004).
func (n *nodeCtx) ReadArtifactBytes(ref cap.ArtifactRefData, maxBytes uint64) ([]byte, *cap.FailureData) {
	data, _, err := n.eng.store.ReadArtifact(ref.ArtifactID, ref.Version, ref.Digest, maxBytes)
	if err != nil {
		kind := "dependency"
		code := "ARTIFACT_READ_FAILED"
		if errors.Is(err, store.ErrNotFound) {
			kind = "not_found"
			code = "ARTIFACT_NOT_FOUND"
		} else if errors.Is(err, store.ErrArtifactCorrupt) {
			code = "ARTIFACT_DIGEST_MISMATCH"
		}
		return nil, &cap.FailureData{Kind: kind, Code: code, Message: err.Error()}
	}
	if ref.ArtifactID != "" {
		if n.readArtifactSeen == nil {
			n.readArtifactSeen = make(map[string]bool)
		}
		if !n.readArtifactSeen[ref.ArtifactID] {
			n.readArtifactSeen[ref.ArtifactID] = true
			n.readArtifactIDs = append(n.readArtifactIDs, ref.ArtifactID)
		}
	}
	return data, nil
}

// toolCtx implements tool.Context and tool.PreviewContext.
type toolCtx struct {
	ctx      context.Context
	opID     string
	attempt  uint32
	effects  []tool.Effect
	scopes   []string
	idemKey  string
	hasIdem  bool
	adapter  any
	deadline time.Time
}

func (t *toolCtx) Deadline() (time.Time, bool) {
	if !t.deadline.IsZero() {
		return t.deadline, true
	}
	return t.ctx.Deadline()
}
func (t *toolCtx) Done() <-chan struct{}                              { return t.ctx.Done() }
func (t *toolCtx) Err() error                                         { return t.ctx.Err() }
func (t *toolCtx) Cancellation() context.Context                      { return t.ctx }
func (t *toolCtx) OperationID() string                                { return t.opID }
func (t *toolCtx) Attempt() uint32                                    { return t.attempt }
func (t *toolCtx) Effects() []tool.Effect                             { return append([]tool.Effect(nil), t.effects...) }
func (t *toolCtx) Scopes() []string                                   { return append([]string(nil), t.scopes...) }
func (t *toolCtx) IdempotencyKey() (string, bool)                     { return t.idemKey, t.hasIdem }
func (t *toolCtx) ToolContextRuntime(cap.Seal) cap.ToolContextRuntime { return t }
func (t *toolCtx) AdapterInstance() any                               { return t.adapter }

type previewCtx struct {
	ctx      context.Context
	opID     string
	effects  []tool.Effect
	scopes   []string
	deadline time.Time
}

func (p *previewCtx) Deadline() (time.Time, bool) {
	if !p.deadline.IsZero() {
		return p.deadline, true
	}
	return p.ctx.Deadline()
}
func (p *previewCtx) Done() <-chan struct{}       { return p.ctx.Done() }
func (p *previewCtx) Err() error                  { return p.ctx.Err() }
func (p *previewCtx) OperationID() string         { return p.opID }
func (p *previewCtx) Effects() []tool.Effect      { return append([]tool.Effect(nil), p.effects...) }
func (p *previewCtx) Scopes() []string            { return append([]string(nil), p.scopes...) }
func (p *previewCtx) PreviewContextSeal(cap.Seal) {}

// InvokeTool executes the full durable external-effect protocol (WF-TOOL-001..013, WF-EFFECT-001..018, WF-APPROVAL-001..013).
func (n *nodeCtx) InvokeTool(toolID string, inputJSON []byte) cap.ToolOutcomeData {
	// 1. Fail closed if tool not declared in graph's flow.Uses / manifest (WF-TOOL-007)
	declared := false
	for _, tid := range n.graphRec.DeclaredTools {
		if tid == toolID {
			declared = true
			break
		}
	}
	if !declared {
		return cap.ToolOutcomeData{
			Status:  "failed",
			Failure: &cap.FailureData{Kind: "authorization", Code: "TOOL_UNDECLARED", Message: fmt.Sprintf("tool %s not declared in flow.Uses", toolID)},
		}
	}
	toolRec, ok := n.eng.manifest.FindTool(toolID)
	if !ok {
		return cap.ToolOutcomeData{
			Status:  "failed",
			Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "TOOL_NOT_IN_MANIFEST", Message: "tool missing from manifest"},
		}
	}
	bound, ok := n.eng.registry.Tools[toolID]
	if !ok {
		return cap.ToolOutcomeData{
			Status:  "failed",
			Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "TOOL_NOT_BOUND", Message: "tool missing from registry"},
		}
	}

	// 2. Validate tool input contract strictly (WF-CONTRACT-006)
	argsDigest, canonIn, err := canon.DigestRawJSON(inputJSON)
	if err != nil {
		return cap.ToolOutcomeData{
			Status:  "failed",
			Failure: &cap.FailureData{Kind: "validation", Code: "TOOL_INPUT_INVALID", Message: err.Error()},
		}
	}
	if err := n.eng.validateContract(toolRec.InputSchema, canonIn); err != nil {
		return cap.ToolOutcomeData{
			Status:  "failed",
			Failure: &cap.FailureData{Kind: "validation", Code: "TOOL_INPUT_SCHEMA_FAILED", Message: err.Error()},
		}
	}

	// 3. Expand & normalize resource scopes (WF-AUTHOR-035)
	var inputObj map[string]any
	_ = json.Unmarshal(canonIn, &inputObj)
	scopes := make([]string, 0, len(toolRec.ResourceScopes))
	for _, tmpl := range toolRec.ResourceScopes {
		exp, err := canon.ExpandScopeTemplate(tmpl, inputObj)
		if err != nil {
			return cap.ToolOutcomeData{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "validation", Code: "SCOPE_EXPANSION_FAILED", Message: err.Error()},
			}
		}
		scopes = append(scopes, exp)
	}
	sort.Strings(scopes)

	// 4. Prove pairwise disjointness when inside a concurrent Parallel/Collection region (WF-DSL-011)
	if n.scopeGuard != nil {
		if err := n.scopeGuard.claim(n.branchOrd, toolRec.Effects, scopes); err != nil {
			return cap.ToolOutcomeData{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "conflict", Code: "CONCURRENT_SCOPE_OVERLAP", Message: err.Error()},
			}
		}
	}

	// Check if an existing durable operation already exists for this (node, toolID, argsDigest) —
	// e.g., resuming after approval or L2 crash recovery/reconciliation! (WF-RECOVERY-005, WF-APPROVAL-011)
	existingOps, _ := n.eng.store.ListOperations(n.rs.run.RunID)
	var existingOp *store.OperationRecord
	for i := range existingOps {
		op := existingOps[i]
		if op.NodeAttemptID == n.nodeAttemptID && op.ToolID == toolID && op.ArgumentsDigest == argsDigest {
			existingOp = &op
			break
		}
	}
	if existingOp == nil {
		// Fail closed if an already-approved operation for this exact attempt & tool had different arguments!
		for i := range existingOps {
			op := existingOps[i]
			sameAttemptOrL1 := op.NodeAttemptID == n.nodeAttemptID ||
				(n.rs.run.Durability == "L1" && op.GraphID == n.graphRec.GraphID && op.NodeID == n.nodeRec.NodeID)
			if sameAttemptOrL1 && op.ToolID == toolID && op.Status == "waiting_approval" && op.ApprovalID != nil && op.ArgumentsDigest != argsDigest {
				if apRec, aerr := n.eng.store.GetApproval(*op.ApprovalID); aerr == nil && apRec.Status == "approved" {
					return cap.ToolOutcomeData{
						Status: "failed",
						Failure: &cap.FailureData{
							Kind:    "approval_required",
							Code:    "APPROVAL_BINDING_MISMATCH",
							Message: "tool arguments changed after approval; binding_digest mismatch",
						},
					}
				}
			}
		}
		for i := range existingOps {
			op := existingOps[i]
			if op.GraphID == n.graphRec.GraphID && op.NodeID == n.nodeRec.NodeID && op.ToolID == toolID && op.ArgumentsDigest == argsDigest &&
				(op.Status == "completed" || op.Status == "unknown" || op.Status == "waiting_approval" || op.Status == "ready" || op.Status == "reconciling") {
				existingOp = &op
				break
			}
		}
	}

	// If already completed in a previous run/recovery, reuse known outcome without re-invoking adapter (WF-RECOVERY-005)!
	if existingOp != nil && existingOp.Status == "completed" {
		return cap.ToolOutcomeData{
			Status:     existingOp.OutcomeStatus,
			OutputJSON: existingOp.OutcomeOutputJSON,
			Failure:    existingOp.Failure,
		}
	}
	if existingOp != nil && existingOp.Status == "unknown" {
		return cap.ToolOutcomeData{
			Status:  "unknown",
			Failure: existingOp.Failure,
		}
	}

	// Prepare or reuse OperationRecord
	var op store.OperationRecord
	isPure := len(toolRec.Effects) == 1 && toolRec.Effects[0] == "pure"
	nowStr := canon.FormatTimestamp(n.eng.clock.Now().UTC())

	if existingOp != nil {
		op = *existingOp
	} else {
		// Initial authorization check MUST precede effect.intent_recorded (WF-EVENT-016, WF-SECURITY-001..003)
		authz := n.eng.cfg.Authorize(n.rs.run.Principal, n.graphRec.GraphID, toolID, toolRec.Effects, scopes, "invoke")
		opID := n.eng.uuids.NewUUIDv7()
		var authzFail *cap.FailureData
		var matchedRule any
		decisionStr := "allowed"
		if authz.Allowed {
			matchedRule = authz.MatchedRuleID
		} else {
			decisionStr = "denied"
			matchedRule = nil
			authzFail = &cap.FailureData{
				Kind:    "authorization",
				Code:    "TOOL_AUTHORIZATION_DENIED",
				Message: authz.Reason,
			}
		}

		// Compute idempotency key before acquiring run sequence lock (WF-EFFECT-006)
		var idemKey, idemDigest string
		if authz.Allowed && bound.Spec.IdempotencyFn != nil {
			k, err := bound.Spec.IdempotencyFn(canonIn)
			if err != nil {
				return cap.ToolOutcomeData{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "validation", Code: "IDEMPOTENCY_KEY_FAILED", Message: err.Error()},
				}
			}
			idemKey = k
			idemDigest = canon.DigestBytes([]byte(k))
		}

		n.rs.mu.Lock()
		seq, cause := n.nextSeqLocked()
		authzEvID := n.eng.uuids.NewUUIDv7()
		authzEv := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       authzEvID,
			RunID:         n.rs.run.RunID,
			Sequence:      seq,
			OccurredAt:    nowStr,
			Type:          "tool.authorization_decided",
			Subject:       store.EventSubject{Kind: "tool", ID: toolID},
			Execution: store.EventExecution{
				GraphID:         n.graphRec.GraphID,
				NodeID:          n.nodeRec.NodeID,
				ToolID:          toolID,
				GraphInstanceID: n.graphInstanceID,
				NodeAttemptID:   n.nodeAttemptID,
				OperationID:     opID,
				Attempt:         n.rs.run.AttemptNumber,
			},
			Data: map[string]any{
				"decision":        decisionStr,
				"policy_digest":   authz.PolicyDigest,
				"matched_rule_id": matchedRule,
				"principal":       n.rs.run.Principal,
				"action":          "invoke",
				"environment":     n.eng.cfg.Environment,
				"effects":         toolRec.Effects,
				"resource_scopes": scopes,
				"approval_id":     nil,
				"reason":          authz.Reason,
				"failure":         authzFail,
			},
			CausationEventID: cause,
			CorrelationID:    n.rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		n.recordEventLocked(authzEvID)
		runSnap := n.rs.run

		if !authz.Allowed {
			_ = n.eng.store.UpdateRunAndAppendEvents(runSnap, n.rs.ownerEpoch, []store.EventEnvelope{authzEv}, nil)
			n.rs.mu.Unlock()
			return cap.ToolOutcomeData{Status: "failed", Failure: authzFail}
		}

		op = store.OperationRecord{
			OperationID:       opID,
			RunID:             n.rs.run.RunID,
			GraphInstanceID:   n.graphInstanceID,
			NodeAttemptID:     n.nodeAttemptID,
			GraphID:           n.graphRec.GraphID,
			NodeID:            n.nodeRec.NodeID,
			ToolID:            toolID,
			ArgumentsJSON:     canonIn,
			ArgumentsDigest:   argsDigest,
			Effects:           toolRec.Effects,
			Scopes:            scopes,
			RetryPolicy:       toolRec.RetryPolicy,
			IdempotencyKey:    idemKey,
			IdempotencyDigest: idemDigest,
			Status:            "intent_recorded",
		}

		// Record effect.intent_recorded for non-pure tools (WF-TOOL-011, WF-EVENT-016)
		eventsToPersist := []store.EventEnvelope{authzEv}
		if !isPure {
			seq2, cause2 := n.nextSeqLocked()
			intentEvID := n.eng.uuids.NewUUIDv7()
			intentEv := store.EventEnvelope{
				SchemaVersion: wayfoundry.SpecVersion,
				EventID:       intentEvID,
				RunID:         n.rs.run.RunID,
				Sequence:      seq2,
				OccurredAt:    nowStr,
				Type:          "effect.intent_recorded",
				Subject:       store.EventSubject{Kind: "effect", ID: opID},
				Execution: store.EventExecution{
					GraphID:         n.graphRec.GraphID,
					NodeID:          n.nodeRec.NodeID,
					ToolID:          toolID,
					GraphInstanceID: n.graphInstanceID,
					NodeAttemptID:   n.nodeAttemptID,
					OperationID:     opID,
					Attempt:         n.rs.run.AttemptNumber,
				},
				Data: map[string]any{
					"arguments_digest": argsDigest,
					"approval_id":      nil,
				},
				CausationEventID: cause2,
				CorrelationID:    n.rs.run.CorrelationID,
				Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
			}
			n.recordEventLocked(intentEvID)
			n.rs.opIDsByRun = append(n.rs.opIDsByRun, opID)
			runSnap = n.rs.run
			eventsToPersist = append(eventsToPersist, intentEv)
		}

		if err := n.eng.triggerFault("before_effect_intent"); err != nil {
			n.rs.mu.Unlock()
			return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "dependency", Code: "FAULT_INJECTED", Message: err.Error()}}
		}
		err := n.eng.store.UpsertOperation(op, n.rs.ownerEpoch, eventsToPersist, &runSnap, nil)
		n.rs.mu.Unlock()
		if err != nil {
			return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "dependency", Code: "EFFECT_INTENT_PERSIST_FAILED", Message: err.Error()}}
		}
	}

	// 5. Approval check (WF-TOOL-009, WF-APPROVAL-001..012)
	appReq := n.eng.cfg.EvaluateApproval(n.rs.run.Principal, n.graphRec.GraphID, toolID, toolRec.Effects, scopes)
	var approvalUsed bool
	var waiverRuleID string
	if appReq.Waived && appReq.MatchedRuleID != "" {
		waiverRuleID = appReq.MatchedRuleID
		op.WaiverRuleID = waiverRuleID
	}
	if appReq.Required {
		if op.ApprovalID != nil {
			apRec, err := n.eng.store.GetApproval(*op.ApprovalID)
			if err != nil {
				return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "dependency", Code: "APPROVAL_LOAD_FAILED", Message: err.Error()}}
			}
			switch apRec.Status {
			case "pending":
				// Still waiting on approval; check expiry
				expTime, _ := time.Parse(time.RFC3339Nano, apRec.ExpiresAt)
				if !expTime.IsZero() && n.eng.clock.Now().UTC().After(expTime) {
					_, _ = n.eng.expireApproval(apRec, n.eng.clock.Now().UTC())
					return cap.ToolOutcomeData{
						Status:  "failed",
						Failure: &cap.FailureData{Kind: "approval_required", Code: "APPROVAL_EXPIRED", Message: "approval request expired"},
					}
				}
				n.pausedApproval = &errApprovalPaused{ApprovalID: apRec.ApprovalID, OperationID: op.OperationID}
				return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "approval_required", Code: "WAITING_APPROVAL", Message: "waiting for approval"}}
			case "rejected", "expired", "cancelled":
				return cap.ToolOutcomeData{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "approval_required", Code: "APPROVAL_" + toUpperStatus(apRec.Status), Message: fmt.Sprintf("approval was %s", apRec.Status)},
				}
			case "approved":
				// WF-APPROVAL-009 & WF-EVENT-016: verify expiry, full binding_digest, and re-run fresh authorization before effect.started!
				expTime, _ := time.Parse(time.RFC3339Nano, apRec.ExpiresAt)
				if !expTime.IsZero() && n.eng.clock.Now().UTC().After(expTime) {
					return cap.ToolOutcomeData{
						Status:  "failed",
						Failure: &cap.FailureData{Kind: "approval_required", Code: "APPROVAL_EXPIRED", Message: "approval expired before effect start"},
					}
				}
				_, curPreviewDigest, prevFail := computeToolPreview(n.ctx, op.OperationID, n.rs.deadline, bound.Spec.PreviewFn, toolRec, toolID, scopes, canonIn, argsDigest)
				if prevFail != nil {
					return cap.ToolOutcomeData{Status: "failed", Failure: prevFail}
				}
				curDefDigest := n.eng.graphDefDigest(n.graphRec.GraphID)
				curToolDefDigest := n.eng.manifest.ToolDefinitionDigest(toolID)
				expectedBinding := computeToolApprovalBindingDigest(
					curDefDigest, curToolDefDigest, op.OperationID, toolID, argsDigest,
					toolRec.Effects, scopes, curPreviewDigest, n.eng.cfg.Environment, apRec.ExpiresAt,
				)
				if expectedBinding != apRec.BindingDigest ||
					apRec.Proposal.ArgumentsDigest != argsDigest ||
					(apRec.Proposal.ToolDefinitionDigest != "" && apRec.Proposal.ToolDefinitionDigest != curToolDefDigest) {
					return cap.ToolOutcomeData{
						Status: "failed",
						Failure: &cap.FailureData{
							Kind:    "approval_required",
							Code:    "APPROVAL_BINDING_MISMATCH",
							Message: "approved action no longer matches current arguments, scopes, effects, preview, or definition digest",
						},
					}
				}
				freshAuthz := n.eng.cfg.Authorize(n.rs.run.Principal, n.graphRec.GraphID, toolID, toolRec.Effects, scopes, "invoke")
				nowStr2 := canon.FormatTimestamp(n.eng.clock.Now().UTC())
				var failPtr *cap.FailureData
				var matched any = freshAuthz.MatchedRuleID
				decStr := "allowed"
				if !freshAuthz.Allowed {
					decStr = "denied"
					matched = nil
					failPtr = &cap.FailureData{Kind: "authorization", Code: "FRESH_AUTHORIZATION_DENIED", Message: freshAuthz.Reason}
				}
				n.rs.mu.Lock()
				seq, cause := n.nextSeqLocked()
				evID := n.eng.uuids.NewUUIDv7()
				ev := store.EventEnvelope{
					SchemaVersion: wayfoundry.SpecVersion,
					EventID:       evID,
					RunID:         n.rs.run.RunID,
					Sequence:      seq,
					OccurredAt:    nowStr2,
					Type:          "tool.authorization_decided",
					Subject:       store.EventSubject{Kind: "tool", ID: toolID},
					Execution: store.EventExecution{
						GraphID:         n.graphRec.GraphID,
						NodeID:          n.nodeRec.NodeID,
						ToolID:          toolID,
						GraphInstanceID: n.graphInstanceID,
						NodeAttemptID:   n.nodeAttemptID,
						OperationID:     op.OperationID,
						Attempt:         n.rs.run.AttemptNumber,
					},
					Data: map[string]any{
						"decision":        decStr,
						"policy_digest":   freshAuthz.PolicyDigest,
						"matched_rule_id": matched,
						"principal":       n.rs.run.Principal,
						"action":          "invoke",
						"environment":     n.eng.cfg.Environment,
						"effects":         toolRec.Effects,
						"resource_scopes": scopes,
						"approval_id":     apRec.ApprovalID,
						"reason":          freshAuthz.Reason,
						"failure":         failPtr,
					},
					CausationEventID: cause,
					CorrelationID:    n.rs.run.CorrelationID,
					Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
				}
				n.recordEventLocked(evID)
				runSnap := n.rs.run
				_ = n.eng.store.UpdateRunAndAppendEvents(runSnap, n.rs.ownerEpoch, []store.EventEnvelope{ev}, nil)
				n.rs.mu.Unlock()
				if !freshAuthz.Allowed {
					return cap.ToolOutcomeData{Status: "failed", Failure: failPtr}
				}
				approvalUsed = true
			}
		} else {
			// Create approval request + preview, pause run in waiting_approval (WF-APPROVAL-001..011)
			prevCtx, prevDL, prevCancel := n.toolAttemptContext(toolID)
			previewObj, previewDigest, prevFail := computeToolPreview(prevCtx, op.OperationID, prevDL, bound.Spec.PreviewFn, toolRec, toolID, scopes, canonIn, argsDigest)
			prevCancel()
			if prevFail != nil {
				return cap.ToolOutcomeData{Status: "failed", Failure: prevFail}
			}

			nowT := n.eng.clock.Now().UTC()
			reqAt := canon.FormatTimestamp(nowT)
			expAt := canon.FormatTimestamp(nowT.Add(appReq.Validity))
			defDigest := n.eng.graphDefDigest(n.graphRec.GraphID)
			toolDefDigest := n.eng.manifest.ToolDefinitionDigest(toolID)
			// WF-APPROVAL-001 binding_digest (includes definition_digest and tool_definition_digest)
			bindingDigest := computeToolApprovalBindingDigest(
				defDigest, toolDefDigest, op.OperationID, toolID, argsDigest,
				toolRec.Effects, scopes, previewDigest, n.eng.cfg.Environment, expAt,
			)

			apID := n.eng.uuids.NewUUIDv7()
			n.rs.mu.Lock()
			seq, cause := n.nextSeqLocked()
			apEvID := n.eng.uuids.NewUUIDv7()
			apEv := store.EventEnvelope{
				SchemaVersion: wayfoundry.SpecVersion,
				EventID:       apEvID,
				RunID:         n.rs.run.RunID,
				Sequence:      seq,
				OccurredAt:    reqAt,
				Type:          "approval.requested",
				Subject:       store.EventSubject{Kind: "approval", ID: apID},
				Execution: store.EventExecution{
					GraphID:         n.graphRec.GraphID,
					NodeID:          n.nodeRec.NodeID,
					ToolID:          toolID,
					GraphInstanceID: n.graphInstanceID,
					NodeAttemptID:   n.nodeAttemptID,
					OperationID:     op.OperationID,
					Attempt:         n.rs.run.AttemptNumber,
				},
				Data: map[string]any{
					"status":               "pending",
					"binding_digest":       bindingDigest,
					"arguments_digest":     argsDigest,
					"preview_digest":       previewDigest,
					"policy_digest":        n.eng.cfg.PolicyDigest,
					"matched_rule_id":      appReq.MatchedRuleID,
					"expires_at":           expAt,
					"requesting_principal": n.rs.run.Principal,
				},
				CausationEventID: cause,
				CorrelationID:    n.rs.run.CorrelationID,
				Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
			}
			n.recordEventLocked(apEvID)
			n.rs.pendingApps[apID] = true
			prevStatus := n.rs.run.Status
			n.rs.run.Status = "waiting_approval"
			approvalEvs := []store.EventEnvelope{apEv}
			if prevStatus != "waiting_approval" {
				seq2, cause2 := n.nextSeqLocked()
				scEvID := n.eng.uuids.NewUUIDv7()
				scEv := store.EventEnvelope{
					SchemaVersion:    wayfoundry.SpecVersion,
					EventID:          scEvID,
					RunID:            n.rs.run.RunID,
					Sequence:         seq2,
					OccurredAt:       reqAt,
					Type:             "run.status_changed",
					Subject:          store.EventSubject{Kind: "run", ID: n.rs.run.RunID},
					Execution:        store.EventExecution{GraphID: n.rs.run.GraphID, Attempt: n.rs.run.AttemptNumber},
					Data:             map[string]any{"from": prevStatus, "to": "waiting_approval", "attempt_id": n.rs.run.AttemptID},
					CausationEventID: cause2,
					CorrelationID:    n.rs.run.CorrelationID,
					Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
				}
				n.recordEventLocked(scEvID)
				approvalEvs = append(approvalEvs, scEv)
			}
			if na, ok := n.rs.nodeAttempts[n.nodeAttemptID]; ok {
				na.Status = "waiting_approval"
				n.rs.nodeAttempts[n.nodeAttemptID] = na
			}
			n.rs.graphStatuses[n.graphInstanceID] = "waiting_approval"
			runSnap := n.rs.run

			op.ApprovalID = &apID
			op.Status = "waiting_approval"
			apRec := store.ApprovalRecord{
				SchemaVersion:       wayfoundry.SpecVersion,
				ApprovalID:          apID,
				RunID:               n.rs.run.RunID,
				RequestEventID:      apEvID,
				RequestedAt:         reqAt,
				ExpiresAt:           expAt,
				Environment:         n.eng.cfg.Environment,
				RequestingPrincipal: n.rs.run.Principal,
				RequestedBy:         store.ApprovalRequester{GraphID: n.graphRec.GraphID, NodeID: n.nodeRec.NodeID},
				DefinitionDigest:    n.eng.manifest.DefinitionDigest,
				BuildID:             n.eng.manifest.BuildID,
				ConfigurationDigest: n.eng.cfg.ConfigurationDigest,
				PolicyDigest:        n.eng.cfg.PolicyDigest,
				MatchedRuleID:       appReq.MatchedRuleID,
				Proposal: store.ApprovalProposal{
					OperationID:          op.OperationID,
					ToolID:               toolID,
					ToolDefinitionDigest: toolDefDigest,
					Effects:              toolRec.Effects,
					ResourceScopes:       scopes,
					Arguments:            inputObj,
					ArgumentsDigest:      argsDigest,
					Preview:              previewObj,
					PreviewDigest:        previewDigest,
					Summary:              fmt.Sprintf("Approve %s (%v) on %v", toolID, toolRec.Effects, scopes),
				},
				BindingDigest: bindingDigest,
				Status:        "pending",
				NodeAttemptID: n.nodeAttemptID,
			}

			_ = n.eng.store.UpsertOperation(op, n.rs.ownerEpoch, nil, nil, nil)
			createErr := n.eng.store.CreateApproval(apRec, n.rs.ownerEpoch, approvalEvs, &runSnap, nil)
			n.rs.mu.Unlock()
			if createErr != nil {
				return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "dependency", Code: "APPROVAL_PERSIST_FAILED", Message: createErr.Error()}}
			}
			// Commit L2 checkpoint before waiting on approval (WF-PERSIST-031)
			_ = n.eng.commitCheckpoint(n.rs)
			n.pausedApproval = &errApprovalPaused{ApprovalID: apID, OperationID: op.OperationID, ApprovalIDs: []string{apID}}
			return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "approval_required", Code: "WAITING_APPROVAL", Message: "waiting for approval"}}
		}
	}

	// 6. Resume pending reconciliation without re-invoking write handler, and enforce idempotency retention.
	if op.Status == "reconciling" && bound.Spec.ReconcileFn != nil {
		recStatus, recOutcome, recFail := n.reconcileInline(&op, bound.Spec.ReconcileFn, bound.Spec, bound.Adapter, toolRec, scopes)
		switch recStatus {
		case "completed":
			out := cap.ToolOutcomeData{Status: "ok"}
			if recOutcome != nil {
				out = *recOutcome
			}
			if out.Status == "ok" || out.Status == "partial" {
				if err := n.eng.validateContract(toolRec.OutputSchema, out.OutputJSON); err != nil {
					out = cap.ToolOutcomeData{
						Status:  "failed",
						Failure: &cap.FailureData{Kind: "validation", Code: "TOOL_OUTPUT_SCHEMA_FAILED", Message: err.Error()},
					}
				}
			}
			return n.persistTerminalToolOutcome(&op, toolID, toolRec, scopes, isPure, out)
		case "absent":
			// Safe to fall through into the execution loop to retry the write.
			op.Status = "ready"
		default:
			if recFail == nil {
				recFail = &cap.FailureData{Kind: "dependency", Code: "RECONCILIATION_UNKNOWN", Message: "reconciliation could not prove outcome", Retryable: false}
			}
			if n.shouldSuspendOnReconcileOutage(toolRec, recFail) {
				return n.suspendForOutage(&op, "reconciling", recFail)
			}
			return n.persistTerminalToolOutcome(&op, toolID, toolRec, scopes, isPure, cap.ToolOutcomeData{Status: "unknown", Failure: recFail})
		}
	}

	// If resuming an already-started idempotency_key operation, verify key retention before replaying.
	if toolRec.RetryPolicy == "idempotency_key" && op.FirstStartedAt != "" && isIdempotencyRetentionExpired(toolRec, bound.Spec, op, n.eng.clock.Now().UTC()) {
		if bound.Spec.ReconcileFn != nil {
			recStatus, recOutcome, recFail := n.reconcileInline(&op, bound.Spec.ReconcileFn, bound.Spec, bound.Adapter, toolRec, scopes)
			if recStatus == "completed" {
				out := cap.ToolOutcomeData{Status: "ok"}
				if recOutcome != nil {
					out = *recOutcome
				}
				return n.persistTerminalToolOutcome(&op, toolID, toolRec, scopes, isPure, out)
			}
			if recStatus != "absent" {
				if recFail == nil {
					recFail = &cap.FailureData{Kind: "dependency", Code: "IDEMPOTENCY_KEY_EXPIRED", Message: "idempotency key retention window expired and reconciliation did not confirm outcome", Retryable: false}
				}
				return n.persistTerminalToolOutcome(&op, toolID, toolRec, scopes, isPure, cap.ToolOutcomeData{Status: "unknown", Failure: recFail})
			}
		} else {
			fail := &cap.FailureData{
				Kind:      "dependency",
				Code:      "IDEMPOTENCY_KEY_EXPIRED",
				Message:   "idempotency key retention window expired; blind replay forbidden",
				Retryable: false,
			}
			return n.persistTerminalToolOutcome(&op, toolID, toolRec, scopes, isPure, cap.ToolOutcomeData{Status: "unknown", Failure: fail})
		}
	}

	// Execute tool attempts with deterministic retry policy & inline reconciliation (WF-LIMIT-004..005, WF-EFFECT-005..017)
	maxRetries := 0
	if !isPure && (toolRec.RetryPolicy == "safe_retry" || toolRec.RetryPolicy == "idempotency_key" || toolRec.RetryPolicy == "reconcile") {
		maxRetries = n.eng.maxToolRetries
		if maxRetries < 0 {
			maxRetries = 0
		}
	}

	for retryIdx := 0; retryIdx <= maxRetries; retryIdx++ {
		// Check budgets before starting tool attempt (WF-LIMIT-002)
		n.rs.mu.Lock()
		if n.eng.clock.Now().UTC().After(n.rs.deadline) {
			n.rs.mu.Unlock()
			return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "run wall-clock budget exhausted"}}
		}
		if n.rs.run.BudgetUsed.ToolCallsUsed >= n.rs.run.Limits.ToolCalls {
			n.rs.mu.Unlock()
			return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "TOOL_CALLS_EXHAUSTED", Message: "tool call budget exhausted"}}
		}
		if retryIdx > 0 {
			if n.rs.run.BudgetUsed.RetriesUsed >= n.rs.run.Limits.Retries {
				n.rs.mu.Unlock()
				return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "RETRIES_EXHAUSTED", Message: "retry budget exhausted"}}
			}
			n.rs.run.BudgetUsed.RetriesUsed++
		}
		n.rs.run.BudgetUsed.ToolCallsUsed++
		op.Attempt++
		op.Status = "started"

		startNow := canon.FormatTimestamp(n.eng.clock.Now().UTC())
		if op.FirstStartedAt == "" {
			op.FirstStartedAt = startNow
		}
		var startEvents []store.EventEnvelope
		if !isPure {
			seq, cause := n.nextSeqLocked()
			evID := n.eng.uuids.NewUUIDv7()
			startData := map[string]any{
				"operation_attempt": int64(op.Attempt),
				"effects":           toolRec.Effects,
				"authorization":     "allowed",
			}
			if approvalUsed {
				startData["approval"] = "approved"
			} else if waiverRuleID != "" {
				startData["approval"] = "waived"
				startData["waiver_rule_id"] = waiverRuleID
				if n.eng.cfg != nil && n.eng.cfg.PolicyDigest != "" {
					startData["policy_digest"] = n.eng.cfg.PolicyDigest
				}
			}
			startEvents = append(startEvents, store.EventEnvelope{
				SchemaVersion: wayfoundry.SpecVersion,
				EventID:       evID,
				RunID:         n.rs.run.RunID,
				Sequence:      seq,
				OccurredAt:    startNow,
				Type:          "effect.started",
				Subject:       store.EventSubject{Kind: "effect", ID: op.OperationID},
				Execution: store.EventExecution{
					GraphID:         n.graphRec.GraphID,
					NodeID:          n.nodeRec.NodeID,
					ToolID:          toolID,
					GraphInstanceID: n.graphInstanceID,
					NodeAttemptID:   n.nodeAttemptID,
					OperationID:     op.OperationID,
					Attempt:         n.rs.run.AttemptNumber,
				},
				Data:             startData,
				CausationEventID: cause,
				CorrelationID:    n.rs.run.CorrelationID,
				Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
			})
			n.recordEventLocked(evID)
		}
		runSnap := n.rs.run

		// Persist started state before calling external adapter (WF-EFFECT-003, WF-PERSIST-031)
		var startErr error
		if !isPure {
			startErr = n.eng.store.UpsertOperation(op, n.rs.ownerEpoch, startEvents, &runSnap, nil)
		}
		n.rs.mu.Unlock()
		if !isPure {
			if startErr != nil {
				return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "dependency", Code: "EFFECT_START_PERSIST_FAILED", Message: startErr.Error()}}
			}
			if err := n.eng.triggerFault("after_effect_started"); err != nil {
				n.crashErr = err
				return cap.ToolOutcomeData{Status: "unknown", Failure: &cap.FailureData{Kind: "dependency", Code: "FAULT_AFTER_START", Message: err.Error()}}
			}
		}

		// Invoke tool Run handler outside any store transaction (WF-EFFECT-004),
		// enforcing per-adapter timeout clamped to the run wall-clock deadline.
		attemptCtx, attemptDL, attemptCancel := n.toolAttemptContext(toolID)
		tctx := &toolCtx{
			ctx:      attemptCtx,
			opID:     op.OperationID,
			attempt:  op.Attempt,
			effects:  toToolEffects(toolRec.Effects),
			scopes:   scopes,
			idemKey:  op.IdempotencyKey,
			hasIdem:  op.IdempotencyKey != "",
			adapter:  bound.Adapter,
			deadline: attemptDL,
		}
		outcome := bound.Spec.RunFn(tctx, canonIn)
		attemptCancel()

		if err := n.eng.triggerFault("after_adapter_before_commit"); err != nil {
			// Crash window after external effect succeeded before local commit (WF-FAULT-004)!
			n.crashErr = err
			return cap.ToolOutcomeData{Status: "unknown", Failure: &cap.FailureData{Kind: "dependency", Code: "CRASH_AFTER_ADAPTER", Message: err.Error()}}
		}

		// Inline StatusUnknown reconciliation or bounded idempotency retry (WF-EFFECT-011..017)
		reconciledAbsent := false
		if outcome.Status == "unknown" {
			switch toolRec.RetryPolicy {
			case "reconcile":
				recStatus, recOutcome, recFail := n.reconcileInline(&op, bound.Spec.ReconcileFn, bound.Spec, bound.Adapter, toolRec, scopes)
				switch recStatus {
				case "completed":
					if recOutcome != nil {
						outcome = *recOutcome
					} else {
						outcome = cap.ToolOutcomeData{Status: "ok"}
					}
				case "absent":
					reconciledAbsent = true
					if recFail != nil {
						outcome = cap.ToolOutcomeData{Status: "failed", Failure: recFail}
					} else if outcome.Failure != nil {
						fCopy := *outcome.Failure
						fCopy.Retryable = true
						outcome = cap.ToolOutcomeData{Status: "failed", Failure: &fCopy}
					} else {
						outcome = cap.ToolOutcomeData{
							Status:  "failed",
							Failure: &cap.FailureData{Kind: "dependency", Code: "RECONCILED_ABSENT", Message: "reconciliation confirmed external effect was not performed", Retryable: true},
						}
					}
				default:
					if recFail != nil {
						outcome = cap.ToolOutcomeData{Status: "unknown", Failure: recFail}
					}
					if n.shouldSuspendOnReconcileOutage(toolRec, outcome.Failure) {
						return n.suspendForOutage(&op, "reconciling", outcome.Failure)
					}
				}
			case "idempotency_key", "safe_retry":
				if toolRec.RetryPolicy == "idempotency_key" && isIdempotencyRetentionExpired(toolRec, bound.Spec, op, n.eng.clock.Now().UTC()) {
					if bound.Spec.ReconcileFn != nil {
						recStatus, recOutcome, recFail := n.reconcileInline(&op, bound.Spec.ReconcileFn, bound.Spec, bound.Adapter, toolRec, scopes)
						if recStatus == "completed" {
							if recOutcome != nil {
								outcome = *recOutcome
							} else {
								outcome = cap.ToolOutcomeData{Status: "ok"}
							}
						} else if recFail != nil {
							outcome = cap.ToolOutcomeData{Status: "unknown", Failure: recFail}
						}
					} else {
						outcome = cap.ToolOutcomeData{
							Status:  "unknown",
							Failure: &cap.FailureData{Kind: "dependency", Code: "IDEMPOTENCY_KEY_EXPIRED", Message: "idempotency key retention window expired; blind replay forbidden", Retryable: false},
						}
					}
				} else if retryIdx < maxRetries && n.hasRetryBudget() {
					// Safe to retry boundedly with the same idempotency_key when retries & deadline permit.
					retryFail := outcome.Failure
					if retryFail == nil {
						retryFail = &cap.FailureData{Kind: "dependency", Code: "EFFECT_STATUS_UNKNOWN_RETRY", Message: "external outcome unknown; retrying with idempotency_key", Retryable: true}
					}
					if err := n.scheduleAndWaitRetry(op.OperationID, toolID, uint32(retryIdx+1), retryFail); err == nil {
						continue
					}
				}
			}
		}

		// Validate tool output contract on ok/partial (WF-CONTRACT-006)
		if outcome.Status == "ok" || outcome.Status == "partial" {
			if err := n.eng.validateContract(toolRec.OutputSchema, outcome.OutputJSON); err != nil {
				outcome = cap.ToolOutcomeData{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "validation", Code: "TOOL_OUTPUT_SCHEMA_FAILED", Message: err.Error()},
				}
			}
		}
		// Redact failure messages before persistence (WF-SECURITY-005)
		if outcome.Failure != nil {
			outcome.Failure.Message, _ = canon.RedactString(outcome.Failure.Message)
		}

		// Decide whether to retry (WF-EFFECT-011..012, WF-LIMIT-002)
		retryEligible := outcome.Status == "failed" &&
			outcome.Failure != nil &&
			(outcome.Failure.Retryable || reconciledAbsent) &&
			retryIdx < maxRetries &&
			toolRec.RetryPolicy != "never_auto_retry"
		canRetry := retryEligible && n.hasRetryBudget()

		if canRetry {
			if sleepErr := n.scheduleAndWaitRetry(op.OperationID, toolID, uint32(retryIdx+1), outcome.Failure); sleepErr != nil {
				if errors.Is(sleepErr, context.DeadlineExceeded) {
					outcome = cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "wall-clock budget exhausted during retry backoff"}}
				} else {
					outcome = cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "cancelled", Code: "RETRY_CANCELLED", Message: "execution cancelled during retry backoff"}}
				}
				return n.persistTerminalToolOutcome(&op, toolID, toolRec, scopes, isPure, outcome)
			}
			continue
		}

		// If outage_policy=suspend and retries exhausted on a recoverable external outage,
		// suspend durably instead of terminating so ResumeRun picks up once the dependency recovers.
		suspendable := n.shouldSuspendOnOutage(toolRec, outcome.Failure)
		if !suspendable && outcome.Status == "unknown" && toolRec.RetryPolicy == "reconcile" {
			suspendable = n.shouldSuspendOnReconcileOutage(toolRec, outcome.Failure)
		}
		if (outcome.Status == "failed" || outcome.Status == "unknown") && suspendable {
			nextOpStatus := "ready"
			if toolRec.RetryPolicy == "reconcile" && outcome.Status == "unknown" {
				nextOpStatus = "reconciling"
			}
			return n.suspendForOutage(&op, nextOpStatus, outcome.Failure)
		}

		// Per WF-LIMIT-002, when run-level limits.retries (> 0) cuts off a retryable failure before MaxToolRetries,
		// surface budget_exhausted (RETRIES_EXHAUSTED) preserving the underlying failure as cause.
		if retryEligible && n.rs.run.Limits.Retries > 0 && !n.hasRetryBudget() {
			causeCopy := *outcome.Failure
			outcome = cap.ToolOutcomeData{
				Status: "failed",
				Failure: &cap.FailureData{
					Kind:      "budget_exhausted",
					Code:      "RETRIES_EXHAUSTED",
					Message:   fmt.Sprintf("run retry budget exhausted (%d/%d) before tool %s could retry", n.rs.run.BudgetUsed.RetriesUsed, n.rs.run.Limits.Retries, toolID),
					Retryable: false,
					Cause:     &causeCopy,
				},
			}
		}

		// Persist terminal operation outcome & ToolOutcomeRecord
		return n.persistTerminalToolOutcome(&op, toolID, toolRec, scopes, isPure, outcome)
	}

	return cap.ToolOutcomeData{Status: "failed", Failure: &cap.FailureData{Kind: "dependency", Code: "TOOL_RETRIES_EXHAUSTED", Message: "tool retries exhausted"}}
}

func (n *nodeCtx) persistTerminalToolOutcome(
	op *store.OperationRecord,
	toolID string,
	toolRec manifest.ToolRecord,
	scopes []string,
	isPure bool,
	outcome cap.ToolOutcomeData,
) cap.ToolOutcomeData {
	outcomeID := n.eng.uuids.NewUUIDv7()
	doneNow := canon.FormatTimestamp(n.eng.clock.Now().UTC())
	op.OutcomeID = outcomeID
	op.OutcomeStatus = outcome.Status
	op.OutcomeOutputJSON = outcome.OutputJSON
	op.Failure = outcome.Failure
	if outcome.Status == "unknown" {
		op.Status = "unknown"
	} else {
		op.Status = "completed"
	}

	var outVal any
	if len(outcome.OutputJSON) > 0 {
		_ = json.Unmarshal(outcome.OutputJSON, &outVal)
	}
	mayAuto := toolRec.RetryPolicy != "never_auto_retry" && outcome.Status != "unknown" && (outcome.Failure != nil && outcome.Failure.Retryable)
	toRec := store.ToolOutcomeRecord{
		SchemaVersion:  wayfoundry.SpecVersion,
		OutcomeID:      outcomeID,
		OperationID:    op.OperationID,
		RunID:          n.rs.run.RunID,
		ToolID:         toolID,
		Status:         outcome.Status,
		Effects:        toolRec.Effects,
		ResourceScopes: scopes,
		ObservedAt:     doneNow,
		Output:         outVal,
		Failure:        outcome.Failure,
		Retry: store.ToolOutcomeRetry{
			Policy:                toolRec.RetryPolicy,
			Attempt:               op.Attempt,
			MayRetryAutomatically: mayAuto,
		},
		ArtifactRefs: outcome.Artifacts,
	}
	_ = n.eng.store.SaveToolOutcome(toRec)

	var doneEvents []store.EventEnvelope
	n.rs.mu.Lock()
	if !isPure {
		seq, cause := n.nextSeqLocked()
		evID := n.eng.uuids.NewUUIDv7()
		doneEvents = append(doneEvents, store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       evID,
			RunID:         n.rs.run.RunID,
			Sequence:      seq,
			OccurredAt:    doneNow,
			Type:          "effect.completed",
			Subject:       store.EventSubject{Kind: "effect", ID: op.OperationID},
			Execution: store.EventExecution{
				GraphID:         n.graphRec.GraphID,
				NodeID:          n.nodeRec.NodeID,
				ToolID:          toolID,
				GraphInstanceID: n.graphInstanceID,
				NodeAttemptID:   n.nodeAttemptID,
				OperationID:     op.OperationID,
				Attempt:         n.rs.run.AttemptNumber,
			},
			Data: map[string]any{
				"operation_attempt": int64(op.Attempt),
				"outcome_id":        outcomeID,
				"status":            outcome.Status,
			},
			CausationEventID: cause,
			CorrelationID:    n.rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		})
		n.recordEventLocked(evID)
	}
	runSnap := n.rs.run
	_ = n.eng.store.UpsertOperation(*op, n.rs.ownerEpoch, doneEvents, &runSnap, nil)
	n.rs.mu.Unlock()
	// WF-PERSIST-031: L2 checkpoints after accepting every external effect's terminal result.
	if !isPure {
		_ = n.eng.commitCheckpoint(n.rs)
	}
	return outcome
}

// InvokeModel executes a structured model call through the wired model.Provider (WF-MODEL-001..010, WF-AUTHOR-052..057).
func (n *nodeCtx) InvokeModel(profileName string, viewJSON []byte, _ []byte) ([]byte, *cap.FailureData) {
	// 1. Verify profile is declared on graph & enabled
	declared := false
	for _, p := range n.graphRec.DeclaredModels {
		if p == profileName {
			declared = true
			break
		}
	}
	if !declared {
		return nil, &cap.FailureData{Kind: "authorization", Code: "MODEL_PROFILE_UNDECLARED", Message: fmt.Sprintf("model profile %q not declared in flow.Models", profileName)}
	}
	if n.eng.cfg.DisabledModelProfiles[profileName] {
		return nil, &cap.FailureData{Kind: "authorization", Code: "MODEL_PROFILE_DISABLED", Message: fmt.Sprintf("model profile %q is disabled in environment", profileName)}
	}
	if n.eng.cfg.Models == nil {
		return nil, &cap.FailureData{Kind: "incompatible_definition", Code: "MODELS_CONFIG_MISSING", Message: "models config missing"}
	}
	prof, ok := n.eng.cfg.Models.Profiles[profileName]
	if !ok {
		return nil, &cap.FailureData{Kind: "not_found", Code: "MODEL_PROFILE_NOT_FOUND", Message: fmt.Sprintf("model profile %q not found", profileName)}
	}
	provider, ok := n.eng.registry.ModelProviders[prof.Provider]
	if !ok || provider == nil {
		return nil, &cap.FailureData{Kind: "incompatible_definition", Code: "MODEL_PROVIDER_UNBOUND", Message: fmt.Sprintf("provider %q unbound", prof.Provider)}
	}

	// 2. Validate view & render prompt template (WF-MODEL-004, WF-FILE-019)
	_, canonView, err := canon.DigestRawJSON(viewJSON)
	if err != nil {
		return nil, &cap.FailureData{Kind: "validation", Code: "MODEL_VIEW_INVALID", Message: err.Error()}
	}
	if err := n.eng.validateContract(n.nodeRec.ModelViewSchema, canonView); err != nil {
		return nil, &cap.FailureData{Kind: "validation", Code: "MODEL_VIEW_SCHEMA_FAILED", Message: err.Error()}
	}
	var viewObj map[string]any
	_ = json.Unmarshal(canonView, &viewObj)

	renderedPrompt := string(canonView)
	promptSourcePath := "inline"
	promptDigest := canon.DigestBytes(canonView)
	if n.nodeRec.PromptSource != nil {
		promptSourcePath = n.nodeRec.PromptSource.Path
		promptDigest = n.nodeRec.PromptSource.Digest
	}
	if tmpl, ok := n.eng.promptTemplates[n.nodeRec.NodeID]; ok && tmpl != nil {
		rp, rerr := tmpl.Render(viewObj)
		if rerr != nil {
			return nil, &cap.FailureData{Kind: "validation", Code: "PROMPT_RENDER_FAILED", Message: rerr.Error()}
		}
		renderedPrompt = rp
		promptDigest = canon.DigestBytes([]byte(rp))
	}

	paramDigest, _ := config.ParameterDigest(prof.Parameters)
	var respSchemaBytes []byte
	respSchemaDigest := canon.DigestBytes([]byte("{}"))
	if sch, ok := n.eng.contractSchemas[n.nodeRec.ModelResponseSchema]; ok && sch != nil {
		respSchemaDigest, respSchemaBytes, _ = canon.DigestJSON(sch)
	}
	viewSchemaDigest := canon.DigestBytes([]byte("{}"))
	if sch, ok := n.eng.contractSchemas[n.nodeRec.ModelViewSchema]; ok && sch != nil {
		viewSchemaDigest, _, _ = canon.DigestJSON(sch)
	}

	modelCallID := n.eng.uuids.NewUUIDv7()
	var reqParams model.Parameters
	if prof.Parameters != nil {
		reqParams = model.Parameters{
			Temperature:     prof.Parameters.Temperature,
			TopP:            prof.Parameters.TopP,
			MaxOutputTokens: prof.Parameters.MaxOutputTokens,
			Seed:            prof.Parameters.Seed,
		}
	}

	// 3. Provider retry loop within budgets (WF-MODEL-006..007)
	for attempt := uint32(1); attempt <= uint32(prof.RetryCeiling)+1; attempt++ {
		n.rs.mu.Lock()
		if n.eng.clock.Now().UTC().After(n.rs.deadline) {
			n.rs.mu.Unlock()
			return nil, &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "wall-clock budget exhausted"}
		}
		if n.rs.run.BudgetUsed.ModelCallsUsed >= n.rs.run.Limits.ModelCalls {
			n.rs.mu.Unlock()
			return nil, &cap.FailureData{Kind: "budget_exhausted", Code: "MODEL_CALLS_EXHAUSTED", Message: "model call budget exhausted"}
		}
		// Pre-call token & cost ceiling checks (WF-MODEL-002)
		if prof.TokenCeiling > 0 {
			if prof.Parameters != nil && prof.Parameters.MaxOutputTokens != nil && *prof.Parameters.MaxOutputTokens > prof.TokenCeiling {
				n.rs.mu.Unlock()
				return nil, &cap.FailureData{Kind: "budget_exhausted", Code: "MODEL_TOKEN_CEILING_EXCEEDED", Message: fmt.Sprintf("model profile %q max_output_tokens (%d) exceeds token_ceiling (%d)", profileName, *prof.Parameters.MaxOutputTokens, prof.TokenCeiling)}
			}
			if n.rs.modelTokensUsed[profileName] >= prof.TokenCeiling {
				n.rs.mu.Unlock()
				return nil, &cap.FailureData{Kind: "budget_exhausted", Code: "MODEL_TOKEN_CEILING_EXCEEDED", Message: fmt.Sprintf("model profile %q token budget exhausted (%d/%d)", profileName, n.rs.modelTokensUsed[profileName], prof.TokenCeiling)}
			}
		}
		if (prof.CostCeilingMicrounits > 0 && n.rs.modelCostUsed[profileName] >= prof.CostCeilingMicrounits) ||
			(prof.CostCeilingMicrounits == 0 && n.rs.modelCostUsed[profileName] > 0) {
			n.rs.mu.Unlock()
			return nil, &cap.FailureData{Kind: "budget_exhausted", Code: "MODEL_COST_CEILING_EXCEEDED", Message: fmt.Sprintf("model profile %q cost budget exhausted (%d/%d microunits)", profileName, n.rs.modelCostUsed[profileName], prof.CostCeilingMicrounits)}
		}
		if attempt > 1 {
			if n.rs.run.BudgetUsed.RetriesUsed >= n.rs.run.Limits.Retries {
				n.rs.mu.Unlock()
				return nil, &cap.FailureData{Kind: "budget_exhausted", Code: "RETRIES_EXHAUSTED", Message: "retry budget exhausted"}
			}
			n.rs.run.BudgetUsed.RetriesUsed++
		}
		n.rs.run.BudgetUsed.ModelCallsUsed++

		startTime := n.eng.clock.Now().UTC()
		seq, cause := n.rs.nextSeqLocked()
		startEvID := n.eng.uuids.NewUUIDv7()
		startEv := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       startEvID,
			RunID:         n.rs.run.RunID,
			Sequence:      seq,
			OccurredAt:    canon.FormatTimestamp(startTime),
			Type:          "model.started",
			Subject:       store.EventSubject{Kind: "model", ID: modelCallID},
			Execution: store.EventExecution{
				GraphID:         n.graphRec.GraphID,
				NodeID:          n.nodeRec.NodeID,
				GraphInstanceID: n.graphInstanceID,
				NodeAttemptID:   n.nodeAttemptID,
				ModelCallID:     modelCallID,
				Attempt:         n.rs.run.AttemptNumber,
			},
			Data: map[string]any{
				"profile":                profileName,
				"provider":               prof.Provider,
				"provider_model":         prof.Model,
				"provider_attempt":       int64(attempt),
				"prompt_source":          promptSourcePath,
				"prompt_digest":          promptDigest,
				"view_contract":          n.nodeRec.ModelViewSchema,
				"view_schema_digest":     viewSchemaDigest,
				"response_contract":      n.nodeRec.ModelResponseSchema,
				"response_schema_digest": respSchemaDigest,
				"parameter_digest":       paramDigest,
			},
			CausationEventID: cause,
			CorrelationID:    n.rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "confidential", RedactedFields: []string{}},
		}
		n.rs.run.LastEventID = startEvID
		runSnap := n.rs.run
		_ = n.eng.store.UpdateRunAndAppendEvents(runSnap, n.rs.ownerEpoch, []store.EventEnvelope{startEv}, nil)
		n.rs.mu.Unlock()

		timeoutMS, _ := config.ParseDuration(prof.Timeout)
		callDur := time.Duration(timeoutMS) * time.Millisecond
		callDeadline := startTime.Add(callDur)
		if callDeadline.After(n.rs.deadline) {
			callDeadline = n.rs.deadline
			callDur = callDeadline.Sub(startTime)
		}
		if callDur < 0 {
			callDur = 0
		}
		callCtx, cancel := context.WithTimeout(n.ctx, callDur)
		resp, pErr := provider.Invoke(callCtx, model.Request{
			ModelCallID:          modelCallID,
			ProviderAttempt:      attempt,
			ProviderKey:          prof.Provider,
			ProviderModel:        prof.Model,
			Prompt:               renderedPrompt,
			ResponseSchema:       respSchemaBytes,
			ResponseSchemaDigest: respSchemaDigest,
			Parameters:           reqParams,
			Deadline:             callDeadline,
		})
		cancel()
		endTime := n.eng.clock.Now().UTC()
		latencyMS := endTime.Sub(startTime).Milliseconds()
		if latencyMS < 0 {
			latencyMS = 0
		}

		var respDigest any
		var provReqID any
		var usage model.Usage
		var failData *cap.FailureData
		statusStr := "succeeded"
		var validRespBytes []byte

		if pErr != nil {
			statusStr = "failed"
			usage = pErr.Usage
			if usage.Source == "" {
				usage = model.UnavailableUsage()
			}
			if pErr.ProviderRequestID != "" {
				provReqID = pErr.ProviderRequestID
			}
			msg, _ := canon.RedactString(pErr.SafeMessage)
			failData = &cap.FailureData{
				Kind:      mapProviderErrorKind(pErr.Kind),
				Code:      "MODEL_PROVIDER_ERROR",
				Message:   msg,
				Retryable: pErr.Retryable,
			}
			if pErr.RetryAfter > 0 {
				failData.Details = map[string]string{
					"retry_after_ms": strconv.FormatInt(pErr.RetryAfter.Milliseconds(), 10),
				}
			}
		} else {
			usage = resp.Usage
			if usage.Source == "" {
				usage = model.UnavailableUsage()
			}
			if resp.ProviderRequestID != "" {
				provReqID = resp.ProviderRequestID
			}
			// Validate response JSON against schema (WF-AUTHOR-055)
			rd, canonResp, verr := canon.DigestRawJSON(resp.StructuredJSON)
			if verr != nil {
				statusStr = "failed"
				failData = &cap.FailureData{Kind: "validation", Code: "MODEL_RESPONSE_INVALID_JSON", Message: verr.Error()}
			} else if serr := n.eng.validateContract(n.nodeRec.ModelResponseSchema, canonResp); serr != nil {
				statusStr = "failed"
				failData = &cap.FailureData{Kind: "validation", Code: "MODEL_RESPONSE_SCHEMA_FAILED", Message: serr.Error()}
			} else {
				respDigest = rd
				validRespBytes = canonResp
			}
		}

		// Emit paired model.completed (WF-MODEL-007, WF-MODEL-008: digest only, never raw response)
		// and enforce TokenCeiling & CostCeilingMicrounits on reported/estimated usage.
		n.rs.mu.Lock()
		var callTokens int64
		hasTokens := usage.InputTokens != nil || usage.OutputTokens != nil
		if usage.InputTokens != nil {
			callTokens += *usage.InputTokens
		}
		if usage.OutputTokens != nil {
			callTokens += *usage.OutputTokens
		}
		if hasTokens {
			n.rs.modelTokensUsed[profileName] += callTokens
		}
		var callCost int64
		hasCost := usage.CostMicrounits != nil
		if hasCost {
			callCost = *usage.CostMicrounits
			n.rs.modelCostUsed[profileName] += callCost
		}
		totalTokens := n.rs.modelTokensUsed[profileName]
		totalCost := n.rs.modelCostUsed[profileName]

		if statusStr == "succeeded" {
			if hasTokens && prof.TokenCeiling > 0 && (callTokens > prof.TokenCeiling || totalTokens > prof.TokenCeiling) {
				statusStr = "failed"
				validRespBytes = nil
				failData = &cap.FailureData{
					Kind:      "budget_exhausted",
					Code:      "MODEL_TOKEN_CEILING_EXCEEDED",
					Message:   fmt.Sprintf("model profile %q token usage (%d) exceeded token_ceiling (%d)", profileName, totalTokens, prof.TokenCeiling),
					Retryable: false,
				}
			} else if hasCost && (callCost > prof.CostCeilingMicrounits || totalCost > prof.CostCeilingMicrounits) {
				statusStr = "failed"
				validRespBytes = nil
				failData = &cap.FailureData{
					Kind:      "budget_exhausted",
					Code:      "MODEL_COST_CEILING_EXCEEDED",
					Message:   fmt.Sprintf("model profile %q cost usage (%d microunits) exceeded cost_ceiling_microunits (%d)", profileName, totalCost, prof.CostCeilingMicrounits),
					Retryable: false,
				}
			}
		}

		seq2, cause2 := n.rs.nextSeqLocked()
		compEvID := n.eng.uuids.NewUUIDv7()
		compEv := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       compEvID,
			RunID:         n.rs.run.RunID,
			Sequence:      seq2,
			OccurredAt:    canon.FormatTimestamp(endTime),
			Type:          "model.completed",
			Subject:       store.EventSubject{Kind: "model", ID: modelCallID},
			Execution: store.EventExecution{
				GraphID:         n.graphRec.GraphID,
				NodeID:          n.nodeRec.NodeID,
				GraphInstanceID: n.graphInstanceID,
				NodeAttemptID:   n.nodeAttemptID,
				ModelCallID:     modelCallID,
				Attempt:         n.rs.run.AttemptNumber,
			},
			Data: map[string]any{
				"status":                 statusStr,
				"profile":                profileName,
				"provider":               prof.Provider,
				"provider_model":         prof.Model,
				"provider_attempt":       int64(attempt),
				"response_contract":      n.nodeRec.ModelResponseSchema,
				"response_schema_digest": respSchemaDigest,
				"response_digest":        respDigest,
				"provider_request_id":    provReqID,
				"latency_ms":             latencyMS,
				"usage":                  usage,
				"failure":                failData,
			},
			CausationEventID: cause2,
			CorrelationID:    n.rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "confidential", RedactedFields: []string{}},
		}
		n.rs.run.LastEventID = compEvID
		runSnap = n.rs.run
		_ = n.eng.store.UpdateRunAndAppendEvents(runSnap, n.rs.ownerEpoch, []store.EventEnvelope{compEv}, nil)
		n.rs.mu.Unlock()

		if statusStr == "succeeded" {
			return validRespBytes, nil
		}
		// If the provider advertised a Retry-After longer than our inline wait cap and
		// this profile's outage policy is "suspend", suspend immediately rather than sleeping
		// or retrying prematurely.
		if pErr != nil && pErr.RetryAfter > maxInlineRetryAfter && n.shouldSuspendOnModelOutage(profileName, prof, pErr, failData) {
			return n.suspendForModelOutage(modelCallID, failData)
		}
		if failData != nil && failData.Retryable && attempt <= uint32(prof.RetryCeiling) && n.hasRetryBudget() && n.hasModelCallBudget() {
			var retryAfterHint time.Duration
			if pErr != nil && pErr.RetryAfter > 0 {
				retryAfterHint = pErr.RetryAfter
				if retryAfterHint > maxInlineRetryAfter {
					retryAfterHint = maxInlineRetryAfter
				}
			}
			if sleepErr := n.scheduleAndWaitRetryWithHint(modelCallID, "", attempt, failData, retryAfterHint); sleepErr != nil {
				if errors.Is(sleepErr, context.DeadlineExceeded) {
					return nil, &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "wall-clock budget exhausted during model retry backoff"}
				}
				return nil, &cap.FailureData{Kind: "cancelled", Code: "RETRY_CANCELLED", Message: "execution cancelled during model retry backoff"}
			}
			continue
		}
		if n.shouldSuspendOnModelOutage(profileName, prof, pErr, failData) {
			return n.suspendForModelOutage(modelCallID, failData)
		}
		return nil, failData
	}

	return nil, &cap.FailureData{Kind: "dependency", Code: "MODEL_RETRIES_EXHAUSTED", Message: "model retries exhausted"}
}

func mapProviderErrorKind(k model.ProviderErrorKind) string {
	switch k {
	case model.ErrCancelled:
		return "cancelled"
	case model.ErrTimeout:
		return "timeout"
	case model.ErrRateLimited:
		return "rate_limited"
	case model.ErrInvalidResponse:
		return "validation"
	case model.ErrRefused:
		return "permanent"
	default:
		return "dependency"
	}
}

func toToolEffects(effs []string) []tool.Effect {
	out := make([]tool.Effect, len(effs))
	for i, e := range effs {
		out[i] = tool.Effect(e)
	}
	return out
}

func computeToolPreview(
	ctx context.Context,
	opID string,
	deadline time.Time,
	previewFn func(ctx any, inputJSON []byte) ([]byte, error),
	toolRec manifest.ToolRecord,
	toolID string,
	scopes []string,
	canonIn []byte,
	argsDigest string,
) (any, string, *cap.FailureData) {
	if previewFn != nil {
		effs := toToolEffects(toolRec.Effects)
		pctx := &previewCtx{ctx: ctx, opID: opID, effects: effs, scopes: scopes, deadline: deadline}
		pBytes, perr := previewFn(pctx, canonIn)
		if perr != nil {
			return nil, "", &cap.FailureData{Kind: "bug", Code: "PREVIEW_FAILED", Message: perr.Error()}
		}
		previewDigest, _, derr := canon.DigestRawJSON(pBytes)
		if derr != nil {
			return nil, "", &cap.FailureData{Kind: "validation", Code: "PREVIEW_INVALID_JSON", Message: derr.Error()}
		}
		var previewObj any
		_ = json.Unmarshal(pBytes, &previewObj)
		return previewObj, previewDigest, nil
	}
	previewObj := map[string]any{
		"tool_id":           toolID,
		"effects":           toolRec.Effects,
		"normalized_scopes": scopes,
		"input_digest":      argsDigest,
	}
	previewDigest, _, _ := canon.DigestJSON(previewObj)
	return previewObj, previewDigest, nil
}

func computeToolApprovalBindingDigest(
	defDigest, toolDefDigest, opID, toolID, argsDigest string,
	effects, scopes []string,
	previewDigest, env, expiresAt string,
) string {
	d, _, _ := canon.DigestJSON(map[string]any{
		"definition_digest":      defDigest,
		"tool_definition_digest": toolDefDigest,
		"operation_id":           opID,
		"tool_id":                toolID,
		"arguments_digest":       argsDigest,
		"effects":                effects,
		"resource_scopes":        scopes,
		"preview_digest":         previewDigest,
		"environment":            env,
		"expires_at":             expiresAt,
	})
	return d
}

func computeWorkflowApprovalBindingDigest(
	defDigest, opID, nodeID, stateDigest, previewDigest, env, expiresAt string,
) string {
	d, _, _ := canon.DigestJSON(map[string]any{
		"definition_digest": defDigest,
		"operation_id":      opID,
		"node_id":           nodeID,
		"arguments_digest":  stateDigest,
		"preview_digest":    previewDigest,
		"environment":       env,
		"expires_at":        expiresAt,
	})
	return d
}

func (n *nodeCtx) hasRetryBudget() bool {
	n.rs.mu.Lock()
	defer n.rs.mu.Unlock()
	return n.rs.run.BudgetUsed.RetriesUsed < n.rs.run.Limits.Retries
}

func (n *nodeCtx) hasModelCallBudget() bool {
	n.rs.mu.Lock()
	defer n.rs.mu.Unlock()
	return n.rs.run.BudgetUsed.ModelCallsUsed < n.rs.run.Limits.ModelCalls
}

func (n *nodeCtx) scheduleAndWaitRetry(opOrCallID, toolID string, retryAttempt uint32, fail *cap.FailureData) error {
	return n.scheduleAndWaitRetryWithHint(opOrCallID, toolID, retryAttempt, fail, 0)
}

func (n *nodeCtx) scheduleAndWaitRetryWithHint(opOrCallID, toolID string, retryAttempt uint32, fail *cap.FailureData, retryAfterHint time.Duration) error {
	// Never emit node.retry_scheduled if the run context is already canceled or wall-clock deadline has expired (WF-LIMIT-002).
	if err := n.ctx.Err(); err != nil {
		return err
	}
	if !n.rs.deadline.IsZero() && !n.eng.clock.Now().UTC().Before(n.rs.deadline) {
		return context.DeadlineExceeded
	}
	delayMS := canon.DeterministicRetryDelayMS(opOrCallID, retryAttempt)
	if hintMS := retryAfterHint.Milliseconds(); hintMS > delayMS {
		delayMS = hintMS
	}
	n.rs.mu.Lock()
	seq, cause := n.nextSeqLocked()
	rEvID := n.eng.uuids.NewUUIDv7()
	execMeta := store.EventExecution{
		GraphID:         n.graphRec.GraphID,
		NodeID:          n.nodeRec.NodeID,
		GraphInstanceID: n.graphInstanceID,
		NodeAttemptID:   n.nodeAttemptID,
		Attempt:         n.rs.run.AttemptNumber,
	}
	if toolID != "" {
		execMeta.ToolID = toolID
		execMeta.OperationID = opOrCallID
	} else {
		execMeta.ModelCallID = opOrCallID
	}
	rEv := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          rEvID,
		RunID:            n.rs.run.RunID,
		Sequence:         seq,
		OccurredAt:       canon.FormatTimestamp(n.eng.clock.Now().UTC()),
		Type:             "node.retry_scheduled",
		Subject:          store.EventSubject{Kind: "node", ID: n.nodeRec.NodeID},
		Execution:        execMeta,
		Data:             map[string]any{"delay_ms": delayMS, "failure": fail},
		CausationEventID: cause,
		CorrelationID:    n.rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	n.recordEventLocked(rEvID)
	runSnap := n.rs.run
	_ = n.eng.store.UpdateRunAndAppendEvents(runSnap, n.rs.ownerEpoch, []store.EventEnvelope{rEv}, nil)
	n.rs.mu.Unlock()
	return n.eng.sleepRetryDelay(n.ctx, n.rs.deadline, time.Duration(delayMS)*time.Millisecond)
}

type effectiveTargetPolicy struct {
	consistency            string
	settleWindowMS         int64
	maxReconcileAttempts   uint32
	idempotencyRetentionMS int64
}

func resolveEffectiveTarget(toolRec manifest.ToolRecord, spec cap.ToolExecSpec) effectiveTargetPolicy {
	var p effectiveTargetPolicy
	if spec.Target != nil {
		p.consistency = spec.Target.Consistency
		p.settleWindowMS = spec.Target.SettleWindowMS
		p.maxReconcileAttempts = spec.Target.MaxReconcileAttempts
		p.idempotencyRetentionMS = spec.Target.IdempotencyRetentionMS
	}
	if toolRec.Target != nil {
		if toolRec.Target.Consistency != "" {
			p.consistency = toolRec.Target.Consistency
		}
		if toolRec.Target.SettleWindowMS > 0 {
			p.settleWindowMS = toolRec.Target.SettleWindowMS
		}
		if toolRec.Target.MaxReconcileAttempts > 0 {
			p.maxReconcileAttempts = toolRec.Target.MaxReconcileAttempts
		}
		if toolRec.Target.IdempotencyKeys != nil && toolRec.Target.IdempotencyKeys.RetentionMS > 0 {
			p.idempotencyRetentionMS = toolRec.Target.IdempotencyKeys.RetentionMS
		}
	}
	if p.maxReconcileAttempts == 0 {
		if p.consistency == "eventual" || toolRec.Target != nil || spec.Target != nil {
			p.maxReconcileAttempts = tool.DefaultEventualMaxProbes
		} else {
			p.maxReconcileAttempts = 1
		}
	}
	return p
}

func isIdempotencyRetentionExpired(toolRec manifest.ToolRecord, spec cap.ToolExecSpec, op store.OperationRecord, now time.Time) bool {
	eff := resolveEffectiveTarget(toolRec, spec)
	if eff.idempotencyRetentionMS <= 0 || op.FirstStartedAt == "" {
		return false
	}
	firstStart, err := time.Parse(time.RFC3339Nano, op.FirstStartedAt)
	if err != nil {
		return false
	}
	return now.Sub(firstStart) > time.Duration(eff.idempotencyRetentionMS)*time.Millisecond
}

func isSettleWindowExpired(eff effectiveTargetPolicy, op store.OperationRecord, now time.Time) bool {
	if eff.settleWindowMS <= 0 || op.FirstStartedAt == "" {
		return false
	}
	firstStart, err := time.Parse(time.RFC3339Nano, op.FirstStartedAt)
	if err != nil {
		return false
	}
	return now.Sub(firstStart) > time.Duration(eff.settleWindowMS)*time.Millisecond
}

func (n *nodeCtx) reconcileInline(
	op *store.OperationRecord,
	reconcileFn func(ctx any, opID string, inputJSON []byte, idemDigest string, attempt uint32) (string, *cap.ToolOutcomeData, string, *cap.FailureData),
	spec cap.ToolExecSpec,
	adapter any,
	toolRec manifest.ToolRecord,
	scopes []string,
) (string, *cap.ToolOutcomeData, *cap.FailureData) {
	if reconcileFn == nil {
		return "unknown", nil, &cap.FailureData{Kind: "incompatible_definition", Code: "RECONCILE_HANDLER_MISSING", Message: "reconcile handler unavailable"}
	}
	eff := resolveEffectiveTarget(toolRec, spec)
	isEventual := eff.consistency == "eventual"

	for {
		if op.ReconcileAttempts >= eff.maxReconcileAttempts {
			return "unknown", nil, &cap.FailureData{
				Kind:      "dependency",
				Code:      "RECONCILIATION_WINDOW_EXHAUSTED",
				Message:   fmt.Sprintf("reconciliation exhausted max probes (%d) without confirming outcome", eff.maxReconcileAttempts),
				Retryable: false,
			}
		}

		if op.ReconcileAttempts > 0 {
			if isSettleWindowExpired(eff, *op, n.eng.clock.Now().UTC()) {
				return "unknown", nil, &cap.FailureData{
					Kind:      "dependency",
					Code:      "RECONCILIATION_WINDOW_EXHAUSTED",
					Message:   "reconciliation settle window expired without confirming outcome",
					Retryable: false,
				}
			}
			if !n.hasRetryBudget() {
				return "unknown", nil, &cap.FailureData{
					Kind:      "budget_exhausted",
					Code:      "RETRIES_EXHAUSTED",
					Message:   "retry budget exhausted during reconciliation",
					Retryable: false,
				}
			}
			pendingFail := &cap.FailureData{
				Kind:      "dependency",
				Code:      "RECONCILIATION_PENDING",
				Message:   "external state still settling; scheduling next reconciliation probe",
				Retryable: true,
			}
			n.rs.mu.Lock()
			n.rs.run.BudgetUsed.RetriesUsed++
			n.rs.mu.Unlock()
			if sleepErr := n.scheduleAndWaitRetry(op.OperationID, op.ToolID, op.ReconcileAttempts, pendingFail); sleepErr != nil {
				return "unknown", nil, &cap.FailureData{
					Kind:      "budget_exhausted",
					Code:      "WALL_CLOCK_EXHAUSTED",
					Message:   "deadline or cancellation reached during reconciliation backoff",
					Retryable: false,
				}
			}
		}

		n.rs.mu.Lock()
		if n.eng.clock.Now().UTC().After(n.rs.deadline) {
			n.rs.mu.Unlock()
			return "unknown", nil, &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "wall-clock budget exhausted before inline reconciliation"}
		}
		if n.rs.run.BudgetUsed.ToolCallsUsed >= n.rs.run.Limits.ToolCalls {
			n.rs.mu.Unlock()
			return "unknown", nil, &cap.FailureData{Kind: "budget_exhausted", Code: "TOOL_CALLS_EXHAUSTED", Message: "tool call budget exhausted before inline reconciliation"}
		}
		n.rs.run.BudgetUsed.ToolCallsUsed++
		op.ReconcileAttempts++
		op.Status = "reconciling"
		seq1, cause1 := n.rs.nextSeqLocked()
		ev1ID := n.eng.uuids.NewUUIDv7()
		ev1 := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       ev1ID,
			RunID:         n.rs.run.RunID,
			Sequence:      seq1,
			OccurredAt:    canon.FormatTimestamp(n.eng.clock.Now().UTC()),
			Type:          "effect.reconciliation_started",
			Subject:       store.EventSubject{Kind: "effect", ID: op.OperationID},
			Execution: store.EventExecution{
				GraphID:         n.graphRec.GraphID,
				NodeID:          n.nodeRec.NodeID,
				ToolID:          op.ToolID,
				GraphInstanceID: n.graphInstanceID,
				NodeAttemptID:   n.nodeAttemptID,
				OperationID:     op.OperationID,
				Attempt:         n.rs.run.AttemptNumber,
			},
			Data:             map[string]any{"reconciliation_attempt": int64(op.ReconcileAttempts)},
			CausationEventID: cause1,
			CorrelationID:    n.rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		n.rs.run.LastEventID = ev1ID
		runSnap := n.rs.run
		_ = n.eng.store.UpsertOperation(*op, n.rs.ownerEpoch, []store.EventEnvelope{ev1}, &runSnap, nil)
		n.rs.mu.Unlock()

		recCtx, recDL, recCancel := n.toolAttemptContext(toolRec.ToolID)
		tctx := &toolCtx{
			ctx:      recCtx,
			opID:     op.OperationID,
			attempt:  op.ReconcileAttempts,
			effects:  toToolEffects(toolRec.Effects),
			scopes:   scopes,
			idemKey:  op.IdempotencyKey,
			hasIdem:  op.IdempotencyKey != "",
			adapter:  adapter,
			deadline: recDL,
		}
		status, outcome, pendingReason, fail := reconcileFn(tctx, op.OperationID, op.ArgumentsJSON, op.IdempotencyDigest, op.ReconcileAttempts)
		recCancel()

		if status == "absent" && isEventual {
			status = "unknown"
			fail = &cap.FailureData{
				Kind:      "bug",
				Code:      "EVENTUAL_ABSENT_FORBIDDEN",
				Message:   "reconcile returned absent for an eventually consistent target; auto-retry forbidden",
				Retryable: false,
			}
		}

		compData := map[string]any{"status": status}
		switch status {
		case "completed":
			// Caller persists ToolOutcomeRecord & effect.completed after schema validation.
		case "absent":
			op.Status = "ready"
		case "pending":
			op.Status = "reconciling"
			if pendingReason != "" {
				pendingReason, _ = canon.RedactString(pendingReason)
				compData["reason"] = pendingReason
			}
		default:
			status = "unknown"
			op.Status = "unknown"
			if fail == nil {
				fail = &cap.FailureData{Kind: "dependency", Code: "RECONCILIATION_UNKNOWN", Message: "reconciliation could not prove outcome"}
			}
			fail.Message, _ = canon.RedactString(fail.Message)
			compData["failure"] = fail
		}

		n.rs.mu.Lock()
		seq2, cause2 := n.rs.nextSeqLocked()
		ev2ID := n.eng.uuids.NewUUIDv7()
		ev2 := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       ev2ID,
			RunID:         n.rs.run.RunID,
			Sequence:      seq2,
			OccurredAt:    canon.FormatTimestamp(n.eng.clock.Now().UTC()),
			Type:          "effect.reconciliation_completed",
			Subject:       store.EventSubject{Kind: "effect", ID: op.OperationID},
			Execution: store.EventExecution{
				GraphID:         n.graphRec.GraphID,
				NodeID:          n.nodeRec.NodeID,
				ToolID:          op.ToolID,
				GraphInstanceID: n.graphInstanceID,
				NodeAttemptID:   n.nodeAttemptID,
				OperationID:     op.OperationID,
				Attempt:         n.rs.run.AttemptNumber,
			},
			Data:             compData,
			CausationEventID: cause2,
			CorrelationID:    n.rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		n.rs.run.LastEventID = ev2ID
		runSnap = n.rs.run
		_ = n.eng.store.UpsertOperation(*op, n.rs.ownerEpoch, []store.EventEnvelope{ev2}, &runSnap, nil)
		n.rs.mu.Unlock()

		if status == "pending" {
			continue
		}
		return status, outcome, fail
	}
}

func jsonInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case float64:
		return int64(x), true
	case int64:
		return x, true
	case int:
		return int64(x), true
	case json.Number:
		n, err := x.Int64()
		return n, err == nil
	default:
		return 0, false
	}
}

func toUpperStatus(s string) string {
	switch s {
	case "rejected":
		return "REJECTED"
	case "expired":
		return "EXPIRED"
	case "cancelled":
		return "CANCELLED"
	default:
		return "DENIED"
	}
}
