package engine

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
)

type graphOutcome struct {
	Status     string // succeeded, empty, failed, partially_completed, outcome_unknown, cancelled
	OutputJSON []byte
	Failure    *cap.FailureData
}

func (e *Engine) executeRun(parentCtx context.Context, runID string) error {
	if ls, ok := e.store.(store.LeaseStore); ok {
		leaseTTL, heartbeat, _ := e.effectiveLeaseTimings()
		claimed, err := ls.ClaimRun(parentCtx, runID, ls.WorkerID(), leaseTTL)
		if err != nil {
			return err
		}
		return e.executeClaimedRun(parentCtx, claimed, leaseTTL, heartbeat)
	}
	return e.executeRunCore(parentCtx, runID, e.store.OwnerEpoch())
}

func (e *Engine) executeRunCore(parentCtx context.Context, runID string, ownerEpoch int64) error {
	runRec, err := e.store.GetRun(runID)
	if err != nil {
		return err
	}
	if store.IsTerminalRunStatus(runRec.Status) {
		return nil
	}

	deadline, err := time.Parse(time.RFC3339Nano, runRec.DeadlineAt)
	if err != nil {
		deadline = e.clock.Now().UTC().Add(time.Duration(runRec.Limits.WallClockMS) * time.Millisecond)
	}
	remaining := deadline.Sub(e.clock.Now().UTC())
	if remaining < 0 {
		remaining = 0
	}
	ctx, cancel := context.WithTimeout(parentCtx, remaining)
	e.mu.Lock()
	e.activeCancel[runID] = cancel
	e.mu.Unlock()
	defer func() {
		cancel()
		e.mu.Lock()
		delete(e.activeCancel, runID)
		e.mu.Unlock()
	}()

	conc := int(runRec.Limits.Concurrency)
	if conc < 1 {
		conc = 1
	}

	var prng *rand.Rand
	if e.hasRandSeed {
		prng = rand.New(rand.NewPCG(e.randSeed+1, 0x9e3779b97f4a7c15))
	} else if _, isReal := e.clock.(realClock); isReal {
		var seedBuf [16]byte
		_, _ = cryptorand.Read(seedBuf[:])
		s1 := binary.LittleEndian.Uint64(seedBuf[:8])
		s2 := binary.LittleEndian.Uint64(seedBuf[8:])
		if s1 == 0 && s2 == 0 {
			s1 = uint64(time.Now().UnixNano())
			s2 = 0x9e3779b97f4a7c15
		}
		prng = rand.New(rand.NewPCG(s1, s2))
	} else {
		prng = rand.New(rand.NewPCG(1, 0x9e3779b97f4a7c15))
	}

	rs := &runState{
		run:               runRec,
		ownerEpoch:        ownerEpoch,
		graphStates:       make(map[string][]byte),
		graphStatuses:     make(map[string]string),
		graphParents:      make(map[string]*string),
		graphIDs:          make(map[string]string),
		graphCallPaths:    make(map[string][]store.CallPathFrame),
		claimedGraphInsts: make(map[string]bool),
		activeNodes:       make(map[string]map[string]bool),
		doneNodes:         make(map[string]map[string]bool),
		nodeAttempts:      make(map[string]store.NodeAttemptSnap),
		nodeCause:         make(map[string]string),
		readyWork:         make(map[string]store.ReadyWorkItem),
		attemptCounts:     make(map[string]int64),
		loopVisits:        make(map[string]int64),
		pendingApps:       make(map[string]bool),
		modelTokensUsed:   make(map[string]int64),
		modelCostUsed:     make(map[string]int64),
		deadline:          deadline,
		prng:              prng,
		sem:               make(chan struct{}, conc),
	}

	// Hydrate cumulative model token/cost usage and upstream operation_ids from persisted events
	// so ceilings and artifact provenance remain intact across pauses or restarts.
	if prevEvs, perr := e.store.ListEvents(runID, 0); perr == nil {
		seenOpIDs := make(map[string]bool)
		for _, ev := range prevEvs {
			if ev.Type == "effect.intent_recorded" && ev.Execution.OperationID != "" {
				if !seenOpIDs[ev.Execution.OperationID] {
					seenOpIDs[ev.Execution.OperationID] = true
					rs.opIDsByRun = append(rs.opIDsByRun, ev.Execution.OperationID)
				}
				continue
			}
			if ev.Type != "model.completed" {
				continue
			}
			profName, _ := ev.Data["profile"].(string)
			if profName == "" {
				continue
			}
			if uMap, ok := ev.Data["usage"].(map[string]any); ok {
				if v, ok := jsonInt64(uMap["input_tokens"]); ok {
					rs.modelTokensUsed[profName] += v
				}
				if v, ok := jsonInt64(uMap["output_tokens"]); ok {
					rs.modelTokensUsed[profName] += v
				}
				if v, ok := jsonInt64(uMap["cost_microunits"]); ok {
					rs.modelCostUsed[profName] += v
				}
			}
		}
	}

	// Restore checkpoint state if resuming (L2 recovery or approval resume)
	var resumeCP *store.Checkpoint
	if cp, cerr := e.store.GetLatestCheckpoint(runID); cerr == nil && cp != nil {
		resumeCP = cp
		for _, pos := range cp.Positions {
			rs.graphIDs[pos.GraphInstanceID] = pos.GraphID
			rs.graphParents[pos.GraphInstanceID] = pos.ParentGraphInstanceID
			rs.graphStatuses[pos.GraphInstanceID] = pos.Status
			rs.activeNodes[pos.GraphInstanceID] = make(map[string]bool)
			for _, nid := range pos.ActiveNodeIDs {
				rs.activeNodes[pos.GraphInstanceID][nid] = true
			}
			rs.doneNodes[pos.GraphInstanceID] = make(map[string]bool)
			for _, nid := range pos.CompletedNodeIDs {
				rs.doneNodes[pos.GraphInstanceID][nid] = true
			}
		}
		for _, gs := range cp.GraphStates {
			if gs.Value != nil {
				b, _ := canon.Marshal(gs.Value)
				rs.graphStates[gs.GraphInstanceID] = b
			}
		}
		for _, na := range cp.Scheduler.NodeAttempts {
			rs.nodeAttempts[na.NodeAttemptID] = na
			key := na.GraphInstanceID + "|" + na.NodeID
			if na.AttemptNumber > rs.attemptCounts[key] {
				rs.attemptCounts[key] = na.AttemptNumber
			}
			if len(na.ScheduleKey.GraphCallPath) > 0 {
				rs.graphCallPaths[na.GraphInstanceID] = append([]store.CallPathFrame(nil), na.ScheduleKey.GraphCallPath...)
			}
		}
		for _, rw := range cp.Scheduler.ReadyWork {
			rs.readyWork[rw.GraphInstanceID+"|"+rw.NodeID] = rw
			if len(rw.ScheduleKey.GraphCallPath) > 0 {
				rs.graphCallPaths[rw.GraphInstanceID] = append([]store.CallPathFrame(nil), rw.ScheduleKey.GraphCallPath...)
			}
		}
		for _, lv := range cp.Scheduler.LoopVisits {
			rs.loopVisits[lv.GraphInstanceID+"|"+lv.LoopID] = lv.Visits
		}
	}
	if pendingList, perr := e.store.ListApprovals(runID, true); perr == nil {
		for _, ap := range pendingList {
			rs.pendingApps[ap.ApprovalID] = true
		}
	}

	// Transition run to running (emit run.status_changed + run.started when entering from queued)
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	prevStatus := rs.run.Status
	var startEvs []store.EventEnvelope
	if prevStatus != "running" {
		rs.run.Status = "running"
		rs.run.Failure = nil
		if rs.run.StartedAt == nil {
			s := nowStr
			rs.run.StartedAt = &s
		}
		seq1, cause1 := rs.nextSeqLocked()
		ev1ID := e.uuids.NewUUIDv7()
		startEvs = append(startEvs, store.EventEnvelope{
			SchemaVersion:    wayfoundry.SpecVersion,
			EventID:          ev1ID,
			RunID:            runID,
			Sequence:         seq1,
			OccurredAt:       nowStr,
			Type:             "run.status_changed",
			Subject:          store.EventSubject{Kind: "run", ID: runID},
			Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
			Data:             map[string]any{"from": prevStatus, "to": "running", "attempt_id": rs.run.AttemptID},
			CausationEventID: cause1,
			CorrelationID:    rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		})
		rs.run.LastEventID = ev1ID

		if prevStatus == "queued" {
			seq2, cause2 := rs.nextSeqLocked()
			ev2ID := e.uuids.NewUUIDv7()
			startEvs = append(startEvs, store.EventEnvelope{
				SchemaVersion:    wayfoundry.SpecVersion,
				EventID:          ev2ID,
				RunID:            runID,
				Sequence:         seq2,
				OccurredAt:       nowStr,
				Type:             "run.started",
				Subject:          store.EventSubject{Kind: "run", ID: runID},
				Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
				Data:             map[string]any{"attempt_id": rs.run.AttemptID, "status": "running"},
				CausationEventID: cause2,
				CorrelationID:    rs.run.CorrelationID,
				Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
			})
			rs.run.LastEventID = ev2ID
		}
		if err := e.store.UpdateRunAndAppendEvents(rs.run, rs.ownerEpoch, startEvs, nil); err != nil {
			return err
		}
	}

	// Execute root graph (or resume from checkpoint)
	outcome, paused, execErr := e.executeGraphInstance(ctx, rs, rs.run.GraphID, nil, nil, rs.run.InputJSON, resumeCP)
	if paused != nil {
		// Cleanly paused waiting for approval; status already persisted as waiting_approval.
		return nil
	}
	if execErr != nil {
		// Fault hook or unrecoverable storage error: leave non-terminal so L2 recovery can test it!
		return execErr
	}

	// Finalize run terminal status (WF-EVENT-017)
	endTime := e.clock.Now().UTC()
	endNow := canon.FormatTimestamp(endTime)
	rs.mu.Lock()
	// Check if run was cancelled externally while executing
	if cur, gerr := e.store.GetRun(runID); gerr == nil && store.IsTerminalRunStatus(cur.Status) {
		rs.mu.Unlock()
		return nil
	}
	prev := rs.run.Status
	rs.run.Status = outcome.Status
	rs.run.OutputJSON = outcome.OutputJSON
	rs.run.Failure = outcome.Failure
	rs.run.CompletedAt = &endNow
	rs.run.BudgetUsed.WallClockMSUsed = computeWallClockMSUsed(rs.run, endTime)

	seq1, cause1 := rs.nextSeqLocked()
	ev1ID := e.uuids.NewUUIDv7()
	ev1 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev1ID,
		RunID:            runID,
		Sequence:         seq1,
		OccurredAt:       endNow,
		Type:             "run.status_changed",
		Subject:          store.EventSubject{Kind: "run", ID: runID},
		Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
		Data:             map[string]any{"from": prev, "to": outcome.Status, "attempt_id": rs.run.AttemptID},
		CausationEventID: cause1,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.run.LastEventID = ev1ID

	seq2, cause2 := rs.nextSeqLocked()
	ev2ID := e.uuids.NewUUIDv7()
	compData := map[string]any{"status": outcome.Status}
	if outcome.Failure != nil {
		compData["failure"] = outcome.Failure
	}
	ev2 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev2ID,
		RunID:            runID,
		Sequence:         seq2,
		OccurredAt:       endNow,
		Type:             "run.completed",
		Subject:          store.EventSubject{Kind: "run", ID: runID},
		Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
		Data:             compData,
		CausationEventID: cause2,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.run.LastEventID = ev2ID
	runSnap := rs.run
	finalErr := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{ev1, ev2}, nil)
	rs.mu.Unlock()

	return finalErr
}

func (e *Engine) executeGraphInstance(
	ctx context.Context,
	rs *runState,
	graphID string,
	parentInstanceID *string,
	callNodeID *string,
	inputJSON []byte,
	resumeCP *store.Checkpoint,
) (graphOutcome, *errApprovalPaused, error) {
	graphRec, ok := e.manifest.FindGraph(graphID)
	if !ok {
		return graphOutcome{Status: "failed", Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "GRAPH_NOT_FOUND", Message: "graph not found"}}, nil, nil
	}
	bound, ok := e.registry.Graphs[graphID]
	if !ok {
		return graphOutcome{Status: "failed", Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "GRAPH_NOT_BOUND", Message: "graph not bound"}}, nil, nil
	}

	// Build lookup maps for this graph
	nodeByID := make(map[string]manifest.NodeRecord, len(graphRec.Nodes))
	nodeOrdByID := make(map[string]int64, len(graphRec.Nodes))
	for i, n := range graphRec.Nodes {
		nodeByID[n.NodeID] = n
		nodeOrdByID[n.NodeID] = int64(i)
	}
	outEdges := make(map[string][]manifest.EdgeRecord)
	for _, ed := range graphRec.Edges {
		outEdges[ed.From] = append(outEdges[ed.From], ed)
	}
	parallelByFork := make(map[string]manifest.ParallelGroupRecord)
	for _, pg := range graphRec.ParallelGroups {
		parallelByFork[pg.ForkNode] = pg
	}
	collBySelector := make(map[string]manifest.CollectionRecord)
	for _, col := range graphRec.Collections {
		collBySelector[col.Selector] = col
	}
	loopByHeader := make(map[string]manifest.LoopRecord)
	for _, l := range graphRec.Loops {
		loopByHeader[l.Header] = l
	}

	var graphInstID string
	var stateJSON []byte
	var currentNodeID string
	var resumingAttemptID string
	var resumingAlreadyStarted bool
	var resumingParallel *manifest.ParallelGroupRecord
	resumed := false

	// Check if resuming an active instance of this graph from checkpoint (WF-RECOVERY-005)
	if resumeCP != nil {
		for _, pos := range resumeCP.Positions {
			sameParent := (pos.ParentGraphInstanceID == nil && parentInstanceID == nil) ||
				(pos.ParentGraphInstanceID != nil && parentInstanceID != nil && *pos.ParentGraphInstanceID == *parentInstanceID)
			if pos.GraphID == graphID && sameParent && (pos.Status == "running" || pos.Status == "waiting_approval") {
				rs.mu.Lock()
				if rs.claimedGraphInsts[pos.GraphInstanceID] {
					rs.mu.Unlock()
					continue
				}
				if callNodeID != nil {
					if path := rs.graphCallPaths[pos.GraphInstanceID]; len(path) > 0 {
						lastCall := path[len(path)-1].CallNodeID
						if lastCall != nil && *lastCall != "" && *lastCall != *callNodeID {
							rs.mu.Unlock()
							continue
						}
					}
				}
				rs.claimedGraphInsts[pos.GraphInstanceID] = true
				graphInstID = pos.GraphInstanceID
				stateJSON = rs.graphStates[graphInstID]
				// Restore running status for this graph instance on resume.
				rs.graphStatuses[graphInstID] = "running"
				rs.mu.Unlock()

				activeSet := make(map[string]bool, len(pos.ActiveNodeIDs))
				for _, nid := range pos.ActiveNodeIDs {
					activeSet[nid] = true
				}
				doneSet := make(map[string]bool, len(pos.CompletedNodeIDs))
				for _, nid := range pos.CompletedNodeIDs {
					doneSet[nid] = true
				}

				// Detect if resuming inside a Parallel region (any branch active or fork completed & join pending)
				for i := range graphRec.ParallelGroups {
					pg := &graphRec.ParallelGroups[i]
					if doneSet[pg.JoinNode] {
						continue
					}
					inBranches := false
					for _, bID := range pg.BranchEntryNodes {
						if activeSet[bID] {
							inBranches = true
							break
						}
					}
					if !inBranches && doneSet[pg.ForkNode] {
						baseDigest := canon.DigestBytes(stateJSON)
						for _, na := range resumeCP.Scheduler.NodeAttempts {
							if na.GraphInstanceID == graphInstID && na.InputStateDigest == baseDigest && hasParallelFrame(na.ScheduleKey.IterationPath) {
								for _, bID := range pg.BranchEntryNodes {
									if na.NodeID == bID {
										inBranches = true
										break
									}
								}
							}
							if inBranches {
								break
							}
						}
					}
					if inBranches {
						pgCopy := *pg
						resumingParallel = &pgCopy
						break
					}
				}

				// Detect if resuming inside a Collection region (item or selector active)
				if resumingParallel == nil {
					for _, col := range graphRec.Collections {
						if !doneSet[col.Join] && (activeSet[col.Item] || activeSet[col.Selector]) {
							currentNodeID = col.Selector
							break
						}
					}
				}

				if resumingParallel == nil && currentNodeID == "" && len(pos.ActiveNodeIDs) > 0 {
					currentNodeID = pos.ActiveNodeIDs[0]
				}

				if resumingParallel == nil && currentNodeID != "" {
					// Find matching non-terminal node attempt ID if any (preferring running/waiting_approval over ready)
					for _, na := range resumeCP.Scheduler.NodeAttempts {
						if na.GraphInstanceID == graphInstID && na.NodeID == currentNodeID {
							if na.Status == "running" || na.Status == "waiting_approval" {
								resumingAttemptID = na.NodeAttemptID
								resumingAlreadyStarted = true
								break
							}
							if na.Status == "ready" && resumingAttemptID == "" {
								resumingAttemptID = na.NodeAttemptID
								resumingAlreadyStarted = false
							}
						}
					}
					// Defense-in-depth: if crash happened after node.started before checkpoint.committed,
					// recover the open attempt ID from the event stream after resumeCP.AfterSequence.
					if !resumingAlreadyStarted {
						if openID := e.findOpenNodeAttempt(rs.run.RunID, resumeCP.AfterSequence, graphInstID, currentNodeID); openID != "" {
							resumingAttemptID = openID
							resumingAlreadyStarted = true
						}
					}
				}
				resumed = true
				break
			}
		}
	}

	if !resumed {
		// Check if L2/L3 crashed during the very first node before any checkpoint was ever committed.
		var openGraphInstID string
		if resumeCP == nil && (rs.run.Durability == "L2" || rs.run.Durability == "L3") {
			rs.mu.Lock()
			openGraphInstID = e.findOpenGraphInstance(rs.run.RunID, graphID, parentInstanceID, callNodeID, rs.claimedGraphInsts)
			if openGraphInstID != "" {
				rs.claimedGraphInsts[openGraphInstID] = true
				rs.graphIDs[openGraphInstID] = graphID
				rs.graphParents[openGraphInstID] = parentInstanceID
				rs.graphStatuses[openGraphInstID] = "running"
				rs.graphCallPaths[openGraphInstID] = buildGraphCallPathLocked(rs, graphID, parentInstanceID, callNodeID)
				rs.activeNodes[openGraphInstID] = map[string]bool{}
				rs.doneNodes[openGraphInstID] = map[string]bool{}
			}
			rs.mu.Unlock()
		}
		if openGraphInstID != "" {
			graphInstID = openGraphInstID
			if graphRec.Initialization.Mode == "generated" {
				initOut, err := bound.Spec.AutoInitFn(inputJSON)
				if err != nil {
					return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
						Status:  "failed",
						Failure: &cap.FailureData{Kind: "validation", Code: "AUTO_INIT_FAILED", Message: err.Error()},
					}), nil, nil
				}
				_, canonState, err := canon.DigestRawJSON(initOut)
				if err != nil {
					return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
						Status:  "failed",
						Failure: &cap.FailureData{Kind: "validation", Code: "STATE_INVALID", Message: err.Error()},
					}), nil, nil
				}
				if err := e.validateContract(graphRec.StateSchema, canonState); err != nil {
					return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
						Status:  "failed",
						Failure: &cap.FailureData{Kind: "validation", Code: "STATE_SCHEMA_FAILED", Message: err.Error()},
					}), nil, nil
				}
				stateJSON = canonState
				rs.mu.Lock()
				rs.graphStates[graphInstID] = stateJSON
				rs.mu.Unlock()
				currentNodeID = graphRec.EntryNode
			} else {
				stateJSON = inputJSON
				currentNodeID = graphRec.Initialization.Node
			}
			if openID := e.findOpenNodeAttempt(rs.run.RunID, 0, graphInstID, currentNodeID); openID != "" {
				resumingAttemptID = openID
				resumingAlreadyStarted = true
			}
			resumed = true
		}
	}

	if !resumed {
		graphInstID = e.uuids.NewUUIDv7()
		nowStr := canon.FormatTimestamp(e.clock.Now().UTC())

		// Emit graph.started
		rs.mu.Lock()
		rs.claimedGraphInsts[graphInstID] = true
		rs.graphIDs[graphInstID] = graphID
		rs.graphParents[graphInstID] = parentInstanceID
		rs.graphStatuses[graphInstID] = "running"
		rs.graphCallPaths[graphInstID] = buildGraphCallPathLocked(rs, graphID, parentInstanceID, callNodeID)
		rs.activeNodes[graphInstID] = map[string]bool{}
		rs.doneNodes[graphInstID] = map[string]bool{}
		seq, cause := rs.nextSeqLocked()
		evID := e.uuids.NewUUIDv7()
		var parentVal any
		if parentInstanceID != nil {
			parentVal = *parentInstanceID
		}
		gsData := map[string]any{"parent_graph_instance_id": parentVal}
		if callNodeID != nil && *callNodeID != "" {
			gsData["call_node_id"] = *callNodeID
		}
		gsEv := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       evID,
			RunID:         rs.run.RunID,
			Sequence:      seq,
			OccurredAt:    nowStr,
			Type:          "graph.started",
			Subject:       store.EventSubject{Kind: "graph", ID: graphID},
			Execution: store.EventExecution{
				GraphID:         graphID,
				GraphInstanceID: graphInstID,
				Attempt:         rs.run.AttemptNumber,
			},
			Data:             gsData,
			CausationEventID: cause,
			CorrelationID:    rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		rs.run.LastEventID = evID
		runSnap := rs.run
		err := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{gsEv}, nil)
		rs.mu.Unlock()
		if err != nil {
			return graphOutcome{}, nil, err
		}

		// Initialize State (WF-AUTHOR-058..061)
		if graphRec.Initialization.Mode == "generated" {
			initOut, err := bound.Spec.AutoInitFn(inputJSON)
			if err != nil {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "validation", Code: "AUTO_INIT_FAILED", Message: err.Error()},
				}), nil, nil
			}
			_, canonState, err := canon.DigestRawJSON(initOut)
			if err != nil {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "validation", Code: "STATE_INVALID", Message: err.Error()},
				}), nil, nil
			}
			if err := e.validateContract(graphRec.StateSchema, canonState); err != nil {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "validation", Code: "STATE_SCHEMA_FAILED", Message: err.Error()},
				}), nil, nil
			}
			stateJSON = canonState
			rs.mu.Lock()
			rs.graphStates[graphInstID] = stateJSON
			rs.mu.Unlock()
			currentNodeID = graphRec.EntryNode
		} else {
			// Explicit Init node runs as the entry node receiving InputJSON
			stateJSON = inputJSON
			currentNodeID = graphRec.Initialization.Node
		}
	}

	// If resuming mid-Parallel region, finish remaining branches and Join (plus any directly chained
	// Parallel regions where Join1 is Fork2) before re-entering main loop.
	if resumingParallel != nil {
		pgRec := *resumingParallel
		nextState, pgOutcome, pgPaused, pgErr := e.executeParallelRegion(ctx, rs, graphRec, bound.Spec, graphInstID, pgRec, nodeByID, nodeOrdByID, outEdges, stateJSON, resumeCP, true)
		resumeCP = nil
		if pgPaused != nil {
			return graphOutcome{}, pgPaused, nil
		}
		if pgErr != nil {
			return graphOutcome{}, nil, pgErr
		}
		if pgOutcome.Status != "succeeded" {
			return e.completeGraph(rs, graphRec, graphInstID, pgOutcome), nil, nil
		}
		stateJSON = nextState
		rs.mu.Lock()
		rs.graphStates[graphInstID] = stateJSON
		rs.mu.Unlock()
		lastJoin := pgRec.JoinNode
		for nextPG, isChainedFork := parallelByFork[lastJoin]; isChainedFork; nextPG, isChainedFork = parallelByFork[lastJoin] {
			chainedState, chainedOutcome, chainedPaused, chainedErr := e.executeParallelRegion(ctx, rs, graphRec, bound.Spec, graphInstID, nextPG, nodeByID, nodeOrdByID, outEdges, stateJSON, nil, false)
			if chainedPaused != nil {
				return graphOutcome{}, chainedPaused, nil
			}
			if chainedErr != nil {
				return graphOutcome{}, nil, chainedErr
			}
			if chainedOutcome.Status != "succeeded" {
				return e.completeGraph(rs, graphRec, graphInstID, chainedOutcome), nil, nil
			}
			stateJSON = chainedState
			rs.mu.Lock()
			rs.graphStates[graphInstID] = stateJSON
			rs.mu.Unlock()
			lastJoin = nextPG.JoinNode
		}
		nextEdge := findMatchingEdge(outEdges[lastJoin], "succeeded", "")
		if nextEdge == nil {
			return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "bug", Code: "NO_SUCCESSOR_AFTER_JOIN", Message: "no outgoing edge after parallel join"},
			}), nil, nil
		}
		if err := e.advanceAndCheckpointEdge(rs, graphRec, graphInstID, *nextEdge, nodeOrdByID[nextEdge.To], stateJSON); err != nil {
			return graphOutcome{}, nil, err
		}
		currentNodeID = nextEdge.To
	}

	// Main deterministic step loop
	for currentNodeID != "" {
		// Check cancellation / deadline
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "run deadline exceeded"},
				}), nil, nil
			}
			return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
				Status: "cancelled",
			}), nil, nil
		default:
		}

		nodeRec, ok := nodeByID[currentNodeID]
		if !ok {
			return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "NODE_NOT_FOUND", Message: fmt.Sprintf("node %s not in manifest", currentNodeID)},
			}), nil, nil
		}

		// Check bounded loop admission (WF-FLOW-006: first visit counts, retries/resumes do not)
		if loopRec, isLoopHeader := loopByHeader[currentNodeID]; isLoopHeader && !resumingAlreadyStarted {
			key := graphInstID + "|" + loopRec.LoopID
			rs.mu.Lock()
			rs.loopVisits[key]++
			visits := rs.loopVisits[key]
			rs.mu.Unlock()
			if visits > loopRec.MaxVisits {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "LOOP_MAX_VISITS_EXCEEDED", Message: fmt.Sprintf("loop %q exceeded max_visits %d", loopRec.LoopID, loopRec.MaxVisits)},
				}), nil, nil
			}
		}

		// Handle Collection region triggered on selector node (WF-FLOW-005, WF-DSL-009)
		if colRec, isColl := collBySelector[currentNodeID]; isColl {
			nextState, colOutcome, paused, err := e.executeCollectionRegion(ctx, rs, graphRec, bound.Spec, graphInstID, colRec, nodeOrdByID, stateJSON, resumeCP)
			if paused != nil {
				return graphOutcome{}, paused, nil
			}
			if err != nil {
				return graphOutcome{}, nil, err
			}
			if colOutcome.Status != "succeeded" {
				return e.completeGraph(rs, graphRec, graphInstID, colOutcome), nil, nil
			}
			stateJSON = nextState
			rs.mu.Lock()
			rs.graphStates[graphInstID] = stateJSON
			rs.mu.Unlock()
			// Proceed along outgoing edge from collection's Join node!
			nextEdge := findMatchingEdge(outEdges[colRec.Join], "succeeded", "")
			if nextEdge == nil {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "bug", Code: "NO_SUCCESSOR_AFTER_COLLECTION", Message: "no outgoing edge after collection join"},
				}), nil, nil
			}
			if err := e.advanceAndCheckpointEdge(rs, graphRec, graphInstID, *nextEdge, nodeOrdByID[nextEdge.To], stateJSON); err != nil {
				return graphOutcome{}, nil, err
			}
			currentNodeID = nextEdge.To
			resumingAttemptID = ""
			resumingAlreadyStarted = false
			resumeCP = nil
			continue
		}

		// Execute single node attempt
		res, paused, err := e.executeSingleNode(ctx, rs, graphRec, bound.Spec, graphInstID, nodeRec, nodeOrdByID[nodeRec.NodeID], stateJSON, resumingAttemptID, resumingAlreadyStarted, nil, 0, nil, false, resumeCP)
		resumingAttemptID = ""
		resumingAlreadyStarted = false
		resumeCP = nil
		if paused != nil {
			e.ensureWaitingApprovalStatus(rs, graphInstID, paused)
			return graphOutcome{}, paused, nil
		}
		if err != nil {
			return graphOutcome{}, nil, err
		}

		// If this node is Finish, terminate graph!
		if nodeRec.Kind == "finish" {
			return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
				Status:     res.Status,
				OutputJSON: res.OutputJSON,
				Failure:    res.Failure,
			}), nil, nil
		}

		// Update committed graph state on success
		if res.Status == "succeeded" && len(res.StateJSON) > 0 {
			stateJSON = res.StateJSON
			rs.mu.Lock()
			rs.graphStates[graphInstID] = stateJSON
			rs.mu.Unlock()
		}

		// Check if this node is a Parallel region fork node (WF-FLOW-005), supporting directly chained parallel regions (Join1 as Fork2)!
		if pgRec, isFork := parallelByFork[currentNodeID]; isFork && res.Status == "succeeded" {
			lastJoin := ""
			for {
				nextState, pgOutcome, pgPaused, pgErr := e.executeParallelRegion(ctx, rs, graphRec, bound.Spec, graphInstID, pgRec, nodeByID, nodeOrdByID, outEdges, stateJSON, nil, false)
				if pgPaused != nil {
					return graphOutcome{}, pgPaused, nil
				}
				if pgErr != nil {
					return graphOutcome{}, nil, pgErr
				}
				if pgOutcome.Status != "succeeded" {
					return e.completeGraph(rs, graphRec, graphInstID, pgOutcome), nil, nil
				}
				stateJSON = nextState
				rs.mu.Lock()
				rs.graphStates[graphInstID] = stateJSON
				rs.mu.Unlock()
				lastJoin = pgRec.JoinNode
				nextPG, isChainedFork := parallelByFork[lastJoin]
				if !isChainedFork {
					break
				}
				pgRec = nextPG
			}
			// Proceed from final Parallel Join node
			nextEdge := findMatchingEdge(outEdges[lastJoin], "succeeded", "")
			if nextEdge == nil {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "bug", Code: "NO_SUCCESSOR_AFTER_JOIN", Message: "no outgoing edge after parallel join"},
				}), nil, nil
			}
			if err := e.advanceAndCheckpointEdge(rs, graphRec, graphInstID, *nextEdge, nodeOrdByID[nextEdge.To], stateJSON); err != nil {
				return graphOutcome{}, nil, err
			}
			currentNodeID = nextEdge.To
			continue
		}

		// Choose next edge based on node outcome or router route (WF-FLOW-003, WF-AUTHOR-014)
		var nextEdge *manifest.EdgeRecord
		if nodeRec.Kind == "router" {
			if res.Status != "succeeded" {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  res.Status,
					Failure: res.Failure,
				}), nil, nil
			}
			nextEdge = findMatchingEdge(outEdges[currentNodeID], "route", res.Route)
			if nextEdge == nil {
				nextEdge = findMatchingEdge(outEdges[currentNodeID], "default", "")
			}
		} else {
			trigger := res.Status
			if nodeRec.Kind == "approval" && res.Status == "succeeded" {
				nextEdge = findMatchingEdge(outEdges[currentNodeID], "approved", "")
				if nextEdge == nil {
					nextEdge = findMatchingEdge(outEdges[currentNodeID], "succeeded", "")
				}
			} else {
				nextEdge = findMatchingEdge(outEdges[currentNodeID], trigger, "")
			}
		}

		if nextEdge == nil {
			// Unhandled non-success propagates as graph outcome (WF-AUTHOR-014, WF-FLOW-004)
			if res.Status != "succeeded" {
				return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
					Status:  res.Status,
					Failure: res.Failure,
				}), nil, nil
			}
			return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "bug", Code: "NO_MATCHING_EDGE", Message: fmt.Sprintf("no outgoing edge from %s on %s", currentNodeID, res.Status)},
			}), nil, nil
		}

		// WF-PERSIST-031: L2 checkpoint after node transition making successor ready
		if err := e.advanceAndCheckpointEdge(rs, graphRec, graphInstID, *nextEdge, nodeOrdByID[nextEdge.To], stateJSON); err != nil {
			return graphOutcome{}, nil, err
		}
		currentNodeID = nextEdge.To
	}

	return e.completeGraph(rs, graphRec, graphInstID, graphOutcome{
		Status:  "failed",
		Failure: &cap.FailureData{Kind: "bug", Code: "UNEXPECTED_TERMINATION", Message: "graph terminated without Finish"},
	}), nil, nil
}

type nodeStepResult struct {
	Status     string
	StateJSON  []byte
	OutputJSON []byte
	Route      string
	Failure    *cap.FailureData
}

func (e *Engine) executeSingleNode(
	ctx context.Context,
	rs *runState,
	graphRec manifest.GraphRecord,
	graphSpec cap.GraphExecSpec,
	graphInstID string,
	nodeRec manifest.NodeRecord,
	nodeDeclOrd int64,
	inputOrStateJSON []byte,
	existingAttemptID string,
	alreadyStarted bool,
	scopeGuard *concurrentScopeGuard,
	branchOrd int,
	iterPath []store.IterationFrame,
	concurrentRegion bool,
	resumeCP *store.Checkpoint,
) (nodeStepResult, *errApprovalPaused, error) {
	shortName := manifest.NodeShortName(nodeRec.NodeID)
	nodeSpec, ok := graphSpec.Nodes[shortName]
	if !ok {
		return nodeStepResult{
			Status:  "failed",
			Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "NODE_HANDLER_MISSING", Message: fmt.Sprintf("handler for node %s missing", nodeRec.NodeID)},
		}, nil, nil
	}

	// Acquire concurrency slot (WF-SCHEDULE-007)
	rs.sem <- struct{}{}
	slotHeld := true
	defer func() {
		if slotHeld {
			<-rs.sem
		}
	}()

	isResumingAttempt := existingAttemptID != "" && alreadyStarted
	nodeAttemptID := existingAttemptID
	readyKey := graphInstID + "|" + nodeRec.NodeID

	// Charge transition budget on new work-node admission (WF-LIMIT-003, WF-AUTHOR-030..031:
	// waiting and resuming an approval does NOT charge a second transition for the same attempt!)
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	if !isResumingAttempt {
		rs.mu.Lock()
		if nodeAttemptID == "" {
			if !concurrentRegion {
				if rw, ok := rs.readyWork[readyKey]; ok && rw.NodeAttemptID != "" {
					nodeAttemptID = rw.NodeAttemptID
				}
			}
			if nodeAttemptID == "" {
				nodeAttemptID = e.uuids.NewUUIDv7()
			}
		}
		if !concurrentRegion {
			delete(rs.readyWork, readyKey)
		}

		if e.clock.Now().UTC().After(rs.deadline) {
			rs.mu.Unlock()
			return nodeStepResult{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "wall-clock budget exhausted"},
			}, nil, nil
		}
		if rs.run.BudgetUsed.TransitionsUsed >= rs.run.Limits.Transitions {
			rs.mu.Unlock()
			return nodeStepResult{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "TRANSITIONS_EXHAUSTED", Message: "graph transition budget exhausted"},
			}, nil, nil
		}
		rs.run.BudgetUsed.TransitionsUsed++
		if concurrentRegion {
			if rs.activeNodes[graphInstID] == nil {
				rs.activeNodes[graphInstID] = map[string]bool{}
			}
			rs.activeNodes[graphInstID][nodeRec.NodeID] = true
		} else {
			rs.activeNodes[graphInstID] = map[string]bool{nodeRec.NodeID: true}
		}

		var attemptNum int64
		var acceptedAt string
		var schedKey store.ScheduleKey
		if prevSnap, ok := rs.nodeAttempts[nodeAttemptID]; ok && prevSnap.Status == "ready" {
			attemptNum = prevSnap.AttemptNumber
			acceptedAt = prevSnap.AcceptedAt
			schedKey = prevSnap.ScheduleKey
			if len(iterPath) > 0 {
				schedKey.IterationPath = append([]store.IterationFrame(nil), iterPath...)
			}
		} else {
			rs.attemptCounts[readyKey]++
			attemptNum = rs.attemptCounts[readyKey]
			acceptedAt = nowStr
			schedKey = buildScheduleKeyLocked(rs, graphRec.GraphID, graphInstID, nodeDeclOrd, attemptNum, iterPath)
		}
		dlCopy := rs.run.DeadlineAt
		rs.nodeAttempts[nodeAttemptID] = store.NodeAttemptSnap{
			NodeAttemptID:    nodeAttemptID,
			GraphInstanceID:  graphInstID,
			GraphID:          graphRec.GraphID,
			NodeID:           nodeRec.NodeID,
			AttemptNumber:    attemptNum,
			Status:           "running",
			ScheduleKey:      schedKey,
			AcceptedAt:       acceptedAt,
			StartedAt:        nowStr,
			DeadlineAt:       &dlCopy,
			InputStateDigest: canon.DigestBytes(inputOrStateJSON),
		}

		seqR, causeR := rs.nextSeqForNodeLocked(nodeAttemptID)
		evRID := e.uuids.NewUUIDv7()
		readyEv := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       evRID,
			RunID:         rs.run.RunID,
			Sequence:      seqR,
			OccurredAt:    nowStr,
			Type:          "node.ready",
			Subject:       store.EventSubject{Kind: "node", ID: nodeRec.NodeID},
			Execution: store.EventExecution{
				GraphID:         graphRec.GraphID,
				NodeID:          nodeRec.NodeID,
				GraphInstanceID: graphInstID,
				NodeAttemptID:   nodeAttemptID,
				Attempt:         rs.run.AttemptNumber,
			},
			Data:             map[string]any{"status": "ready"},
			CausationEventID: causeR,
			CorrelationID:    rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		rs.recordNodeEventLocked(nodeAttemptID, evRID)

		seqS, causeS := rs.nextSeqForNodeLocked(nodeAttemptID)
		evSID := e.uuids.NewUUIDv7()
		startEv := store.EventEnvelope{
			SchemaVersion: wayfoundry.SpecVersion,
			EventID:       evSID,
			RunID:         rs.run.RunID,
			Sequence:      seqS,
			OccurredAt:    nowStr,
			Type:          "node.started",
			Subject:       store.EventSubject{Kind: "node", ID: nodeRec.NodeID},
			Execution: store.EventExecution{
				GraphID:         graphRec.GraphID,
				NodeID:          nodeRec.NodeID,
				GraphInstanceID: graphInstID,
				NodeAttemptID:   nodeAttemptID,
				Attempt:         rs.run.AttemptNumber,
			},
			Data:             map[string]any{"status": "running", "node_attempt": attemptNum},
			CausationEventID: causeS,
			CorrelationID:    rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		rs.recordNodeEventLocked(nodeAttemptID, evSID)
		runSnap := rs.run
		err := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{readyEv, startEv}, nil)
		rs.mu.Unlock()
		if err != nil {
			return nodeStepResult{}, nil, err
		}
	} else {
		rs.mu.Lock()
		if !concurrentRegion {
			delete(rs.readyWork, readyKey)
			rs.activeNodes[graphInstID] = map[string]bool{nodeRec.NodeID: true}
		} else {
			if rs.activeNodes[graphInstID] == nil {
				rs.activeNodes[graphInstID] = map[string]bool{}
			}
			rs.activeNodes[graphInstID][nodeRec.NodeID] = true
		}
		if na, ok := rs.nodeAttempts[nodeAttemptID]; ok {
			na.Status = "running"
			if len(iterPath) > 0 && len(na.ScheduleKey.IterationPath) == 0 {
				na.ScheduleKey.IterationPath = append([]store.IterationFrame(nil), iterPath...)
			}
			rs.nodeAttempts[nodeAttemptID] = na
		} else {
			rs.attemptCounts[readyKey]++
			attemptNum := rs.attemptCounts[readyKey]
			dlCopy := rs.run.DeadlineAt
			rs.nodeAttempts[nodeAttemptID] = store.NodeAttemptSnap{
				NodeAttemptID:    nodeAttemptID,
				GraphInstanceID:  graphInstID,
				GraphID:          graphRec.GraphID,
				NodeID:           nodeRec.NodeID,
				AttemptNumber:    attemptNum,
				Status:           "running",
				ScheduleKey:      buildScheduleKeyLocked(rs, graphRec.GraphID, graphInstID, nodeDeclOrd, attemptNum, iterPath),
				AcceptedAt:       nowStr,
				StartedAt:        nowStr,
				DeadlineAt:       &dlCopy,
				InputStateDigest: canon.DigestBytes(inputOrStateJSON),
			}
		}
		rs.mu.Unlock()
	}

	// Immutable snapshot copy for handler isolation (WF-STATE-001)
	snapshotCopy := make([]byte, len(inputOrStateJSON))
	copy(snapshotCopy, inputOrStateJSON)

	isPureControl := nodeRec.Kind == "router" || nodeRec.Kind == "join" || nodeRec.Kind == "finish" || nodeRec.Kind == "init" || nodeRec.Kind == "approval"
	nctx := &nodeCtx{
		ctx:             ctx,
		eng:             e,
		rs:              rs,
		graphRec:        graphRec,
		nodeRec:         nodeRec,
		graphInstanceID: graphInstID,
		nodeAttemptID:   nodeAttemptID,
		allowTools:      !isPureControl && graphRec.Category != "orchestrator",
		allowModels:     !isPureControl && nodeRec.Kind == "model",
		allowArtifacts:  !isPureControl,
		allowClockRand:  !isPureControl,
		scopeGuard:      scopeGuard,
		branchOrd:       branchOrd,
	}

	var result nodeStepResult
	var childInstID string

	switch nodeRec.Kind {
	case "subgraph":
		// WF-FLOW-004, WF-STATE-006: mapper(State) -> ChildInput, run child graph with isolated state, optional Reduce
		childInRaw, err := safeCall(func() ([]byte, error) { return nodeSpec.RunCallMapper(snapshotCopy) })
		if err != nil {
			result = interpretHandlerError(err, false)
		} else {
			childGraphRec, _ := e.manifest.FindGraph(nodeRec.UsesGraph)
			_, canonChildIn, derr := canon.DigestRawJSON(childInRaw)
			if derr != nil || e.validateContract(childGraphRec.InputSchema, canonChildIn) != nil {
				msg := "child input contract validation failed"
				if derr != nil {
					msg = derr.Error()
				}
				result = nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "validation", Code: "CHILD_INPUT_INVALID", Message: msg}}
			} else {
				callNID := nodeRec.NodeID
				// Release parent concurrency slot while awaiting child graph so nested nodes cannot deadlock under concurrency=1 (WF-SCHEDULE-007).
				<-rs.sem
				slotHeld = false
				childOut, childPaused, cerr := e.executeGraphInstance(ctx, rs, nodeRec.UsesGraph, &graphInstID, &callNID, canonChildIn, resumeCP)
				if childPaused != nil {
					return nodeStepResult{}, childPaused, nil
				}
				if cerr != nil {
					return nodeStepResult{}, nil, cerr
				}
				rs.sem <- struct{}{}
				slotHeld = true
				if childOut.Status != "succeeded" {
					result = nodeStepResult{Status: childOut.Status, Failure: childOut.Failure}
				} else if nodeSpec.RunCallReducer != nil {
					reducedRaw, rerr := safeCall(func() ([]byte, error) { return nodeSpec.RunCallReducer(nctx, snapshotCopy, childOut.OutputJSON) })
					if rerr != nil {
						result = interpretHandlerError(rerr, false)
					} else {
						result = e.validateAndWrapState(graphRec.StateSchema, reducedRaw)
					}
				} else {
					result = nodeStepResult{Status: "succeeded", StateJSON: snapshotCopy}
				}
			}
		}

	case "router":
		var route string
		var rerr error
		func() {
			defer func() {
				if r := recover(); r != nil {
					rerr = fmt.Errorf("router handler panicked: %s", formatRecoveredPanic(r))
				}
			}()
			route, rerr = nodeSpec.RunRouter(nctx, snapshotCopy)
		}()
		if rerr != nil {
			result = interpretHandlerError(rerr, false)
		} else {
			result = nodeStepResult{Status: "succeeded", StateJSON: snapshotCopy, Route: route}
		}

	case "approval":
		// Durable workflow approval gate (WF-AUTHOR-026..027)
		resApp, paused, aerr := e.handleWorkflowApprovalGate(ctx, rs, graphRec, nodeRec, nodeSpec, graphInstID, nodeAttemptID, nctx, snapshotCopy)
		if paused != nil {
			return nodeStepResult{}, paused, nil
		}
		if aerr != nil {
			return nodeStepResult{}, nil, aerr
		}
		result = resApp

	case "finish":
		outRaw, ferr := safeCall(func() ([]byte, error) { return nodeSpec.RunFinish(nctx, snapshotCopy) })
		if ferr != nil {
			result = interpretHandlerError(ferr, true)
		} else {
			_, canonOut, derr := canon.DigestRawJSON(outRaw)
			if derr != nil {
				result = nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "validation", Code: "OUTPUT_INVALID_JSON", Message: derr.Error()}}
			} else if verr := e.validateContract(graphRec.OutputSchema, canonOut); verr != nil {
				result = nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "validation", Code: "OUTPUT_SCHEMA_FAILED", Message: verr.Error()}}
			} else {
				result = nodeStepResult{Status: "succeeded", OutputJSON: canonOut}
			}
		}

	default:
		// init, deterministic, tool, model, artifact
		if nodeSpec.RunNode == nil {
			result = nodeStepResult{
				Status: "failed",
				Failure: &cap.FailureData{
					Kind:    "bug",
					Code:    "HANDLER_UNAVAILABLE",
					Message: fmt.Sprintf("node %s (kind=%s) cannot be invoked directly as a single-step handler", nodeRec.NodeID, nodeRec.Kind),
				},
			}
			break
		}
		nextRaw, nerr := safeCall(func() ([]byte, error) { return nodeSpec.RunNode(nctx, snapshotCopy) })
		if nctx.crashErr != nil {
			return nodeStepResult{}, nil, nctx.crashErr
		}
		if nctx.pausedApproval != nil {
			return nodeStepResult{}, nctx.pausedApproval, nil
		}
		if nerr != nil {
			result = interpretHandlerError(nerr, false)
		} else {
			result = e.validateAndWrapState(graphRec.StateSchema, nextRaw)
		}
	}

	if err := e.triggerFault("before_node_commit"); err != nil {
		return nodeStepResult{}, nil, err
	}

	// Emit node.completed (WF-PERSIST-018)
	doneNow := canon.FormatTimestamp(e.clock.Now().UTC())
	rs.mu.Lock()
	seq, cause := rs.nextSeqForNodeLocked(nodeAttemptID)
	evID := e.uuids.NewUUIDv7()
	compData := map[string]any{"status": result.Status}
	if result.Route != "" {
		compData["route"] = result.Route
	}
	if childInstID != "" {
		compData["child_graph_instance_id"] = childInstID
	}
	if result.Failure != nil {
		result.Failure.Message, _ = canon.RedactString(result.Failure.Message)
		compData["failure"] = result.Failure
	}
	compEv := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       evID,
		RunID:         rs.run.RunID,
		Sequence:      seq,
		OccurredAt:    doneNow,
		Type:          "node.completed",
		Subject:       store.EventSubject{Kind: "node", ID: nodeRec.NodeID},
		Execution: store.EventExecution{
			GraphID:         graphRec.GraphID,
			NodeID:          nodeRec.NodeID,
			GraphInstanceID: graphInstID,
			NodeAttemptID:   nodeAttemptID,
			Attempt:         rs.run.AttemptNumber,
		},
		Data:             compData,
		CausationEventID: cause,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.recordNodeEventLocked(nodeAttemptID, evID)
	if rs.doneNodes[graphInstID] == nil {
		rs.doneNodes[graphInstID] = map[string]bool{}
	}
	rs.doneNodes[graphInstID][nodeRec.NodeID] = true
	if concurrentRegion {
		delete(rs.activeNodes[graphInstID], nodeRec.NodeID)
	}
	if na, ok := rs.nodeAttempts[nodeAttemptID]; ok {
		na.Status = result.Status
		na.CompletedAt = doneNow
		if result.Status == "succeeded" || result.Status == "partially_completed" {
			if len(result.StateJSON) > 0 {
				na.ResultState = e.buildStateSnapshot(graphRec, result.StateJSON)
			} else if len(inputOrStateJSON) > 0 && nodeRec.Kind != "finish" {
				na.ResultState = e.buildStateSnapshot(graphRec, inputOrStateJSON)
			}
		} else {
			na.ResultState = nil
		}
		if result.Status == "failed" || result.Status == "partially_completed" || result.Status == "outcome_unknown" {
			na.Failure = result.Failure
		} else {
			na.Failure = nil
		}
		rs.nodeAttempts[nodeAttemptID] = na
	}
	runSnap := rs.run
	err := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{compEv}, nil)
	rs.mu.Unlock()

	if err != nil {
		return nodeStepResult{}, nil, err
	}
	if err := e.triggerFault("after_node_commit"); err != nil {
		return nodeStepResult{}, nil, err
	}
	return result, nil, nil
}

func (e *Engine) handleWorkflowApprovalGate(
	ctx context.Context,
	rs *runState,
	graphRec manifest.GraphRecord,
	nodeRec manifest.NodeRecord,
	nodeSpec cap.NodeExecSpec,
	graphInstID, nodeAttemptID string,
	nctx *nodeCtx,
	stateJSON []byte,
) (nodeStepResult, *errApprovalPaused, error) {
	// Check if approval already exists for this node attempt (WF-AUTHOR-026: resume reuses committed request).
	existing, _ := e.store.ListApprovals(rs.run.RunID, false)
	currentStateDigest := canon.DigestBytes(stateJSON)
	curDefDigest := e.graphDefDigest(graphRec.GraphID)
	for i := len(existing) - 1; i >= 0; i-- {
		ap := existing[i]
		isGate := ap.IsWorkflowGate || ap.MatchedRuleID == "workflow_approve_gate"
		if !isGate || ap.RequestedBy.NodeID != nodeRec.NodeID {
			continue
		}
		apAttemptID := e.approvalNodeAttemptID(ap)
		matchedAttempt := apAttemptID == nodeAttemptID ||
			(apAttemptID == "" && (ap.Status == "pending" || ap.Status == "approved" || ap.Status == "rejected")) ||
			(rs.run.Durability == "L1" && (ap.Status == "pending" || ap.Status == "approved" || ap.Status == "rejected"))
		if !matchedAttempt {
			continue
		}
		switch ap.Status {
		case "pending":
			expT, _ := time.Parse(time.RFC3339Nano, ap.ExpiresAt)
			if !expT.IsZero() && e.clock.Now().UTC().After(expT) {
				_, _ = e.expireApproval(ap, e.clock.Now().UTC())
				return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "approval_required", Code: "APPROVAL_EXPIRED", Message: "workflow approval expired"}}, nil, nil
			}
			return nodeStepResult{}, &errApprovalPaused{ApprovalID: ap.ApprovalID}, nil
		case "approved":
			expT, _ := time.Parse(time.RFC3339Nano, ap.ExpiresAt)
			if !expT.IsZero() && e.clock.Now().UTC().After(expT) {
				return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "approval_required", Code: "APPROVAL_EXPIRED", Message: "workflow approval expired before resume"}}, nil, nil
			}
			expectedBinding := computeWorkflowApprovalBindingDigest(
				curDefDigest, ap.Proposal.OperationID, nodeRec.NodeID, currentStateDigest,
				ap.Proposal.PreviewDigest, e.cfg.Environment, ap.ExpiresAt,
			)
			if ap.Proposal.ArgumentsDigest != currentStateDigest || expectedBinding != ap.BindingDigest {
				return nodeStepResult{
					Status: "failed",
					Failure: &cap.FailureData{
						Kind:    "approval_required",
						Code:    "APPROVAL_BINDING_MISMATCH",
						Message: "workflow approval state or definition changed after approval; binding_digest mismatch",
					},
				}, nil, nil
			}
			return nodeStepResult{Status: "succeeded", StateJSON: stateJSON}, nil, nil
		default:
			return nodeStepResult{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "approval_required", Code: "APPROVAL_" + toUpperStatus(ap.Status), Message: fmt.Sprintf("workflow approval %s", ap.Status)},
			}, nil, nil
		}
	}

	// First reach: evaluate approval handler once
	req, err := nodeSpec.RunApprove(nctx, stateJSON)
	if err != nil {
		return interpretHandlerError(err, false), nil, nil
	}
	if req.Summary == "" || req.ExpiresAfterMS == 0 {
		return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "validation", Code: "INVALID_APPROVAL_REQUEST", Message: "summary and positive expires_after_ms are required"}}, nil, nil
	}
	summary, _ := canon.RedactString(req.Summary)
	previewDigest, _, err := canon.DigestRawJSON(req.PreviewJSON)
	if err != nil {
		return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "validation", Code: "INVALID_APPROVAL_PREVIEW", Message: err.Error()}}, nil, nil
	}
	var previewObj any
	_ = json.Unmarshal(req.PreviewJSON, &previewObj)
	argsDigest := currentStateDigest

	nowT := e.clock.Now().UTC()
	reqAt := canon.FormatTimestamp(nowT)
	expAt := canon.FormatTimestamp(nowT.Add(time.Duration(req.ExpiresAfterMS) * time.Millisecond))
	opID := e.uuids.NewUUIDv7()
	apID := e.uuids.NewUUIDv7()
	bindingDigest := computeWorkflowApprovalBindingDigest(
		curDefDigest, opID, nodeRec.NodeID, argsDigest, previewDigest, e.cfg.Environment, expAt,
	)

	rs.mu.Lock()
	seq1, cause1 := rs.nextSeqLocked()
	apEvID := e.uuids.NewUUIDv7()
	apEv := store.EventEnvelope{
		SchemaVersion: wayfoundry.SpecVersion,
		EventID:       apEvID,
		RunID:         rs.run.RunID,
		Sequence:      seq1,
		OccurredAt:    reqAt,
		Type:          "approval.requested",
		Subject:       store.EventSubject{Kind: "approval", ID: apID},
		Execution: store.EventExecution{
			GraphID:         graphRec.GraphID,
			NodeID:          nodeRec.NodeID,
			GraphInstanceID: graphInstID,
			NodeAttemptID:   nodeAttemptID,
			OperationID:     opID,
			Attempt:         rs.run.AttemptNumber,
		},
		Data: map[string]any{
			"status":               "pending",
			"binding_digest":       bindingDigest,
			"arguments_digest":     argsDigest,
			"preview_digest":       previewDigest,
			"policy_digest":        e.cfg.PolicyDigest,
			"matched_rule_id":      "workflow_approve_gate",
			"expires_at":           expAt,
			"requesting_principal": rs.run.Principal,
		},
		CausationEventID: cause1,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.run.LastEventID = apEvID
	prevStatus := rs.run.Status
	rs.run.Status = "waiting_approval"
	rs.pendingApps[apID] = true
	approvalEvs := []store.EventEnvelope{apEv}
	if prevStatus != "waiting_approval" {
		seq2, cause2 := rs.nextSeqLocked()
		scEvID := e.uuids.NewUUIDv7()
		scEv := store.EventEnvelope{
			SchemaVersion:    wayfoundry.SpecVersion,
			EventID:          scEvID,
			RunID:            rs.run.RunID,
			Sequence:         seq2,
			OccurredAt:       reqAt,
			Type:             "run.status_changed",
			Subject:          store.EventSubject{Kind: "run", ID: rs.run.RunID},
			Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
			Data:             map[string]any{"from": prevStatus, "to": "waiting_approval", "attempt_id": rs.run.AttemptID},
			CausationEventID: cause2,
			CorrelationID:    rs.run.CorrelationID,
			Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
		}
		rs.run.LastEventID = scEvID
		approvalEvs = append(approvalEvs, scEv)
	}
	if na, ok := rs.nodeAttempts[nodeAttemptID]; ok {
		na.Status = "waiting_approval"
		rs.nodeAttempts[nodeAttemptID] = na
	}
	rs.graphStatuses[graphInstID] = "waiting_approval"
	runSnap := rs.run

	apRec := store.ApprovalRecord{
		SchemaVersion:       wayfoundry.SpecVersion,
		ApprovalID:          apID,
		RunID:               rs.run.RunID,
		RequestEventID:      apEvID,
		RequestedAt:         reqAt,
		ExpiresAt:           expAt,
		Environment:         e.cfg.Environment,
		RequestingPrincipal: rs.run.Principal,
		RequestedBy:         store.ApprovalRequester{GraphID: graphRec.GraphID, NodeID: nodeRec.NodeID},
		DefinitionDigest:    e.manifest.DefinitionDigest,
		BuildID:             e.manifest.BuildID,
		ConfigurationDigest: e.cfg.ConfigurationDigest,
		PolicyDigest:        e.cfg.PolicyDigest,
		MatchedRuleID:       "workflow_approve_gate",
		Proposal: store.ApprovalProposal{
			OperationID:     opID,
			ToolID:          fmt.Sprintf("%s/tool/workflow/approve/v1", e.manifest.ApplicationID),
			Effects:         []string{"pure"},
			ResourceScopes:  []string{"workflow:" + rs.run.RunID},
			Arguments:       map[string]any{},
			ArgumentsDigest: argsDigest,
			Preview:         previewObj,
			PreviewDigest:   previewDigest,
			Summary:         summary,
		},
		BindingDigest:  bindingDigest,
		Status:         "pending",
		NodeAttemptID:  nodeAttemptID,
		IsWorkflowGate: true,
	}

	createErr := e.store.CreateApproval(apRec, rs.ownerEpoch, approvalEvs, &runSnap, nil)
	rs.mu.Unlock()
	if createErr != nil {
		return nodeStepResult{}, nil, createErr
	}
	_ = e.commitCheckpoint(rs)
	return nodeStepResult{}, &errApprovalPaused{ApprovalID: apID, ApprovalIDs: []string{apID}}, nil
}

// executeParallelRegion runs isolated branches concurrently (bounded by run concurrency),
// persists per-branch completion states in L2 checkpoints so settled branches are never re-executed on resume,
// proves disjoint scopes for mutating branches, and calls Join in declaration order (WF-FLOW-005, WF-DSL-011, WF-SCHEDULE-003).
func (e *Engine) executeParallelRegion(
	ctx context.Context,
	rs *runState,
	graphRec manifest.GraphRecord,
	graphSpec cap.GraphExecSpec,
	graphInstID string,
	pgRec manifest.ParallelGroupRecord,
	nodeByID map[string]manifest.NodeRecord,
	nodeOrdByID map[string]int64,
	outEdges map[string][]manifest.EdgeRecord,
	baseStateJSON []byte,
	resumeCP *store.Checkpoint,
	isResume bool,
) ([]byte, graphOutcome, *errApprovalPaused, error) {
	baseDigest := canon.DigestBytes(baseStateJSON)

	if !isResume {
		// Emit edge.traversed from fork -> each branch entry in declaration order
		for _, brID := range pgRec.BranchEntryNodes {
			for _, ed := range outEdges[pgRec.ForkNode] {
				if ed.To == brID {
					if err := e.emitEdgeTraversed(rs, graphRec, graphInstID, ed); err != nil {
						return nil, graphOutcome{}, nil, err
					}
					break
				}
			}
		}
		rs.mu.Lock()
		active := make(map[string]bool, len(pgRec.BranchEntryNodes))
		for _, brID := range pgRec.BranchEntryNodes {
			active[brID] = true
		}
		rs.activeNodes[graphInstID] = active
		rs.mu.Unlock()
		if err := e.commitCheckpoint(rs); err != nil {
			return nil, graphOutcome{}, nil, err
		}
	}

	guard := &concurrentScopeGuard{
		allowMutate:  pgRec.EffectMode == "declared_independent",
		branchScopes: make(map[int][]string),
	}

	n := len(pgRec.BranchEntryNodes)
	results := make([]cap.BranchExecInput, n)
	settled := make([]bool, n)
	resumeAttemptIDs := make([]string, n)
	resumeStarted := make([]bool, n)

	// On resume, restore already-settled branches from checkpoint NodeAttempts and rehydrate disjoint scope guard.
	if isResume && resumeCP != nil {
		var ops []store.OperationRecord
		opsLoaded := false
		rs.mu.Lock()
		forkCauseID := rs.run.LastEventID
		for i := range pgRec.BranchEntryNodes {
			if settled[i] {
				continue
			}
			if resumeAttemptIDs[i] == "" {
				resumeAttemptIDs[i] = e.uuids.NewUUIDv7()
			}
			if forkCauseID != "" {
				rs.nodeCause[resumeAttemptIDs[i]] = forkCauseID
			}
		}
		rs.mu.Unlock()

		for i, branchNodeID := range pgRec.BranchEntryNodes {
			var matched *store.NodeAttemptSnap
			for j := range resumeCP.Scheduler.NodeAttempts {
				na := &resumeCP.Scheduler.NodeAttempts[j]
				if na.GraphInstanceID == graphInstID &&
					na.NodeID == branchNodeID &&
					na.InputStateDigest == baseDigest &&
					hasParallelOrdinal(na.ScheduleKey.IterationPath, int64(i)) {
					if matched == nil || na.AttemptNumber >= matched.AttemptNumber {
						matched = na
					}
				}
			}
			if matched != nil && isTerminalNodeStatus(matched.Status) {
				stateBytes := restoreBranchStateJSON(matched.ResultState)
				results[i] = cap.BranchExecInput{
					Ordinal:   i,
					Key:       manifest.NodeShortName(branchNodeID),
					Status:    matched.Status,
					StateJSON: stateBytes,
					HasState:  matched.Status == "succeeded" && len(stateBytes) > 0,
					Failure:   matched.Failure,
				}
				settled[i] = true
				if !opsLoaded {
					ops, _ = e.store.ListOperations(rs.run.RunID)
					opsLoaded = true
				}
				rehydrateBranchScopes(guard, i, matched.NodeAttemptID, ops)
				rs.mu.Lock()
				delete(rs.activeNodes[graphInstID], branchNodeID)
				rs.mu.Unlock()
				continue
			}
			if matched != nil && (matched.Status == "running" || matched.Status == "waiting_approval") {
				resumeAttemptIDs[i] = matched.NodeAttemptID
				resumeStarted[i] = true
			} else if matched != nil && matched.Status == "ready" {
				resumeAttemptIDs[i] = matched.NodeAttemptID
				resumeStarted[i] = false
			} else if openID := e.findOpenNodeAttempt(rs.run.RunID, resumeCP.AfterSequence, graphInstID, branchNodeID); openID != "" {
				resumeAttemptIDs[i] = openID
				resumeStarted[i] = true
			}
		}
	}

	var pausedList []*errApprovalPaused
	var errList []error
	var mu sync.Mutex
	var wg sync.WaitGroup

	rs.mu.Lock()
	forkCauseID := rs.run.LastEventID
	for i := range pgRec.BranchEntryNodes {
		if settled[i] {
			continue
		}
		if resumeAttemptIDs[i] == "" {
			resumeAttemptIDs[i] = e.uuids.NewUUIDv7()
		}
		if forkCauseID != "" {
			rs.nodeCause[resumeAttemptIDs[i]] = forkCauseID
		}
	}
	rs.mu.Unlock()

	for i, branchNodeID := range pgRec.BranchEntryNodes {
		if settled[i] {
			continue
		}
		wg.Add(1)
		go func(idx int, bNodeID string) {
			defer wg.Done()
			bRec := nodeByID[bNodeID]
			ord := int64(idx)
			iterPath := []store.IterationFrame{{Kind: "parallel", Ordinal: &ord}}
			// Isolated copy of base state (WF-STATE-005)
			baseCopy := make([]byte, len(baseStateJSON))
			copy(baseCopy, baseStateJSON)
			res, paused, err := e.executeSingleNode(
				ctx, rs, graphRec, graphSpec, graphInstID, bRec, nodeOrdByID[bNodeID],
				baseCopy, resumeAttemptIDs[idx], resumeStarted[idx], guard, idx, iterPath, true, resumeCP,
			)
			mu.Lock()
			if paused != nil {
				pausedList = append(pausedList, paused)
				mu.Unlock()
				return
			}
			if err != nil {
				errList = append(errList, err)
				mu.Unlock()
				return
			}
			results[idx] = cap.BranchExecInput{
				Ordinal:   idx,
				Key:       manifest.NodeShortName(bNodeID),
				Status:    res.Status,
				StateJSON: res.StateJSON,
				HasState:  res.Status == "succeeded" && len(res.StateJSON) > 0,
				Failure:   res.Failure,
			}
			mu.Unlock()
			// Persist settled branch immediately so a later sibling pause/crash never re-executes this branch.
			if cpErr := e.commitCheckpoint(rs); cpErr != nil {
				mu.Lock()
				errList = append(errList, cpErr)
				mu.Unlock()
			}
		}(i, branchNodeID)
	}
	wg.Wait()

	if len(pausedList) > 0 {
		merged := mergeApprovalPaused(pausedList)
		e.ensureWaitingApprovalStatus(rs, graphInstID, merged)
		return nil, graphOutcome{}, merged, nil
	}
	if len(errList) > 0 {
		return nil, graphOutcome{}, nil, errList[0]
	}

	// Enforce declared OnBranchOutcomes before entering Join (WF-AUTHOR-014, WF-AUTHOR-018).
	// When OnBranchOutcomes is omitted, only "succeeded" edges exist; any unhandled non-success outcome
	// propagates without invoking Join, preserving sealed partially_completed / outcome_unknown certainty.
	matchedEdges := make([]manifest.EdgeRecord, 0, len(pgRec.BranchEntryNodes))
	var unhandledOutcome *graphOutcome
	for i, branchNodeID := range pgRec.BranchEntryNodes {
		ed := findMatchingEdge(outEdges[branchNodeID], results[i].Status, "")
		if ed == nil {
			st := results[i].Status
			if st == "" || st == "succeeded" {
				st = "failed"
			}
			fail := results[i].Failure
			if fail == nil {
				fail = &cap.FailureData{
					Kind:    "bug",
					Code:    "PARALLEL_BRANCH_UNHANDLED",
					Message: fmt.Sprintf("parallel branch %s ended with unhandled status %q", manifest.NodeShortName(branchNodeID), st),
				}
			}
			if unhandledOutcome == nil || parallelOutcomeSeverity(st) > parallelOutcomeSeverity(unhandledOutcome.Status) {
				unhandledOutcome = &graphOutcome{Status: st, Failure: fail}
			}
			continue
		}
		matchedEdges = append(matchedEdges, *ed)
	}
	if unhandledOutcome != nil {
		return nil, *unhandledOutcome, nil, nil
	}

	// Emit branch->join edge.traversed events in deterministic declaration order (WF-SCHEDULE-003)
	for _, ed := range matchedEdges {
		if err := e.emitEdgeTraversed(rs, graphRec, graphInstID, ed); err != nil {
			return nil, graphOutcome{}, nil, err
		}
	}

	// Execute deterministic Join node
	return e.executeJoinNode(ctx, rs, graphRec, graphSpec, graphInstID, nodeByID[pgRec.JoinNode], baseStateJSON, results)
}

func parallelOutcomeSeverity(status string) int {
	switch status {
	case "outcome_unknown":
		return 3
	case "partially_completed":
		return 2
	case "failed":
		return 1
	default:
		return 0
	}
}

type persistedCollectionItem struct {
	Index int             `json:"index"`
	Key   string          `json:"key"`
	Item  json.RawMessage `json:"item"`
}

// executeCollectionRegion evaluates selector (or restores recorded items on resume), validates all keys nonempty & unique
// before starting any item, checkpoints per-item results so settled items are never re-executed on resume,
// runs isolated item handlers concurrently, and joins in selector order (WF-FLOW-005, WF-DSL-009, WF-AUTHOR-020..021).
func (e *Engine) executeCollectionRegion(
	ctx context.Context,
	rs *runState,
	graphRec manifest.GraphRecord,
	graphSpec cap.GraphExecSpec,
	graphInstID string,
	colRec manifest.CollectionRecord,
	nodeOrdByID map[string]int64,
	baseStateJSON []byte,
	resumeCP *store.Checkpoint,
) ([]byte, graphOutcome, *errApprovalPaused, error) {
	colSpec, ok := graphSpec.Collections[colRec.CollectionID]
	if !ok {
		return nil, graphOutcome{Status: "failed", Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "COLLECTION_SPEC_MISSING", Message: "collection spec missing"}}, nil, nil
	}

	nodeByID := make(map[string]manifest.NodeRecord, len(graphRec.Nodes))
	for _, n := range graphRec.Nodes {
		nodeByID[n.NodeID] = n
	}
	selNode := nodeByID[colRec.Selector]
	itemNode := nodeByID[colRec.Item]
	joinNode := nodeByID[colRec.Join]
	baseDigest := canon.DigestBytes(baseStateJSON)

	var items [][]byte
	var keys []string
	selectorRestored := false

	// Check if selector already settled in checkpoint so we never re-run RunSelect on resume.
	if resumeCP != nil {
		for j := len(resumeCP.Scheduler.NodeAttempts) - 1; j >= 0; j-- {
			na := &resumeCP.Scheduler.NodeAttempts[j]
			if na.GraphInstanceID == graphInstID &&
				na.NodeID == colRec.Selector &&
				na.InputStateDigest == baseDigest &&
				na.Status == "succeeded" &&
				na.ResultState != nil {
				rawList, merr := json.Marshal(na.ResultState.Value)
				if merr == nil {
					var persisted []persistedCollectionItem
					if uerr := json.Unmarshal(rawList, &persisted); uerr == nil {
						items = make([][]byte, len(persisted))
						keys = make([]string, len(persisted))
						for idx, pi := range persisted {
							items[idx] = []byte(pi.Item)
							keys[idx] = pi.Key
						}
						selectorRestored = true
						break
					}
				}
			}
		}
	}

	if !selectorRestored {
		selAttemptID := e.uuids.NewUUIDv7()
		selNow := canon.FormatTimestamp(e.clock.Now().UTC())
		nctxSel := &nodeCtx{
			ctx: ctx, eng: e, rs: rs, graphRec: graphRec, nodeRec: selNode,
			graphInstanceID: graphInstID, nodeAttemptID: selAttemptID,
		}

		var selErr error
		items, selErr = colSpec.RunSelect(nctxSel, baseStateJSON)
		if selErr != nil {
			r := interpretHandlerError(selErr, false)
			return nil, graphOutcome{Status: r.Status, Failure: r.Failure}, nil, nil
		}
		if int64(len(items)) > colRec.MaxItems {
			return nil, graphOutcome{
				Status:  "failed",
				Failure: &cap.FailureData{Kind: "validation", Code: "COLLECTION_MAX_EXCEEDED", Message: fmt.Sprintf("collection %q returned %d items > max %d", colRec.CollectionID, len(items), colRec.MaxItems)},
			}, nil, nil
		}

		// Validate ALL keys nonempty and unique BEFORE starting any item (WF-DSL-009, WF-AUTHOR-020)
		keys = make([]string, len(items))
		seenKeys := make(map[string]bool, len(items))
		persisted := make([]persistedCollectionItem, len(items))
		for i, it := range items {
			k, kerr := colSpec.RunKey(it)
			if kerr != nil || k == "" {
				return nil, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "validation", Code: "COLLECTION_INVALID_KEY", Message: fmt.Sprintf("collection %q item %d has empty or invalid key", colRec.CollectionID, i)},
				}, nil, nil
			}
			if seenKeys[k] {
				return nil, graphOutcome{
					Status:  "failed",
					Failure: &cap.FailureData{Kind: "validation", Code: "COLLECTION_DUPLICATE_KEY", Message: fmt.Sprintf("collection %q has duplicate key %q", colRec.CollectionID, k)},
				}, nil, nil
			}
			seenKeys[k] = true
			keys[i] = k
			_, canonIt, derr := canon.DigestRawJSON(it)
			if derr != nil {
				canonIt = it
			}
			persisted[i] = persistedCollectionItem{
				Index: i,
				Key:   k,
				Item:  json.RawMessage(canonIt),
			}
		}

		persistedBytes, _ := json.Marshal(persisted)
		selDoneNow := canon.FormatTimestamp(e.clock.Now().UTC())
		rs.mu.Lock()
		selKey := graphInstID + "|" + colRec.Selector
		rs.attemptCounts[selKey]++
		selAttemptNum := rs.attemptCounts[selKey]
		dlCopy := rs.run.DeadlineAt
		rs.nodeAttempts[selAttemptID] = store.NodeAttemptSnap{
			NodeAttemptID:    selAttemptID,
			GraphInstanceID:  graphInstID,
			GraphID:          graphRec.GraphID,
			NodeID:           colRec.Selector,
			AttemptNumber:    selAttemptNum,
			Status:           "succeeded",
			ScheduleKey:      buildScheduleKeyLocked(rs, graphRec.GraphID, graphInstID, nodeOrdByID[colRec.Selector], selAttemptNum, nil),
			AcceptedAt:       selNow,
			StartedAt:        selNow,
			CompletedAt:      selDoneNow,
			DeadlineAt:       &dlCopy,
			InputStateDigest: baseDigest,
			ResultState:      e.buildStateSnapshot(graphRec, persistedBytes),
		}
		if rs.doneNodes[graphInstID] == nil {
			rs.doneNodes[graphInstID] = map[string]bool{}
		}
		rs.doneNodes[graphInstID][colRec.Selector] = true
		if len(items) > 0 {
			rs.activeNodes[graphInstID] = map[string]bool{colRec.Item: true}
		}
		rs.mu.Unlock()
		if len(items) > 0 {
			if err := e.commitCheckpoint(rs); err != nil {
				return nil, graphOutcome{}, nil, err
			}
		}
	}

	// Empty collection proceeds directly to join (WF-DSL-009, WF-AUTHOR-021)
	branchResults := make([]cap.BranchExecInput, len(items))
	if len(items) > 0 {
		guard := &concurrentScopeGuard{
			allowMutate:  colRec.EffectMode == "declared_independent",
			branchScopes: make(map[int][]string),
		}
		settled := make([]bool, len(items))
		resumeItemAttemptIDs := make([]string, len(items))
		resumeItemStarted := make([]bool, len(items))

		if resumeCP != nil {
			var ops []store.OperationRecord
			opsLoaded := false
			rs.mu.Lock()
			colForkCauseID := rs.run.LastEventID
			for i := range items {
				if settled[i] {
					continue
				}
				if resumeItemAttemptIDs[i] == "" {
					resumeItemAttemptIDs[i] = e.uuids.NewUUIDv7()
				}
				if colForkCauseID != "" {
					rs.nodeCause[resumeItemAttemptIDs[i]] = colForkCauseID
				}
			}
			rs.mu.Unlock()

			for i := range items {
				var matched *store.NodeAttemptSnap
				for j := range resumeCP.Scheduler.NodeAttempts {
					na := &resumeCP.Scheduler.NodeAttempts[j]
					if na.GraphInstanceID == graphInstID &&
						na.NodeID == colRec.Item &&
						na.InputStateDigest == baseDigest &&
						hasForeachFrame(na.ScheduleKey.IterationPath, keys[i], int64(i)) {
						if matched == nil || na.AttemptNumber >= matched.AttemptNumber {
							matched = na
						}
					}
				}
				if matched != nil && isTerminalNodeStatus(matched.Status) {
					stateBytes := restoreBranchStateJSON(matched.ResultState)
					branchResults[i] = cap.BranchExecInput{
						Ordinal:   i,
						Key:       keys[i],
						Status:    matched.Status,
						StateJSON: stateBytes,
						HasState:  matched.Status == "succeeded" && len(stateBytes) > 0,
						Failure:   matched.Failure,
					}
					settled[i] = true
					if !opsLoaded {
						ops, _ = e.store.ListOperations(rs.run.RunID)
						opsLoaded = true
					}
					rehydrateBranchScopes(guard, i, matched.NodeAttemptID, ops)
					continue
				}
				if matched != nil && (matched.Status == "running" || matched.Status == "waiting_approval") {
					resumeItemAttemptIDs[i] = matched.NodeAttemptID
					resumeItemStarted[i] = true
				}
			}
		}

		var mu sync.Mutex
		var wg sync.WaitGroup
		var pausedList []*errApprovalPaused
		var errList []error

		rs.mu.Lock()
		colForkCauseID := rs.run.LastEventID
		for i := range items {
			if settled[i] {
				continue
			}
			if resumeItemAttemptIDs[i] == "" {
				resumeItemAttemptIDs[i] = e.uuids.NewUUIDv7()
			}
			if colForkCauseID != "" {
				rs.nodeCause[resumeItemAttemptIDs[i]] = colForkCauseID
			}
		}
		rs.mu.Unlock()

		for i := range items {
			if settled[i] {
				continue
			}
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rs.sem <- struct{}{}
				defer func() { <-rs.sem }()

				idx64 := int64(idx)
				iterPath := []store.IterationFrame{{Kind: "foreach", Key: keys[idx], Index: &idx64}}
				isResumingItem := resumeItemAttemptIDs[idx] != "" && resumeItemStarted[idx]
				attemptID := resumeItemAttemptIDs[idx]
				itemNow := canon.FormatTimestamp(e.clock.Now().UTC())

				if !isResumingItem {
					if attemptID == "" {
						attemptID = e.uuids.NewUUIDv7()
					}
					rs.mu.Lock()
					if rs.run.BudgetUsed.TransitionsUsed >= rs.run.Limits.Transitions {
						rs.mu.Unlock()
						mu.Lock()
						branchResults[idx] = cap.BranchExecInput{
							Ordinal: idx, Key: keys[idx], Status: "failed",
							Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "TRANSITIONS_EXHAUSTED", Message: "transition budget exhausted"},
						}
						mu.Unlock()
						return
					}
					rs.run.BudgetUsed.TransitionsUsed++
					itemCountKey := fmt.Sprintf("%s|%s|foreach:%d:%s", graphInstID, colRec.Item, idx, keys[idx])
					rs.attemptCounts[itemCountKey]++
					attemptNum := rs.attemptCounts[itemCountKey]
					dlCopy := rs.run.DeadlineAt
					if rs.activeNodes[graphInstID] == nil {
						rs.activeNodes[graphInstID] = map[string]bool{}
					}
					rs.activeNodes[graphInstID][colRec.Item] = true
					rs.nodeAttempts[attemptID] = store.NodeAttemptSnap{
						NodeAttemptID:    attemptID,
						GraphInstanceID:  graphInstID,
						GraphID:          graphRec.GraphID,
						NodeID:           colRec.Item,
						AttemptNumber:    attemptNum,
						Status:           "running",
						ScheduleKey:      buildScheduleKeyLocked(rs, graphRec.GraphID, graphInstID, nodeOrdByID[colRec.Item], attemptNum, iterPath),
						AcceptedAt:       itemNow,
						StartedAt:        itemNow,
						DeadlineAt:       &dlCopy,
						InputStateDigest: baseDigest,
					}
					seqR, causeR := rs.nextSeqForNodeLocked(attemptID)
					evRID := e.uuids.NewUUIDv7()
					readyEv := store.EventEnvelope{
						SchemaVersion:    wayfoundry.SpecVersion,
						EventID:          evRID,
						RunID:            rs.run.RunID,
						Sequence:         seqR,
						OccurredAt:       itemNow,
						Type:             "node.ready",
						Subject:          store.EventSubject{Kind: "node", ID: colRec.Item},
						Execution:        store.EventExecution{GraphID: graphRec.GraphID, NodeID: colRec.Item, GraphInstanceID: graphInstID, NodeAttemptID: attemptID, Attempt: rs.run.AttemptNumber},
						Data:             map[string]any{"status": "ready"},
						CausationEventID: causeR,
						CorrelationID:    rs.run.CorrelationID,
						Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
					}
					rs.recordNodeEventLocked(attemptID, evRID)
					seqS, causeS := rs.nextSeqForNodeLocked(attemptID)
					evSID := e.uuids.NewUUIDv7()
					startEv := store.EventEnvelope{
						SchemaVersion:    wayfoundry.SpecVersion,
						EventID:          evSID,
						RunID:            rs.run.RunID,
						Sequence:         seqS,
						OccurredAt:       itemNow,
						Type:             "node.started",
						Subject:          store.EventSubject{Kind: "node", ID: colRec.Item},
						Execution:        store.EventExecution{GraphID: graphRec.GraphID, NodeID: colRec.Item, GraphInstanceID: graphInstID, NodeAttemptID: attemptID, Attempt: rs.run.AttemptNumber},
						Data:             map[string]any{"status": "running", "node_attempt": attemptNum, "item_key": keys[idx]},
						CausationEventID: causeS,
						CorrelationID:    rs.run.CorrelationID,
						Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
					}
					rs.recordNodeEventLocked(attemptID, evSID)
					runSnap := rs.run
					serr := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{readyEv, startEv}, nil)
					rs.mu.Unlock()
					if serr != nil {
						mu.Lock()
						errList = append(errList, serr)
						mu.Unlock()
						return
					}
				} else {
					rs.mu.Lock()
					if rs.activeNodes[graphInstID] == nil {
						rs.activeNodes[graphInstID] = map[string]bool{}
					}
					rs.activeNodes[graphInstID][colRec.Item] = true
					if na, ok := rs.nodeAttempts[attemptID]; ok {
						na.Status = "running"
						rs.nodeAttempts[attemptID] = na
					}
					rs.mu.Unlock()
				}

				baseCopy := make([]byte, len(baseStateJSON))
				copy(baseCopy, baseStateJSON)
				itemCtx := &nodeCtx{
					ctx: ctx, eng: e, rs: rs, graphRec: graphRec, nodeRec: itemNode,
					graphInstanceID: graphInstID, nodeAttemptID: attemptID,
					allowTools:     graphRec.Category != "orchestrator",
					allowModels:    itemNode.Kind == "model",
					allowArtifacts: true,
					allowClockRand: true,
					scopeGuard:     guard,
					branchOrd:      idx,
				}
				outBytes, ierr := safeCall(func() ([]byte, error) {
					return colSpec.RunItem(itemCtx, baseCopy, items[idx], keys[idx], idx)
				})
				if itemCtx.crashErr != nil {
					mu.Lock()
					errList = append(errList, itemCtx.crashErr)
					mu.Unlock()
					return
				}
				if itemCtx.pausedApproval != nil {
					mu.Lock()
					pausedList = append(pausedList, itemCtx.pausedApproval)
					mu.Unlock()
					return
				}
				var res nodeStepResult
				if ierr != nil {
					res = interpretHandlerError(ierr, false)
				} else {
					res = e.validateAndWrapState(graphRec.StateSchema, outBytes)
				}

				if ferr := e.triggerFault("before_node_commit"); ferr != nil {
					mu.Lock()
					errList = append(errList, ferr)
					mu.Unlock()
					return
				}

				doneNow := canon.FormatTimestamp(e.clock.Now().UTC())
				rs.mu.Lock()
				seqC, causeC := rs.nextSeqForNodeLocked(attemptID)
				evCID := e.uuids.NewUUIDv7()
				compData := map[string]any{"status": res.Status, "item_key": keys[idx]}
				if res.Failure != nil {
					res.Failure.Message, _ = canon.RedactString(res.Failure.Message)
					compData["failure"] = res.Failure
				}
				compEv := store.EventEnvelope{
					SchemaVersion:    wayfoundry.SpecVersion,
					EventID:          evCID,
					RunID:            rs.run.RunID,
					Sequence:         seqC,
					OccurredAt:       doneNow,
					Type:             "node.completed",
					Subject:          store.EventSubject{Kind: "node", ID: colRec.Item},
					Execution:        store.EventExecution{GraphID: graphRec.GraphID, NodeID: colRec.Item, GraphInstanceID: graphInstID, NodeAttemptID: attemptID, Attempt: rs.run.AttemptNumber},
					Data:             compData,
					CausationEventID: causeC,
					CorrelationID:    rs.run.CorrelationID,
					Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
				}
				rs.recordNodeEventLocked(attemptID, evCID)
				if na, ok := rs.nodeAttempts[attemptID]; ok {
					na.Status = res.Status
					na.CompletedAt = doneNow
					if (res.Status == "succeeded" || res.Status == "partially_completed") && len(res.StateJSON) > 0 {
						na.ResultState = e.buildStateSnapshot(graphRec, res.StateJSON)
					} else {
						na.ResultState = nil
					}
					if res.Status == "failed" || res.Status == "partially_completed" || res.Status == "outcome_unknown" {
						na.Failure = res.Failure
					} else {
						na.Failure = nil
					}
					rs.nodeAttempts[attemptID] = na
				}
				runSnap := rs.run
				cerr := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{compEv}, nil)
				rs.mu.Unlock()
				if cerr != nil {
					mu.Lock()
					errList = append(errList, cerr)
					mu.Unlock()
					return
				}

				mu.Lock()
				branchResults[idx] = cap.BranchExecInput{
					Ordinal:   idx,
					Key:       keys[idx],
					Status:    res.Status,
					StateJSON: res.StateJSON,
					HasState:  res.Status == "succeeded" && len(res.StateJSON) > 0,
					Failure:   res.Failure,
				}
				mu.Unlock()

				if cpErr := e.commitCheckpoint(rs); cpErr != nil {
					mu.Lock()
					errList = append(errList, cpErr)
					mu.Unlock()
				}
			}(i)
		}
		wg.Wait()
		if len(pausedList) > 0 {
			merged := mergeApprovalPaused(pausedList)
			e.ensureWaitingApprovalStatus(rs, graphInstID, merged)
			return nil, graphOutcome{}, merged, nil
		}
		if len(errList) > 0 {
			return nil, graphOutcome{}, nil, errList[0]
		}
	}

	rs.mu.Lock()
	delete(rs.activeNodes[graphInstID], colRec.Item)
	rs.mu.Unlock()

	// Enforce declared OnBranchOutcomes fail-closed before entering Join (matching flow.Parallel).
	// When OnBranchOutcomes is omitted, only "succeeded" item outcomes route to Join.
	allowedOutcomes := colRec.BranchOutcomes
	if len(allowedOutcomes) == 0 && len(colSpec.BranchOutcomes) > 0 {
		allowedOutcomes = colSpec.BranchOutcomes
	}
	if len(allowedOutcomes) == 0 {
		allowedOutcomes = []string{"succeeded"}
	}
	allowedSet := make(map[string]bool, len(allowedOutcomes))
	for _, o := range allowedOutcomes {
		allowedSet[o] = true
	}
	var unhandledOutcome *graphOutcome
	for i := range branchResults {
		st := branchResults[i].Status
		if allowedSet[st] {
			continue
		}
		if st == "" || st == "succeeded" {
			st = "failed"
		}
		fail := branchResults[i].Failure
		if fail == nil {
			fail = &cap.FailureData{
				Kind:    "bug",
				Code:    "COLLECTION_ITEM_UNHANDLED",
				Message: fmt.Sprintf("collection %s item %q ended with unhandled status %q", colRec.CollectionID, branchResults[i].Key, st),
			}
		}
		if unhandledOutcome == nil || parallelOutcomeSeverity(st) > parallelOutcomeSeverity(unhandledOutcome.Status) {
			unhandledOutcome = &graphOutcome{Status: st, Failure: fail}
		}
	}
	if unhandledOutcome != nil {
		return nil, *unhandledOutcome, nil, nil
	}

	return e.executeJoinNode(ctx, rs, graphRec, graphSpec, graphInstID, joinNode, baseStateJSON, branchResults)
}

func (e *Engine) executeJoinNode(
	ctx context.Context,
	rs *runState,
	graphRec manifest.GraphRecord,
	graphSpec cap.GraphExecSpec,
	graphInstID string,
	joinNode manifest.NodeRecord,
	baseStateJSON []byte,
	branches []cap.BranchExecInput,
) ([]byte, graphOutcome, *errApprovalPaused, error) {
	shortName := manifest.NodeShortName(joinNode.NodeID)
	nodeSpec, ok := graphSpec.Nodes[shortName]
	if !ok || nodeSpec.RunJoin == nil {
		return nil, graphOutcome{Status: "failed", Failure: &cap.FailureData{Kind: "incompatible_definition", Code: "JOIN_HANDLER_MISSING", Message: "join handler missing"}}, nil, nil
	}

	attemptID := e.uuids.NewUUIDv7()
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	rs.mu.Lock()
	if e.clock.Now().UTC().After(rs.deadline) {
		rs.mu.Unlock()
		return nil, graphOutcome{Status: "failed", Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "WALL_CLOCK_EXHAUSTED", Message: "wall-clock budget exhausted"}}, nil, nil
	}
	if rs.run.BudgetUsed.TransitionsUsed >= rs.run.Limits.Transitions {
		rs.mu.Unlock()
		return nil, graphOutcome{Status: "failed", Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "TRANSITIONS_EXHAUSTED", Message: "transition budget exhausted"}}, nil, nil
	}
	rs.run.BudgetUsed.TransitionsUsed++
	seqR, causeR := rs.nextSeqForNodeLocked(attemptID)
	evRID := e.uuids.NewUUIDv7()
	readyEv := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          evRID,
		RunID:            rs.run.RunID,
		Sequence:         seqR,
		OccurredAt:       nowStr,
		Type:             "node.ready",
		Subject:          store.EventSubject{Kind: "node", ID: joinNode.NodeID},
		Execution:        store.EventExecution{GraphID: graphRec.GraphID, NodeID: joinNode.NodeID, GraphInstanceID: graphInstID, NodeAttemptID: attemptID, Attempt: rs.run.AttemptNumber},
		Data:             map[string]any{"status": "ready"},
		CausationEventID: causeR,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.recordNodeEventLocked(attemptID, evRID)
	joinKey := graphInstID + "|" + joinNode.NodeID
	rs.attemptCounts[joinKey]++
	joinAttempt := rs.attemptCounts[joinKey]
	seq1, cause1 := rs.nextSeqForNodeLocked(attemptID)
	ev1ID := e.uuids.NewUUIDv7()
	ev1 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev1ID,
		RunID:            rs.run.RunID,
		Sequence:         seq1,
		OccurredAt:       nowStr,
		Type:             "node.started",
		Subject:          store.EventSubject{Kind: "node", ID: joinNode.NodeID},
		Execution:        store.EventExecution{GraphID: graphRec.GraphID, NodeID: joinNode.NodeID, GraphInstanceID: graphInstID, NodeAttemptID: attemptID, Attempt: rs.run.AttemptNumber},
		Data:             map[string]any{"status": "running", "node_attempt": joinAttempt},
		CausationEventID: cause1,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.recordNodeEventLocked(attemptID, ev1ID)
	runSnap := rs.run
	err := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{readyEv, ev1}, nil)
	rs.mu.Unlock()
	if err != nil {
		return nil, graphOutcome{}, nil, err
	}

	jctx := &nodeCtx{
		ctx: ctx, eng: e, rs: rs, graphRec: graphRec, nodeRec: joinNode,
		graphInstanceID: graphInstID, nodeAttemptID: attemptID,
	}
	outRaw, jerr := safeCall(func() ([]byte, error) { return nodeSpec.RunJoin(jctx, baseStateJSON, branches) })
	var res nodeStepResult
	if jerr != nil {
		res = interpretHandlerError(jerr, false)
	} else {
		res = e.validateAndWrapState(graphRec.StateSchema, outRaw)
	}

	doneNow := canon.FormatTimestamp(e.clock.Now().UTC())
	rs.mu.Lock()
	seq2, cause2 := rs.nextSeqForNodeLocked(attemptID)
	ev2ID := e.uuids.NewUUIDv7()
	compData := map[string]any{"status": res.Status}
	if res.Failure != nil {
		compData["failure"] = res.Failure
	}
	ev2 := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          ev2ID,
		RunID:            rs.run.RunID,
		Sequence:         seq2,
		OccurredAt:       doneNow,
		Type:             "node.completed",
		Subject:          store.EventSubject{Kind: "node", ID: joinNode.NodeID},
		Execution:        store.EventExecution{GraphID: graphRec.GraphID, NodeID: joinNode.NodeID, GraphInstanceID: graphInstID, NodeAttemptID: attemptID, Attempt: rs.run.AttemptNumber},
		Data:             compData,
		CausationEventID: cause2,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.run.LastEventID = ev2ID
	rs.doneNodes[graphInstID][joinNode.NodeID] = true
	runSnap = rs.run
	if jerr := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{ev2}, nil); jerr != nil {
		rs.mu.Unlock()
		return nil, graphOutcome{}, nil, jerr
	}
	rs.mu.Unlock()

	if res.Status != "succeeded" {
		return nil, graphOutcome{Status: res.Status, Failure: res.Failure}, nil, nil
	}
	return res.StateJSON, graphOutcome{Status: "succeeded"}, nil, nil
}

func (e *Engine) completeGraph(rs *runState, graphRec manifest.GraphRecord, graphInstID string, out graphOutcome) graphOutcome {
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	rs.mu.Lock()
	rs.graphStatuses[graphInstID] = out.Status
	rs.activeNodes[graphInstID] = map[string]bool{}
	seq, cause := rs.nextSeqLocked()
	evID := e.uuids.NewUUIDv7()
	data := map[string]any{"status": out.Status}
	if out.Failure != nil {
		data["failure"] = out.Failure
	}
	ev := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          evID,
		RunID:            rs.run.RunID,
		Sequence:         seq,
		OccurredAt:       nowStr,
		Type:             "graph.completed",
		Subject:          store.EventSubject{Kind: "graph", ID: graphRec.GraphID},
		Execution:        store.EventExecution{GraphID: graphRec.GraphID, GraphInstanceID: graphInstID, Attempt: rs.run.AttemptNumber},
		Data:             data,
		CausationEventID: cause,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.run.LastEventID = evID
	runSnap := rs.run
	_ = e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{ev}, nil)
	rs.mu.Unlock()
	return out
}

func (e *Engine) emitEdgeTraversed(rs *runState, graphRec manifest.GraphRecord, graphInstID string, ed manifest.EdgeRecord) error {
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	rs.mu.Lock()
	seq, cause := rs.nextSeqLocked()
	evID := e.uuids.NewUUIDv7()
	data := map[string]any{
		"on":      ed.On,
		"from":    ed.From,
		"to":      ed.To,
		"edge_id": ed.EdgeID,
	}
	if ed.On == "route" {
		data["route_key"] = ed.RouteKey
	}
	ev := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          evID,
		RunID:            rs.run.RunID,
		Sequence:         seq,
		OccurredAt:       nowStr,
		Type:             "edge.traversed",
		Subject:          store.EventSubject{Kind: "edge", ID: ed.EdgeID},
		Execution:        store.EventExecution{GraphID: graphRec.GraphID, GraphInstanceID: graphInstID, Attempt: rs.run.AttemptNumber},
		Data:             data,
		CausationEventID: cause,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.run.LastEventID = evID
	runSnap := rs.run
	err := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{ev}, nil)
	rs.mu.Unlock()
	return err
}

// commitCheckpoint builds a verified snapshot with snapshot_digest and commits it atomically with checkpoint.committed (WF-PERSIST-031..036).
func (e *Engine) commitCheckpoint(rs *runState) error {
	if e.cfg.Durability == "L1" {
		return nil
	}
	if err := e.triggerFault("before_checkpoint_commit"); err != nil {
		return err
	}
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	cpID := e.uuids.NewUUIDv7()

	rs.mu.Lock()
	positions := make([]store.GraphPosition, 0, len(rs.graphIDs))
	graphStates := make([]store.GraphStateEntry, 0, len(rs.graphIDs))
	pinsMap := make(map[string]string)

	instIDs := make([]string, 0, len(rs.graphIDs))
	for id := range rs.graphIDs {
		instIDs = append(instIDs, id)
	}
	sort.Strings(instIDs)

	for _, id := range instIDs {
		gid := rs.graphIDs[id]
		pinsMap[gid] = e.graphDefDigest(gid)
		active := make([]string, 0, len(rs.activeNodes[id]))
		for n := range rs.activeNodes[id] {
			active = append(active, n)
		}
		sort.Strings(active)
		done := make([]string, 0, len(rs.doneNodes[id]))
		for n := range rs.doneNodes[id] {
			done = append(done, n)
		}
		sort.Strings(done)
		positions = append(positions, store.GraphPosition{
			GraphInstanceID:       id,
			GraphID:               gid,
			ParentGraphInstanceID: rs.graphParents[id],
			Status:                rs.graphStatuses[id],
			ActiveNodeIDs:         active,
			CompletedNodeIDs:      done,
		})
		gRec, _ := e.manifest.FindGraph(gid)
		stBytes := rs.graphStates[id]
		if len(stBytes) == 0 {
			stBytes = []byte("{}")
		}
		var stVal any
		_ = json.Unmarshal(stBytes, &stVal)
		stDigest := canon.DigestBytes(stBytes)
		contractDigest := e.manifest.DefinitionDigest
		for _, c := range e.manifest.Contracts {
			if c.ContractID == gRec.StateSchema {
				contractDigest = c.Digest
				break
			}
		}
		graphStates = append(graphStates, store.GraphStateEntry{
			GraphInstanceID:     id,
			GraphID:             gid,
			StateContractID:     gRec.StateSchema,
			StateContractDigest: contractDigest,
			Encoding:            "canonical-json",
			Value:               stVal,
			StateDigest:         stDigest,
		})
	}

	pins := make([]store.DefinitionPin, 0, len(pinsMap))
	for gid, dig := range pinsMap {
		pins = append(pins, store.DefinitionPin{ID: gid, Digest: dig})
	}
	sort.Slice(pins, func(i, j int) bool { return pins[i].ID < pins[j].ID })

	var loopVisits []store.LoopVisitCounter
	for k, v := range rs.loopVisits {
		for idx := 0; idx < len(k); idx++ {
			if k[idx] == '|' {
				loopVisits = append(loopVisits, store.LoopVisitCounter{
					GraphInstanceID: k[:idx],
					LoopID:          k[idx+1:],
					Visits:          v,
				})
				break
			}
		}
	}
	if loopVisits == nil {
		loopVisits = []store.LoopVisitCounter{}
	}

	pendingIDs := make([]string, 0, len(rs.pendingApps))
	for id := range rs.pendingApps {
		pendingIDs = append(pendingIDs, id)
	}
	sort.Strings(pendingIDs)

	ops, _ := e.store.ListOperations(rs.run.RunID)
	effJournal := make([]store.EffectJournalEntry, 0, len(ops))
	for _, op := range ops {
		effJournal = append(effJournal, store.EffectJournalEntry{
			OperationID: op.OperationID,
			ToolID:      op.ToolID,
			Status:      op.Status,
			Attempt:     int64(op.Attempt),
		})
	}

	nodeAttemptSnaps := make([]store.NodeAttemptSnap, 0, len(rs.nodeAttempts))
	for _, na := range rs.nodeAttempts {
		if na.ScheduleKey.GraphCallPath == nil {
			na.ScheduleKey.GraphCallPath = []store.CallPathFrame{{GraphID: na.GraphID, CallNodeID: nil, InvocationPath: []store.IterationFrame{}}}
		}
		if na.ScheduleKey.IterationPath == nil {
			na.ScheduleKey.IterationPath = []store.IterationFrame{}
		}
		nodeAttemptSnaps = append(nodeAttemptSnaps, na)
	}
	sort.Slice(nodeAttemptSnaps, func(i, j int) bool {
		if nodeAttemptSnaps[i].GraphInstanceID != nodeAttemptSnaps[j].GraphInstanceID {
			return nodeAttemptSnaps[i].GraphInstanceID < nodeAttemptSnaps[j].GraphInstanceID
		}
		if nodeAttemptSnaps[i].AttemptNumber != nodeAttemptSnaps[j].AttemptNumber {
			return nodeAttemptSnaps[i].AttemptNumber < nodeAttemptSnaps[j].AttemptNumber
		}
		return nodeAttemptSnaps[i].NodeAttemptID < nodeAttemptSnaps[j].NodeAttemptID
	})

	readyWorkItems := make([]store.ReadyWorkItem, 0, len(rs.readyWork))
	for _, rw := range rs.readyWork {
		if rw.ScheduleKey.IterationPath == nil {
			rw.ScheduleKey.IterationPath = []store.IterationFrame{}
		}
		readyWorkItems = append(readyWorkItems, rw)
	}
	sort.Slice(readyWorkItems, func(i, j int) bool {
		if readyWorkItems[i].GraphInstanceID != readyWorkItems[j].GraphInstanceID {
			return readyWorkItems[i].GraphInstanceID < readyWorkItems[j].GraphInstanceID
		}
		if readyWorkItems[i].NodeID != readyWorkItems[j].NodeID {
			return readyWorkItems[i].NodeID < readyWorkItems[j].NodeID
		}
		return readyWorkItems[i].NodeAttemptID < readyWorkItems[j].NodeAttemptID
	})

	rs.run.BudgetUsed.WallClockMSUsed = computeWallClockMSUsed(rs.run, e.clock.Now().UTC())
	dlStr := rs.run.DeadlineAt
	cp := store.Checkpoint{
		SchemaVersion:       wayfoundry.SpecVersion,
		CheckpointID:        cpID,
		RunID:               rs.run.RunID,
		AttemptID:           rs.run.AttemptID,
		AfterSequence:       rs.run.LastSequence,
		LastEventID:         rs.run.LastEventID,
		CommittedAt:         nowStr,
		RunStatus:           rs.run.Status,
		DefinitionDigest:    e.manifest.DefinitionDigest,
		ConfigurationDigest: e.cfg.ConfigurationDigest,
		BuildID:             e.manifest.BuildID,
		DefinitionPins:      pins,
		Positions:           positions,
		GraphStates:         graphStates,
		Scheduler: store.SchedulerSnapshot{
			RunDeadlineAt: &dlStr,
			NodeAttempts:  nodeAttemptSnaps,
			ReadyWork:     readyWorkItems,
			LoopVisits:    loopVisits,
		},
		PendingApprovalIDs: pendingIDs,
		EffectJournal:      effJournal,
		Budget:             rs.run.BudgetUsed,
	}
	cp.SnapshotDigest = computeCheckpointDigest(cp)

	seq, cause := rs.nextSeqLocked()
	evID := e.uuids.NewUUIDv7()
	ev := store.EventEnvelope{
		SchemaVersion:    wayfoundry.SpecVersion,
		EventID:          evID,
		RunID:            rs.run.RunID,
		Sequence:         seq,
		OccurredAt:       nowStr,
		Type:             "checkpoint.committed",
		Subject:          store.EventSubject{Kind: "checkpoint", ID: cpID},
		Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
		Data:             map[string]any{"checkpoint_id": cpID, "run_status": rs.run.Status},
		CausationEventID: cause,
		CorrelationID:    rs.run.CorrelationID,
		Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
	}
	rs.run.LastEventID = evID
	runSnap := rs.run
	err := e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{ev}, &cp)
	rs.mu.Unlock()

	if err != nil {
		return err
	}
	return e.triggerFault("after_checkpoint_commit")
}

// computeCheckpointDigest hashes the canonical checkpoint object with snapshot_digest omitted (WF-PERSIST-032).
func computeCheckpointDigest(cp store.Checkpoint) string {
	cp.SnapshotDigest = ""
	raw, _ := json.Marshal(cp)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	delete(m, "snapshot_digest")
	d, _, _ := canon.DigestJSON(m)
	return d
}

func (e *Engine) validateAndWrapState(stateContractID string, raw []byte) nodeStepResult {
	_, canonState, err := canon.DigestRawJSON(raw)
	if err != nil {
		return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "validation", Code: "STATE_INVALID_JSON", Message: err.Error()}}
	}
	if int64(len(canonState)) > e.cfg.Limits.StateBytes {
		return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "budget_exhausted", Code: "STATE_BYTES_EXCEEDED", Message: "canonical state exceeds state_bytes ceiling"}}
	}
	if err := e.validateContract(stateContractID, canonState); err != nil {
		return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "validation", Code: "STATE_SCHEMA_FAILED", Message: err.Error()}}
	}
	return nodeStepResult{Status: "succeeded", StateJSON: canonState}
}

func computeWallClockMSUsed(run store.RunRecord, now time.Time) int64 {
	refStr := run.CreatedAt
	if run.StartedAt != nil && *run.StartedAt != "" {
		refStr = *run.StartedAt
	}
	if refStr == "" {
		return run.BudgetUsed.WallClockMSUsed
	}
	startT, err := time.Parse(time.RFC3339Nano, refStr)
	if err != nil {
		return run.BudgetUsed.WallClockMSUsed
	}
	ms := now.Sub(startT).Milliseconds()
	if ms < 0 {
		ms = 0
	}
	if ms < run.BudgetUsed.WallClockMSUsed {
		return run.BudgetUsed.WallClockMSUsed
	}
	return ms
}

func formatRecoveredPanic(r any) string {
	raw, _ := canon.RedactString(fmt.Sprint(r))
	raw = strings.TrimSpace(raw)
	if len(raw) > 256 {
		raw = raw[:256] + "..."
	}
	var pcs [16]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		fr, more := frames.Next()
		file := filepath.ToSlash(fr.File)
		if fr.File != "" &&
			!strings.Contains(file, "/runtime/") &&
			!strings.Contains(file, "/internal/engine/") &&
			!strings.Contains(file, "/wayfoundry/flow/") {
			if raw != "" {
				return fmt.Sprintf("%s (%s:%d)", raw, filepath.Base(fr.File), fr.Line)
			}
			return fmt.Sprintf("%s:%d", filepath.Base(fr.File), fr.Line)
		}
		if !more {
			break
		}
	}
	if raw != "" {
		return raw
	}
	return "unknown panic"
}

func safeCall(fn func() ([]byte, error)) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("handler panicked: %s", formatRecoveredPanic(r))
		}
	}()
	return fn()
}

// interpretHandlerError implements the exact 6-level error precedence in WF-AUTHOR-013.
func interpretHandlerError(err error, isFinish bool) nodeStepResult {
	// 1-3. Sealed errors (flow.Empty, flow.Fail, tool.Outcome.Err)
	var se *cap.SealedError
	if errors.As(err, &se) {
		switch se.Kind {
		case cap.SealedEmpty:
			if isFinish {
				return nodeStepResult{Status: "empty"}
			}
			return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "bug", Code: "EMPTY_OUTSIDE_FINISH", Message: "flow.Empty() is accepted only from a finish handler"}}
		case cap.SealedFail:
			return nodeStepResult{Status: "failed", Failure: se.Failure}
		case cap.SealedToolEmpty:
			return nodeStepResult{Status: "empty"}
		case cap.SealedToolPartial:
			return nodeStepResult{Status: "partially_completed", Failure: se.Failure}
		case cap.SealedToolFailed:
			return nodeStepResult{Status: "failed", Failure: se.Failure}
		case cap.SealedToolUnknown:
			if se.Failure != nil {
				se.Failure.Retryable = false
			}
			return nodeStepResult{Status: "outcome_unknown", Failure: se.Failure}
		}
	}
	// 4. Runtime CapabilityErr (model, artifact, clock, random)
	var ce *cap.CapabilityErr
	if errors.As(err, &ce) {
		f := ce.Fail
		return nodeStepResult{Status: "failed", Failure: &f}
	}
	// 5. context.Canceled / context.DeadlineExceeded
	if errors.Is(err, context.Canceled) {
		return nodeStepResult{Status: "cancelled"}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "timeout", Code: "DEADLINE_EXCEEDED", Message: "execution deadline exceeded", Retryable: true}}
	}
	// 6. Any other error is a redacted bug failure (WF-AUTHOR-013, WF-ERROR-006)
	msg, _ := canon.RedactString(err.Error())
	return nodeStepResult{Status: "failed", Failure: &cap.FailureData{Kind: "bug", Code: "HANDLER_ERROR", Message: msg, Retryable: false}}
}

func findMatchingEdge(edges []manifest.EdgeRecord, on, routeKey string) *manifest.EdgeRecord {
	for i := range edges {
		ed := &edges[i]
		if ed.On != on {
			continue
		}
		if on == "route" && ed.RouteKey != routeKey {
			continue
		}
		return ed
	}
	return nil
}

func buildGraphCallPathLocked(rs *runState, graphID string, parentInstanceID *string, callNodeID *string) []store.CallPathFrame {
	var path []store.CallPathFrame
	if parentInstanceID != nil {
		if parentPath, ok := rs.graphCallPaths[*parentInstanceID]; ok && len(parentPath) > 0 {
			path = append(path, parentPath...)
		} else if pgid, ok := rs.graphIDs[*parentInstanceID]; ok && pgid != "" {
			path = append(path, store.CallPathFrame{
				GraphID:        pgid,
				CallNodeID:     nil,
				InvocationPath: []store.IterationFrame{},
			})
		}
	}
	var cnPtr *string
	if callNodeID != nil && *callNodeID != "" {
		c := *callNodeID
		cnPtr = &c
	}
	path = append(path, store.CallPathFrame{
		GraphID:        graphID,
		CallNodeID:     cnPtr,
		InvocationPath: []store.IterationFrame{},
	})
	return path
}

func buildScheduleKeyLocked(rs *runState, graphID, graphInstID string, declOrd, attemptNum int64, iterPath []store.IterationFrame) store.ScheduleKey {
	if attemptNum < 1 {
		attemptNum = 1
	}
	path := rs.graphCallPaths[graphInstID]
	if len(path) == 0 {
		path = []store.CallPathFrame{{
			GraphID:        graphID,
			CallNodeID:     nil,
			InvocationPath: []store.IterationFrame{},
		}}
	} else {
		cp := make([]store.CallPathFrame, len(path))
		copy(cp, path)
		path = cp
	}
	ip := []store.IterationFrame{}
	if len(iterPath) > 0 {
		ip = make([]store.IterationFrame, len(iterPath))
		copy(ip, iterPath)
	}
	return store.ScheduleKey{
		GraphCallPath:      path,
		DeclarationOrdinal: declOrd,
		IterationPath:      ip,
		NodeAttemptNumber:  attemptNum,
	}
}

func (e *Engine) advanceAndCheckpointEdge(
	rs *runState,
	graphRec manifest.GraphRecord,
	graphInstID string,
	nextEdge manifest.EdgeRecord,
	nextDeclOrd int64,
	stateJSON []byte,
) error {
	readyNow := canon.FormatTimestamp(e.clock.Now().UTC())
	nextAttemptID := e.uuids.NewUUIDv7()
	rs.mu.Lock()
	rs.activeNodes[graphInstID] = map[string]bool{nextEdge.To: true}
	nextKeyStr := graphInstID + "|" + nextEdge.To
	rs.attemptCounts[nextKeyStr]++
	nextAttemptNum := rs.attemptCounts[nextKeyStr]
	nextSchedKey := buildScheduleKeyLocked(rs, graphRec.GraphID, graphInstID, nextDeclOrd, nextAttemptNum, nil)
	dlCopy := rs.run.DeadlineAt
	rs.readyWork[nextKeyStr] = store.ReadyWorkItem{
		NodeAttemptID:   nextAttemptID,
		GraphInstanceID: graphInstID,
		NodeID:          nextEdge.To,
		ScheduleKey:     nextSchedKey,
		EligibleAt:      readyNow,
	}
	rs.nodeAttempts[nextAttemptID] = store.NodeAttemptSnap{
		NodeAttemptID:    nextAttemptID,
		GraphInstanceID:  graphInstID,
		GraphID:          graphRec.GraphID,
		NodeID:           nextEdge.To,
		AttemptNumber:    nextAttemptNum,
		Status:           "ready",
		ScheduleKey:      nextSchedKey,
		AcceptedAt:       readyNow,
		DeadlineAt:       &dlCopy,
		InputStateDigest: canon.DigestBytes(stateJSON),
	}
	rs.mu.Unlock()
	if err := e.emitEdgeTraversed(rs, graphRec, graphInstID, nextEdge); err != nil {
		return err
	}
	return e.commitCheckpoint(rs)
}

func (e *Engine) ensureWaitingApprovalStatus(rs *runState, graphInstID string, paused *errApprovalPaused) {
	if paused == nil {
		return
	}
	nowStr := canon.FormatTimestamp(e.clock.Now().UTC())
	rs.mu.Lock()
	hasApprovals := len(paused.ApprovalIDs) > 0 || paused.ApprovalID != ""
	if hasApprovals {
		if len(paused.ApprovalIDs) > 0 {
			for _, id := range paused.ApprovalIDs {
				if id != "" {
					rs.pendingApps[id] = true
				}
			}
		} else if paused.ApprovalID != "" {
			rs.pendingApps[paused.ApprovalID] = true
		}
		rs.graphStatuses[graphInstID] = "waiting_approval"
		if paused.SuspendedOutage != nil {
			fCopy := *paused.SuspendedOutage
			rs.run.Failure = &fCopy
		}
		var evs []store.EventEnvelope
		if rs.run.Status != "waiting_approval" {
			prevStatus := rs.run.Status
			rs.run.Status = "waiting_approval"
			seq, cause := rs.nextSeqLocked()
			evID := e.uuids.NewUUIDv7()
			data := map[string]any{"from": prevStatus, "to": "waiting_approval", "attempt_id": rs.run.AttemptID}
			if paused.SuspendedOutage != nil {
				data["failure"] = paused.SuspendedOutage
			}
			evs = append(evs, store.EventEnvelope{
				SchemaVersion:    wayfoundry.SpecVersion,
				EventID:          evID,
				RunID:            rs.run.RunID,
				Sequence:         seq,
				OccurredAt:       nowStr,
				Type:             "run.status_changed",
				Subject:          store.EventSubject{Kind: "run", ID: rs.run.RunID},
				Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
				Data:             data,
				CausationEventID: cause,
				CorrelationID:    rs.run.CorrelationID,
				Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
			})
			rs.run.LastEventID = evID
			runSnap := rs.run
			_ = e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, evs, nil)
		} else if paused.SuspendedOutage != nil {
			runSnap := rs.run
			_ = e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, nil, nil)
		}
		rs.mu.Unlock()
		_ = e.commitCheckpoint(rs)
		return
	}

	// Recoverable dependency/model outage suspension (outage_policy: suspend).
	// Keep graph position status as "running" (per checkpoint schema) while marking the run "suspended".
	if paused.SuspendedOutage != nil {
		fCopy := *paused.SuspendedOutage
		rs.run.Failure = &fCopy
		if rs.run.Status != "suspended" {
			prevStatus := rs.run.Status
			rs.run.Status = "suspended"
			seq, cause := rs.nextSeqLocked()
			evID := e.uuids.NewUUIDv7()
			reason := paused.OutageReason
			if reason == "" {
				reason = "dependency_outage"
			}
			ev := store.EventEnvelope{
				SchemaVersion:    wayfoundry.SpecVersion,
				EventID:          evID,
				RunID:            rs.run.RunID,
				Sequence:         seq,
				OccurredAt:       nowStr,
				Type:             "run.status_changed",
				Subject:          store.EventSubject{Kind: "run", ID: rs.run.RunID},
				Execution:        store.EventExecution{GraphID: rs.run.GraphID, Attempt: rs.run.AttemptNumber},
				Data:             map[string]any{"from": prevStatus, "to": "suspended", "attempt_id": rs.run.AttemptID, "reason": reason, "failure": paused.SuspendedOutage},
				CausationEventID: cause,
				CorrelationID:    rs.run.CorrelationID,
				Redaction:        store.EventRedaction{Classification: "internal", RedactedFields: []string{}},
			}
			rs.run.LastEventID = evID
			runSnap := rs.run
			_ = e.store.UpdateRunAndAppendEvents(runSnap, rs.ownerEpoch, []store.EventEnvelope{ev}, nil)
		}
		rs.mu.Unlock()
		_ = e.commitCheckpoint(rs)
		return
	}
	rs.mu.Unlock()
}

func (e *Engine) buildStateSnapshot(graphRec manifest.GraphRecord, stateJSON []byte) *store.StateSnapshot {
	if len(stateJSON) == 0 {
		return nil
	}
	var stVal any
	if err := json.Unmarshal(stateJSON, &stVal); err != nil {
		return nil
	}
	contractDigest := e.manifest.DefinitionDigest
	for _, c := range e.manifest.Contracts {
		if c.ContractID == graphRec.StateSchema {
			contractDigest = c.Digest
			break
		}
	}
	return &store.StateSnapshot{
		StateContractID:     graphRec.StateSchema,
		StateContractDigest: contractDigest,
		Encoding:            "canonical-json",
		Value:               stVal,
		StateDigest:         canon.DigestBytes(stateJSON),
	}
}

func restoreBranchStateJSON(snap *store.StateSnapshot) []byte {
	if snap == nil || snap.Value == nil {
		return nil
	}
	b, err := canon.Marshal(snap.Value)
	if err != nil {
		b, _ = json.Marshal(snap.Value)
	}
	return b
}

func rehydrateBranchScopes(guard *concurrentScopeGuard, branchOrd int, nodeAttemptID string, ops []store.OperationRecord) {
	if guard == nil || nodeAttemptID == "" {
		return
	}
	for _, op := range ops {
		if op.NodeAttemptID == nodeAttemptID {
			_ = guard.claim(branchOrd, op.Effects, op.Scopes)
		}
	}
}

func hasParallelFrame(frames []store.IterationFrame) bool {
	for _, f := range frames {
		if f.Kind == "parallel" && f.Ordinal != nil {
			return true
		}
	}
	return false
}

func hasParallelOrdinal(frames []store.IterationFrame, ord int64) bool {
	for _, f := range frames {
		if f.Kind == "parallel" && f.Ordinal != nil && *f.Ordinal == ord {
			return true
		}
	}
	return false
}

func hasForeachFrame(frames []store.IterationFrame, key string, idx int64) bool {
	for _, f := range frames {
		if f.Kind == "foreach" && f.Index != nil && *f.Index == idx {
			if ks, ok := f.Key.(string); ok && ks == key {
				return true
			}
		}
	}
	return false
}

func isTerminalNodeStatus(status string) bool {
	switch status {
	case "succeeded", "empty", "failed", "partially_completed", "outcome_unknown", "skipped", "cancelled":
		return true
	default:
		return false
	}
}

func (e *Engine) findOpenNodeAttempt(runID string, afterSeq int64, graphInstID, nodeID string) string {
	evs, err := e.store.ListEvents(runID, afterSeq)
	if err != nil {
		return ""
	}
	openID := ""
	completed := make(map[string]bool)
	for _, ev := range evs {
		if ev.Execution.GraphInstanceID != graphInstID || ev.Execution.NodeID != nodeID {
			continue
		}
		switch ev.Type {
		case "node.started":
			if ev.Execution.NodeAttemptID != "" {
				openID = ev.Execution.NodeAttemptID
			}
		case "node.completed":
			if ev.Execution.NodeAttemptID != "" {
				completed[ev.Execution.NodeAttemptID] = true
			}
		}
	}
	if openID != "" && !completed[openID] {
		return openID
	}
	return ""
}

func (e *Engine) findOpenGraphInstance(runID, graphID string, parentInstanceID, callNodeID *string, claimed map[string]bool) string {
	evs, err := e.store.ListEvents(runID, 0)
	if err != nil {
		return ""
	}
	openID := ""
	completed := make(map[string]bool)
	for _, ev := range evs {
		if ev.Execution.GraphID != graphID {
			continue
		}
		switch ev.Type {
		case "graph.started":
			if claimed != nil && claimed[ev.Execution.GraphInstanceID] {
				continue
			}
			var evParent string
			if v, ok := ev.Data["parent_graph_instance_id"].(string); ok {
				evParent = v
			}
			sameParent := (parentInstanceID == nil && evParent == "") ||
				(parentInstanceID != nil && *parentInstanceID == evParent)
			if !sameParent || ev.Execution.GraphInstanceID == "" {
				continue
			}
			if callNodeID != nil && *callNodeID != "" {
				if evCall, ok := ev.Data["call_node_id"].(string); ok && evCall != "" && evCall != *callNodeID {
					continue
				}
			}
			openID = ev.Execution.GraphInstanceID
		case "graph.completed":
			if ev.Execution.GraphInstanceID != "" {
				completed[ev.Execution.GraphInstanceID] = true
			}
		}
	}
	if openID != "" && !completed[openID] {
		return openID
	}
	return ""
}
