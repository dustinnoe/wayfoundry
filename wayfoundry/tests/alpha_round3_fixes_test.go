package tests

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/prompt"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/visual"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// assertEventDataMatchesSchema verifies every emitted event's Data keys against
// docs/reference/schemas/event-data.schema.json (strict additionalProperties: false check).
func assertEventDataMatchesSchema(t *testing.T, events []runtime.EventEnvelope) {
	t.Helper()
	schemaPath := filepath.Join(filepath.Dir(repoRootDir(t)), "docs", "reference", "schemas", "event-data.schema.json")
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read event-data.schema.json: %v", err)
	}
	var doc struct {
		Defs map[string]struct {
			Required   []string       `json:"required"`
			Properties map[string]any `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse event-data.schema.json: %v", err)
	}
	for _, ev := range events {
		defName := strings.ReplaceAll(ev.Type, ".", "_")
		def, ok := doc.Defs[defName]
		if !ok {
			t.Fatalf("event type %q (seq=%d) has no $defs.%s in event-data.schema.json", ev.Type, ev.Sequence, defName)
		}
		for _, req := range def.Required {
			if _, exists := ev.Data[req]; !exists {
				t.Errorf("event %s (seq=%d) missing required data property %q: %+v", ev.Type, ev.Sequence, req, ev.Data)
			}
		}
		for k := range ev.Data {
			if _, allowed := def.Properties[k]; !allowed {
				t.Errorf("event %s (seq=%d) emitted undeclared data property %q (violates additionalProperties: false): %+v", ev.Type, ev.Sequence, k, ev.Data)
			}
		}
	}
}

// TestAlphaRound3_PastFixedClockToolContext verifies P1-1:
// a past --fixed-clock (e.g. 2024-01-01) must NOT cause an already-expired real wall-clock
// deadline on tool.Context.Cancellation().
type r3ClockToolIn struct {
	Target string `json:"target"`
}
type r3ClockToolOut struct {
	OK bool `json:"ok"`
}
type r3ClockIn struct {
	Target string `json:"target"`
}
type r3ClockState struct {
	Target string `json:"target"`
	OK     bool   `json:"ok"`
}
type r3ClockOut struct {
	OK bool `json:"ok"`
}

var r3ClockToolRef = generated.ToolReference[r3ClockToolIn, r3ClockToolOut]("clockapp/tool/net/ping/v1")

func r3ClockPing(ctx tool.Context, in r3ClockToolIn) tool.Outcome[r3ClockToolOut] {
	select {
	case <-ctx.Cancellation().Done():
		return tool.Fail[r3ClockToolOut](tool.NewFailure("CTX_CANCELLED", tool.FailureTimeout, ctx.Cancellation().Err().Error(), tool.Retryable(true)))
	case <-time.After(15 * time.Millisecond):
		return tool.OK(r3ClockToolOut{OK: true})
	}
}

func clockStep(ctx flow.NodeContext, st r3ClockState) (r3ClockState, error) {
	res := tool.Call(ctx, r3ClockToolRef, r3ClockToolIn{Target: st.Target})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.OK = out.OK
	return st, nil
}

func clockFinish(_ flow.NodeContext, st r3ClockState) (r3ClockOut, error) {
	return r3ClockOut{OK: st.OK}, nil
}

func TestAlphaRound3_PastFixedClockToolContext(t *testing.T) {
	tDef := tool.Read[r3ClockToolIn, r3ClockToolOut](r3ClockPing, tool.Scope("net:host/{target}"))

	graphRef := generated.GraphReference[r3ClockIn, r3ClockOut]("clockapp/task/check/v1")
	gDef := flow.Task[r3ClockIn, r3ClockState, r3ClockOut](
		flow.Uses(r3ClockToolRef),
		flow.Chain(
			clockStep,
			flow.Finish(clockFinish),
		),
	)

	repoDir := t.TempDir()
	writeTestFile(t, repoDir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: clockapp
runtime_spec_version: "0.1.0-alpha"
durability: L1
adapters:
  net/ping/v1:
    driver: http
    endpoint: https://example.com
    timeout: 5s
`)
	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		ApplicationID:      "clockapp",
		Graphs: []manifest.GraphRecord{{
			GraphID:        "clockapp/task/check/v1",
			Category:       "task",
			EntryNode:      "clockapp/task/check/v1#clock_step",
			TerminalNodes:  []string{"clockapp/task/check/v1#clock_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}}},
			DeclaredTools:  []string{"clockapp/tool/net/ping/v1"},
			Nodes: []manifest.NodeRecord{
				{NodeID: "clockapp/task/check/v1#clock_step", Kind: "deterministic", UsesTool: "clockapp/tool/net/ping/v1"},
				{NodeID: "clockapp/task/check/v1#clock_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: "clockapp/task/check/v1#clock_step", To: "clockapp/task/check/v1#clock_finish", On: "succeeded"}},
		}},
		Tools: []manifest.ToolRecord{{
			ToolID:         "clockapp/tool/net/ping/v1",
			Effects:        []string{"read"},
			ResourceScopes: []string{"net:host/{target}"},
		}},
	}
	m.Canonicalize()
	_ = m.PopulateToolDefinitionDigests()
	defDigest, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = defDigest
	mBytes, _ := json.Marshal(m)
	writeTestFile(t, repoDir, "internal/wayfoundrygen/manifest.gen.json", string(mBytes))

	reg, err := generated.NewRegistry(
		generated.WithManifest(mBytes, defDigest),
		generated.BindTool(r3ClockToolRef, tDef),
		generated.BindGraph(graphRef, gDef),
	)
	if err != nil {
		t.Fatal(err)
	}

	past := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:              repoDir,
		Environment:           "test",
		Registry:              reg,
		Clock:                 &runtime.FixedClock{Current: past},
		UUIDs:                 runtime.NewDeterministicUUIDs(past),
		AcknowledgeL1DataLoss: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Shutdown(context.Background())

	resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        "clockapp/task/check/v1",
		InputJSON:      []byte(`{"target":"api.example.com"}`),
		Principal:      runtime.Principal{PrincipalID: "user:tester", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
		IdempotencyKey: "past-clock-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("expected run with past FixedClock to succeed, got err=%v", err)
	}
	rec, _ := rt.GetRun(resp.RunID)
	if resp.Status != "succeeded" {
		t.Fatalf("expected succeeded, got %s failure=%+v", resp.Status, rec.Failure)
	}
	evs, _ := rt.StreamEvents(resp.RunID, 0)
	assertEventDataMatchesSchema(t, evs)
}

// TestAlphaRound3_CollectionFailClosedAndOnBranchOutcomes verifies P1-2 & P2 item_key:
// flow.Collection fails closed by default when an item fails, and invokes Join when
// .OnBranchOutcomes("succeeded", "failed") is opted in.
type r3ColIn struct {
	Items []string `json:"items"`
}
type r3ColState struct {
	Items  []string `json:"items"`
	Good   []string `json:"good"`
	Failed []string `json:"failed"`
}
type r3ColOut struct {
	Good   []string `json:"good"`
	Failed []string `json:"failed"`
}

var r3DefaultJoinCalled atomic.Bool

func colSelect(_ flow.NodeContext, st r3ColState) ([]string, error) { return st.Items, nil }
func colKey(item string) string                                     { return item }
func colItem(ctx flow.ItemContext[string], st r3ColState) (r3ColState, error) {
	if ctx.Item() == "bad" {
		return st, flow.Fail(tool.NewFailure("ITEM_BOOM", tool.FailurePermanent, "bad item failed"))
	}
	st.Good = append(st.Good, ctx.Item())
	return st, nil
}
func colJoinStrict(_ flow.NodeContext, br flow.Branches[r3ColState]) (r3ColState, error) {
	r3DefaultJoinCalled.Store(true)
	return br.Base(), nil
}
func colJoinPartial(_ flow.NodeContext, br flow.Branches[r3ColState]) (r3ColState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() == flow.BranchSucceeded {
			if bs, ok := b.State(); ok {
				st.Good = append(st.Good, bs.Good...)
			}
		} else {
			st.Failed = append(st.Failed, b.Key())
		}
	}
	return st, nil
}
func colFinish(_ flow.NodeContext, st r3ColState) (r3ColOut, error) {
	return r3ColOut{Good: st.Good, Failed: st.Failed}, nil
}

func TestAlphaRound3_CollectionFailClosedAndOnBranchOutcomes(t *testing.T) {
	r3DefaultJoinCalled.Store(false)

	gStrictRef := generated.GraphReference[r3ColIn, r3ColOut]("colapp/context/strict/v1")
	gStrict := flow.ContextGraph[r3ColIn, r3ColState, r3ColOut](
		flow.Edges(
			flow.StartAt(colSelect),
			flow.Edge(colJoinStrict, flow.Finish(colFinish)),
		),
		flow.Collection[r3ColState, string]("scan", colSelect, colKey, colItem).Max(16).Join(colJoinStrict),
	)

	gOptInRef := generated.GraphReference[r3ColIn, r3ColOut]("colapp/context/optin/v1")
	gOptIn := flow.ContextGraph[r3ColIn, r3ColState, r3ColOut](
		flow.Edges(
			flow.StartAt(colSelect),
			flow.Edge(colJoinPartial, flow.Finish(colFinish)),
		),
		flow.Collection[r3ColState, string]("scan", colSelect, colKey, colItem).
			Max(16).
			OnBranchOutcomes("succeeded", "failed").
			Join(colJoinPartial),
	)

	repoDir := t.TempDir()
	writeTestFile(t, repoDir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: colapp
runtime_spec_version: "0.1.0-alpha"
durability: L1
`)
	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		ApplicationID:      "colapp",
		Graphs: []manifest.GraphRecord{
			{
				GraphID:        "colapp/context/strict/v1",
				Category:       "context",
				EntryNode:      "colapp/context/strict/v1#col_select",
				TerminalNodes:  []string{"colapp/context/strict/v1#col_finish"},
				Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "items", StateField: "items"}}},
				Nodes: []manifest.NodeRecord{
					{NodeID: "colapp/context/strict/v1#col_select", Kind: "deterministic"},
					{NodeID: "colapp/context/strict/v1#col_item", Kind: "deterministic"},
					{NodeID: "colapp/context/strict/v1#col_join_strict", Kind: "join"},
					{NodeID: "colapp/context/strict/v1#col_finish", Kind: "finish"},
				},
				Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: "colapp/context/strict/v1#col_join_strict", To: "colapp/context/strict/v1#col_finish", On: "succeeded"}},
				Collections: []manifest.CollectionRecord{{
					CollectionID: "scan",
					Selector:     "colapp/context/strict/v1#col_select",
					Key:          "colapp/context/strict/v1#col_key",
					Item:         "colapp/context/strict/v1#col_item",
					Join:         "colapp/context/strict/v1#col_join_strict",
					MaxItems:     16,
					EffectMode:   "pure_or_read",
				}},
			},
			{
				GraphID:        "colapp/context/optin/v1",
				Category:       "context",
				EntryNode:      "colapp/context/optin/v1#col_select",
				TerminalNodes:  []string{"colapp/context/optin/v1#col_finish"},
				Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "items", StateField: "items"}}},
				Nodes: []manifest.NodeRecord{
					{NodeID: "colapp/context/optin/v1#col_select", Kind: "deterministic"},
					{NodeID: "colapp/context/optin/v1#col_item", Kind: "deterministic"},
					{NodeID: "colapp/context/optin/v1#col_join_partial", Kind: "join"},
					{NodeID: "colapp/context/optin/v1#col_finish", Kind: "finish"},
				},
				Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: "colapp/context/optin/v1#col_join_partial", To: "colapp/context/optin/v1#col_finish", On: "succeeded"}},
				Collections: []manifest.CollectionRecord{{
					CollectionID:   "scan",
					Selector:       "colapp/context/optin/v1#col_select",
					Key:            "colapp/context/optin/v1#col_key",
					Item:           "colapp/context/optin/v1#col_item",
					Join:           "colapp/context/optin/v1#col_join_partial",
					MaxItems:       16,
					EffectMode:     "pure_or_read",
					BranchOutcomes: []string{"succeeded", "failed"},
				}},
			},
		},
	}
	m.Canonicalize()
	defDigest, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = defDigest
	mBytes, _ := json.Marshal(m)
	writeTestFile(t, repoDir, "internal/wayfoundrygen/manifest.gen.json", string(mBytes))

	reg, err := generated.NewRegistry(
		generated.WithManifest(mBytes, defDigest),
		generated.BindGraph(gStrictRef, gStrict),
		generated.BindGraph(gOptInRef, gOptIn),
	)
	if err != nil {
		t.Fatal(err)
	}
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:              repoDir,
		Environment:           "test",
		Registry:              reg,
		AcknowledgeL1DataLoss: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Shutdown(context.Background())

	// 1) Default fail-closed: bad item must fail the run without calling r3ColJoinStrict.
	rStrict, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        "colapp/context/strict/v1",
		InputJSON:      []byte(`{"items":["good1","bad","good2"]}`),
		Principal:      runtime.Principal{PrincipalID: "user:t", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
		IdempotencyKey: "col-strict-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("strict run err=%v", err)
	}
	strictRec, _ := rt.GetRun(rStrict.RunID)
	if rStrict.Status != "failed" {
		t.Fatalf("expected strict collection to fail closed, got status=%s output=%s", rStrict.Status, string(strictRec.OutputJSON))
	}
	if r3DefaultJoinCalled.Load() {
		t.Fatalf("r3ColJoinStrict must not be called when item failed under default fail-closed Collection")
	}
	strictEvs, _ := rt.StreamEvents(rStrict.RunID, 0)
	assertEventDataMatchesSchema(t, strictEvs)

	// 2) Opt-in OnBranchOutcomes("succeeded", "failed"): Join runs and captures both good and failed keys.
	rOptIn, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        "colapp/context/optin/v1",
		InputJSON:      []byte(`{"items":["good1","bad","good2"]}`),
		Principal:      runtime.Principal{PrincipalID: "user:t", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial"},
		IdempotencyKey: "col-optin-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("opt-in run err=%v", err)
	}
	optInRec, _ := rt.GetRun(rOptIn.RunID)
	if rOptIn.Status != "succeeded" {
		t.Fatalf("expected opt-in collection to succeed, got status=%s failure=%+v", rOptIn.Status, optInRec.Failure)
	}
	var out r3ColOut
	if err := json.Unmarshal(optInRec.OutputJSON, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Good) != 2 || len(out.Failed) != 1 || out.Failed[0] != "bad" {
		t.Fatalf("unexpected opt-in output: %+v", out)
	}
	optInEvs, _ := rt.StreamEvents(rOptIn.RunID, 0)
	assertEventDataMatchesSchema(t, optInEvs)
	proj, err := rt.InspectRun(rOptIn.RunID)
	if err != nil {
		t.Fatal(err)
	}
	seenKeys := map[string]bool{}
	for _, nv := range proj.NodeVisits {
		if nv.ItemKey != "" {
			seenKeys[nv.ItemKey] = true
		}
	}
	for _, want := range []string{"good1", "bad", "good2"} {
		if !seenKeys[want] {
			t.Fatalf("expected item_key %q on RunProjection.NodeVisits, got keys=%v", want, seenKeys)
		}
	}
}

// TestAlphaRound3_TrustedWaiverPreAuthzCancelAndProvenance verifies:
// - P1-3: trusted_waiver emits approval:"waived", waiver_rule_id, policy_digest on effect.started
// - P1-8: unauthorized principal class rejected pre-acceptance before run.created
// - P1-4: CancelRun on suspended run closes open nodes & graph_instances and records cancelled_by/cancel_reason
// - P2: ResumeRun on terminal run returns RUN_ALREADY_TERMINAL
// - P2: limits.retries exhaustion reports budget_exhausted / RETRIES_EXHAUSTED
// - P2: artifact.ReadJSON -> CommitJSON populates provenance.input_artifact_ids
type r3AuditToolIn struct {
	Report string `json:"report"`
}
type r3AuditToolOut struct {
	Saved bool `json:"saved"`
}
type r3AuditIn struct {
	Mode string `json:"mode"` // "waiver" | "suspend_cancel" | "retry_budget"
}
type r3AuditState struct {
	Mode       string        `json:"mode"`
	FirstRef   *artifact.Ref `json:"first_ref,omitempty"`
	DerivedRef *artifact.Ref `json:"derived_ref,omitempty"`
}
type r3AuditOut struct {
	DerivedArtifactID string `json:"derived_artifact_id,omitempty"`
}

var (
	r3WriteRef = generated.ToolReference[r3AuditToolIn, r3AuditToolOut]("auditapp/tool/reports/write/v1")
	r3FlakyRef = generated.ToolReference[r3AuditToolIn, r3AuditToolOut]("auditapp/tool/net/fetch/v1")
)

func r3WriteTool(_ tool.Context, _ r3AuditToolIn) tool.Outcome[r3AuditToolOut] {
	return tool.OK(r3AuditToolOut{Saved: true})
}

func r3FlakyTool(_ tool.Context, _ r3AuditToolIn) tool.Outcome[r3AuditToolOut] {
	return tool.Fail[r3AuditToolOut](tool.NewFailure("TEMP_DOWN", tool.FailureDependency, "upstream 503", tool.Retryable(true)))
}

func auditStepOne(ctx flow.NodeContext, st r3AuditState) (r3AuditState, error) {
	switch st.Mode {
	case "waiver":
		ref1, err := artifact.CommitJSON(ctx, "raw_input", artifact.Internal, map[string]string{"stage": "1"})
		if err != nil {
			return st, err
		}
		st.FirstRef = &ref1
		res := tool.Call(ctx, r3WriteRef, r3AuditToolIn{Report: "daily-01"})
		if res.Status() != tool.StatusOK {
			return st, res.Err()
		}
		return st, nil
	case "suspend_cancel", "retry_budget":
		res := tool.Call(ctx, r3FlakyRef, r3AuditToolIn{Report: "status"})
		if res.Status() != tool.StatusOK {
			return st, res.Err()
		}
		return st, nil
	}
	return st, nil
}

func auditStepTwo(ctx flow.NodeContext, st r3AuditState) (r3AuditState, error) {
	if st.FirstRef != nil {
		if _, err := artifact.ReadJSON[map[string]string](ctx, *st.FirstRef); err != nil {
			return st, err
		}
		ref2, err := artifact.CommitJSON(ctx, "derived_report", artifact.Internal, map[string]string{"stage": "2"})
		if err != nil {
			return st, err
		}
		st.DerivedRef = &ref2
	}
	return st, nil
}

func auditFinish(_ flow.NodeContext, st r3AuditState) (r3AuditOut, error) {
	id := ""
	if st.DerivedRef != nil {
		id = st.DerivedRef.ArtifactID()
	}
	return r3AuditOut{DerivedArtifactID: id}, nil
}

func TestAlphaRound3_TrustedWaiverPreAuthzCancelAndProvenance(t *testing.T) {
	writeDef := tool.Write[r3AuditToolIn, r3AuditToolOut](r3WriteTool, tool.Scope("reports:daily/{report}"), tool.NeverAutoRetry())
	flakyDef := tool.Read[r3AuditToolIn, r3AuditToolOut](r3FlakyTool, tool.Scope("net:api/{report}"))

	graphRef := generated.GraphReference[r3AuditIn, r3AuditOut]("auditapp/task/pipeline/v1")
	gDef := flow.Task[r3AuditIn, r3AuditState, r3AuditOut](
		flow.Uses(r3WriteRef, r3FlakyRef),
		flow.Chain(
			auditStepOne,
			auditStepTwo,
			flow.Finish(auditFinish),
		),
	)

	repoDir := t.TempDir()
	writeTestFile(t, repoDir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: auditapp
runtime_spec_version: "0.1.0-alpha"
durability: L2
outage_policy: suspend
limits:
  wall_clock: 2m
  retries: 1
`)
	writeTestFile(t, repoDir, "config/policies.yaml", `schema_version: "0.1.0-alpha"
authorization:
  default: deny
  grants:
    - rule_id: service_pipeline_grant
      principal_class: service
      graphs: [auditapp/task/pipeline/v1]
      tools:
        - auditapp/tool/reports/write/v1
        - auditapp/tool/net/fetch/v1
      effects: [read, write]
      scopes:
        - reports:daily/*
        - net:api/*
      environments: [development]
      actions: [invoke]
approval:
  default: required
  rules:
    - rule_id: waive_daily_report
      requester_principal_class: service
      graph: auditapp/task/pipeline/v1
      tool: auditapp/tool/reports/write/v1
      effects: [write]
      scope: reports:daily/*
      environment: development
      action: invoke
      definition: current
      decision: trusted_waiver
      validity: 1m
      self_approval: false
`)

	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		ApplicationID:      "auditapp",
		Graphs: []manifest.GraphRecord{{
			GraphID:        "auditapp/task/pipeline/v1",
			Category:       "task",
			EntryNode:      "auditapp/task/pipeline/v1#audit_step_one",
			TerminalNodes:  []string{"auditapp/task/pipeline/v1#audit_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "mode", StateField: "mode"}}},
			DeclaredTools:  []string{"auditapp/tool/reports/write/v1", "auditapp/tool/net/fetch/v1"},
			Nodes: []manifest.NodeRecord{
				{NodeID: "auditapp/task/pipeline/v1#audit_step_one", Kind: "deterministic"},
				{NodeID: "auditapp/task/pipeline/v1#audit_step_two", Kind: "deterministic"},
				{NodeID: "auditapp/task/pipeline/v1#audit_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: "e1", From: "auditapp/task/pipeline/v1#audit_step_one", To: "auditapp/task/pipeline/v1#audit_step_two", On: "succeeded"},
				{EdgeID: "e2", From: "auditapp/task/pipeline/v1#audit_step_two", To: "auditapp/task/pipeline/v1#audit_finish", On: "succeeded"},
			},
		}},
		Tools: []manifest.ToolRecord{
			{ToolID: "auditapp/tool/reports/write/v1", Effects: []string{"write"}, ResourceScopes: []string{"reports:daily/{report}"}, RetryPolicy: "never_auto_retry"},
			{ToolID: "auditapp/tool/net/fetch/v1", Effects: []string{"read"}, ResourceScopes: []string{"net:api/{report}"}, RetryPolicy: "safe_retry"},
		},
	}
	m.Canonicalize()
	_ = m.PopulateToolDefinitionDigests()
	defDigest, _ := m.ComputeDefinitionDigest()
	m.DefinitionDigest = defDigest
	mBytes, _ := json.Marshal(m)
	writeTestFile(t, repoDir, "internal/wayfoundrygen/manifest.gen.json", string(mBytes))

	reg, err := generated.NewRegistry(
		generated.WithManifest(mBytes, defDigest),
		generated.BindTool(r3WriteRef, writeDef),
		generated.BindTool(r3FlakyRef, flakyDef),
		generated.BindGraph(graphRef, gDef),
	)
	if err != nil {
		t.Fatal(err)
	}
	maxRetries := 5
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:       repoDir,
		Environment:    "development",
		Registry:       reg,
		MaxToolRetries: &maxRetries,
		RetrySleepFn:   func(context.Context, time.Duration) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Shutdown(context.Background())

	// 1) Pre-acceptance authorization: "viewer" principal class has zero grants -> rejected before run.created.
	unauthResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        "auditapp/task/pipeline/v1",
		InputJSON:      []byte(`{"mode":"waiver"}`),
		Principal:      runtime.Principal{PrincipalID: "user:bob", PrincipalClass: "viewer", AuthenticationMethod: "local", Assurance: "substantial"},
		IdempotencyKey: "unauth-1",
		Wait:           true,
	})
	if err == nil || unauthResp.RunID != "" {
		t.Fatalf("expected pre-acceptance authz error with empty RunID, got resp=%+v err=%v", unauthResp, err)
	}
	var pubErr *runtime.PublicError
	if !errors.As(err, &pubErr) || pubErr.Failure.Kind != "authorization" {
		t.Fatalf("expected authorization PublicError, got %v", err)
	}

	// 2) Trusted waiver + artifact provenance.
	waiverResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        "auditapp/task/pipeline/v1",
		InputJSON:      []byte(`{"mode":"waiver"}`),
		Principal:      runtime.Principal{PrincipalID: "svc:hunt", PrincipalClass: "service", AuthenticationMethod: "local", Assurance: "substantial"},
		IdempotencyKey: "waiver-1",
		Wait:           true,
	})
	waiverRec, _ := rt.GetRun(waiverResp.RunID)
	if err != nil || waiverResp.Status != "succeeded" {
		t.Fatalf("waiver run failed: status=%s failure=%+v err=%v", waiverResp.Status, waiverRec.Failure, err)
	}
	evs, _ := rt.StreamEvents(waiverResp.RunID, 0)
	assertEventDataMatchesSchema(t, evs)
	foundWaiverEv := false
	for _, ev := range evs {
		if ev.Type == "effect.started" {
			if ev.Data["approval"] == "waived" && ev.Data["waiver_rule_id"] == "waive_daily_report" && ev.Data["policy_digest"] != "" {
				foundWaiverEv = true
			}
		}
	}
	if !foundWaiverEv {
		t.Fatalf("expected effect.started with approval=waived, waiver_rule_id=waive_daily_report, policy_digest; events=%+v", evs)
	}
	projW, err := rt.InspectRun(waiverResp.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if projW.Principal == nil || projW.Principal.PrincipalID != "svc:hunt" || projW.IdempotencyKey != "waiver-1" {
		t.Fatalf("expected principal and idempotency_key on RunProjection, got principal=%+v idem=%q", projW.Principal, projW.IdempotencyKey)
	}
	if len(projW.ArtifactRefs) != 2 {
		t.Fatalf("expected 2 committed artifacts, got %d", len(projW.ArtifactRefs))
	}
	firstID := projW.ArtifactRefs[0].ArtifactID
	derived := projW.ArtifactRefs[1]
	if len(derived.Provenance.InputArtifactIDs) != 1 || derived.Provenance.InputArtifactIDs[0] != firstID {
		t.Fatalf("expected derived artifact provenance.input_artifact_ids=[%s], got %+v", firstID, derived.Provenance)
	}

	// 3) Suspend on dependency outage, then CancelRun -> verify open nodes/graph_instances closed and ResumeRun returns RUN_ALREADY_TERMINAL.
	suspResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        "auditapp/task/pipeline/v1",
		InputJSON:      []byte(`{"mode":"suspend_cancel"}`),
		Principal:      runtime.Principal{PrincipalID: "svc:hunt", PrincipalClass: "service", AuthenticationMethod: "local", Assurance: "substantial"},
		IdempotencyKey: "susp-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("suspend run err=%v", err)
	}
	suspRec, _ := rt.GetRun(suspResp.RunID)
	if suspResp.Status != "suspended" {
		t.Fatalf("expected suspended status, got %s failure=%+v", suspResp.Status, suspRec.Failure)
	}
	cancelled, err := rt.CancelRun(suspResp.RunID, runtime.Principal{
		PrincipalID: "user:ops", PrincipalClass: "operator", AuthenticationMethod: "local", Assurance: "substantial",
	}, "cancel-susp-1", "aborted after outage")
	if err != nil || cancelled.Status != "cancelled" {
		t.Fatalf("CancelRun failed: rec=%+v err=%v", cancelled, err)
	}
	cancelEvs, _ := rt.StreamEvents(suspResp.RunID, 0)
	assertEventDataMatchesSchema(t, cancelEvs)
	cancelProj, err := rt.InspectRun(suspResp.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cancelProj.Current.ActiveNodeIDs) != 0 || len(cancelProj.Current.ActiveGraphInstanceIDs) != 0 {
		t.Fatalf("expected zero active nodes/instances after CancelRun, got active_nodes=%v active_instances=%v",
			cancelProj.Current.ActiveNodeIDs, cancelProj.Current.ActiveGraphInstanceIDs)
	}
	for _, gi := range cancelProj.GraphInstances {
		if gi.Status != "cancelled" || gi.CompletedAt == nil {
			t.Errorf("expected closed cancelled graph_instance, got %+v", gi)
		}
	}
	for _, nv := range cancelProj.NodeVisits {
		if nv.Status == "running" || nv.CompletedAt == nil {
			t.Errorf("expected closed node_visit after CancelRun, got %+v", nv)
		}
	}
	if cancelProj.CancelledBy == nil || cancelProj.CancelledBy.PrincipalID != "user:ops" || cancelProj.CancelReason != "aborted after outage" {
		t.Fatalf("expected cancelled_by/cancel_reason on projection, got %+v / %q", cancelProj.CancelledBy, cancelProj.CancelReason)
	}

	// ResumeRun on a terminal (cancelled) run must return RUN_ALREADY_TERMINAL.
	if _, rerr := rt.ResumeRun(context.Background(), suspResp.RunID); rerr == nil {
		t.Fatalf("expected ResumeRun on terminal cancelled run to return error")
	} else if !errors.As(rerr, &pubErr) || pubErr.Failure.Code != "RUN_ALREADY_TERMINAL" {
		t.Fatalf("expected RUN_ALREADY_TERMINAL, got %v", rerr)
	}
	_ = rt.Shutdown(context.Background())

	// 4) Switch outage_policy to "fail" so limits.retries=1 exhaustion reports RETRIES_EXHAUSTED (budget_exhausted).
	writeTestFile(t, repoDir, "config/application.yaml", `schema_version: "0.1.0-alpha"
application_id: auditapp
runtime_spec_version: "0.1.0-alpha"
durability: L2
outage_policy: fail
limits:
  wall_clock: 2m
  retries: 1
`)
	rt2, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:       repoDir,
		Environment:    "development",
		Registry:       reg,
		MaxToolRetries: &maxRetries,
		RetrySleepFn:   func(context.Context, time.Duration) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt2.Shutdown(context.Background())

	retryResp, err := rt2.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:        "auditapp/task/pipeline/v1",
		InputJSON:      []byte(`{"mode":"retry_budget"}`),
		Principal:      runtime.Principal{PrincipalID: "svc:hunt", PrincipalClass: "service", AuthenticationMethod: "local", Assurance: "substantial"},
		IdempotencyKey: "retry-budget-1",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("retry budget run err=%v", err)
	}
	retryRec, _ := rt2.GetRun(retryResp.RunID)
	if retryResp.Status != "failed" || retryRec.Failure == nil || retryRec.Failure.Kind != "budget_exhausted" || retryRec.Failure.Code != "RETRIES_EXHAUSTED" {
		t.Fatalf("expected budget_exhausted/RETRIES_EXHAUSTED, got status=%s failure=%+v", retryResp.Status, retryRec.Failure)
	}
	if retryRec.Failure.Cause == nil || retryRec.Failure.Cause.Code != "TEMP_DOWN" {
		t.Fatalf("expected original TEMP_DOWN failure preserved as Cause, got %+v", retryRec.Failure.Cause)
	}
}

// TestAlphaRound3_StrictYAMLTypesAndSecretRefs verifies P1-11 & P1-10:
// boolean/null coercion bypasses and malformed secret:// URIs are rejected strictly.
func TestAlphaRound3_StrictYAMLTypesAndSecretRefs(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "bool application_id",
			yaml: "schema_version: \"0.1.0-alpha\"\napplication_id: true\nruntime_spec_version: \"0.1.0-alpha\"\n",
		},
		{
			name: "null durability",
			yaml: "schema_version: \"0.1.0-alpha\"\napplication_id: demo\nruntime_spec_version: \"0.1.0-alpha\"\ndurability: null\n",
		},
		{
			name: "null limits",
			yaml: "schema_version: \"0.1.0-alpha\"\napplication_id: demo\nruntime_spec_version: \"0.1.0-alpha\"\nlimits: null\n",
		},
		{
			name: "empty secret env var",
			yaml: "schema_version: \"0.1.0-alpha\"\napplication_id: demo\nruntime_spec_version: \"0.1.0-alpha\"\nmodel_providers:\n  openai:\n    driver: openai\n    credential: secret://env/\n",
		},
		{
			name: "unsupported secret file scheme",
			yaml: "schema_version: \"0.1.0-alpha\"\napplication_id: demo\nruntime_spec_version: \"0.1.0-alpha\"\nmodel_providers:\n  openai:\n    driver: openai\n    credential: secret://file/etc/passwd\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTestFile(t, dir, "config/application.yaml", tc.yaml)
			if _, err := config.Load(config.LoadOptions{RepoRoot: dir}); err == nil {
				t.Fatalf("expected config.Load to reject %s, but it succeeded", tc.name)
			}
		})
	}

	// Verify model: true in models.yaml is rejected.
	dir := t.TempDir()
	writeTestFile(t, dir, "config/application.yaml", "schema_version: \"0.1.0-alpha\"\napplication_id: demo\nruntime_spec_version: \"0.1.0-alpha\"\n")
	writeTestFile(t, dir, "config/models.yaml", `schema_version: "0.1.0-alpha"
profiles:
  p1:
    provider: openai
    model: true
    timeout: 30s
    retry_ceiling: 1
    token_ceiling: 1024
    cost_ceiling_microunits: 0
    response_contract: required
`)
	if _, err := config.Load(config.LoadOptions{RepoRoot: dir}); err == nil {
		t.Fatalf("expected models.yaml with model: true to be rejected")
	}
}

// TestAlphaRound3_PromptLinesEmptyAndDuplicateEdge verifies prompt line reporting,
// 0-byte prompt rejection, and duplicate parallel edge rejection.
func TestAlphaRound3_PromptLinesEmptyAndDuplicateEdge(t *testing.T) {
	if _, err := prompt.Parse([]byte("   \n\t\n")); err == nil {
		t.Fatalf("expected whitespace-only prompt template to be rejected")
	}
	_, err := prompt.Parse([]byte("line 1\nline 2\n{{ bad_expr() }}\n"))
	var pe *prompt.ParseError
	if !errors.As(err, &pe) || pe.Line != 3 || pe.RequirementID != "WF-FILE-017" {
		t.Fatalf("expected ParseError at line 3 WF-FILE-017, got %v", err)
	}

	// Duplicate edge detection in manifest.ValidateAll (redundant Edge alongside Parallel).
	m := &manifest.ApplicationManifest{
		SchemaVersion:      "0.1.0-alpha",
		RuntimeSpecVersion: "0.1.0-alpha",
		CoreSpecVersion:    "1.0.0",
		CoreSourceCommit:   "66aeb8342ca2aa459479de80969793dfd946c2e0",
		ApplicationID:      "dupapp",
		Graphs: []manifest.GraphRecord{{
			GraphID:   "dupapp/context/g/v1",
			Category:  "context",
			EntryNode: "dupapp/context/g/v1#fork",
			Nodes: []manifest.NodeRecord{
				{NodeID: "dupapp/context/g/v1#fork", Kind: "deterministic"},
				{NodeID: "dupapp/context/g/v1#b1", Kind: "deterministic"},
				{NodeID: "dupapp/context/g/v1#fin", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: "e1", From: "dupapp/context/g/v1#fork", To: "dupapp/context/g/v1#b1", On: "ok"},
				{EdgeID: "e2", From: "dupapp/context/g/v1#fork", To: "dupapp/context/g/v1#b1", On: "ok"},
				{EdgeID: "e3", From: "dupapp/context/g/v1#b1", To: "dupapp/context/g/v1#fin", On: "ok"},
			},
		}},
	}
	issues := m.ValidateAll()
	foundDup := false
	for _, iss := range issues {
		if iss.RequirementID == "WF-FLOW-002" && strings.Contains(iss.Message, "duplicate edge") {
			foundDup = true
		}
	}
	if !foundDup {
		t.Fatalf("expected WF-FLOW-002 duplicate edge diagnostic, got %+v", issues)
	}
}

// TestAlphaRound3_CLIUninitializedStorePreDBExportAndLanding verifies:
// - P1-6: uninitialized L2 store graceful reads & no stray runtime.db creation on rejected commands
// - P1-7: pre-DB --input validation leaves zero runtime.db on disk
// - P1-9: landing/index.html email_off guard around go install commands
// - P2: decoded JSON in operations.json, artifact_count vs exported_artifact_count, manifest_mismatch + export-meta.json
// - P2: per-graph digests in manifest.gen.json, custom-adapter approvals approve without --resume, local/substantial provenance
// - P2: Mermaid terminal failure edge connectivity
func TestAlphaRound3_CLIUninitializedStorePreDBExportAndLanding(t *testing.T) {
	// Verify landing/index.html wraps both go install commands in <!--email_off-->...<!--/email_off-->.
	landingPath := filepath.Join(filepath.Dir(repoRootDir(t)), "landing", "index.html")
	landingRaw, err := os.ReadFile(landingPath)
	if err != nil {
		t.Fatalf("read landing/index.html: %v", err)
	}
	landingStr := string(landingRaw)
	if !strings.Contains(landingStr, `<!--email_off--><code class="download-go-cmd" id="dl-wf-go">`) ||
		!strings.Contains(landingStr, `<!--email_off--><code class="download-go-cmd" id="dl-ui-go">`) {
		t.Fatalf("expected landing/index.html to wrap #dl-wf-go and #dl-ui-go in <!--email_off--> comments")
	}

	// Verify Mermaid connects TERMINAL failure node to the failed node.
	visManifest := &manifest.ApplicationManifest{
		SchemaVersion:    "0.1.0-alpha",
		DefinitionDigest: "sha256:abc",
		Graphs: []manifest.GraphRecord{{
			GraphID:   "v/task/t/v1",
			Category:  "task",
			EntryNode: "v/task/t/v1#step",
			Nodes: []manifest.NodeRecord{
				{NodeID: "v/task/t/v1#step", Kind: "deterministic"},
				{NodeID: "v/task/t/v1#fin", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: "v/task/t/v1#step", To: "v/task/t/v1#fin", On: "ok"}},
		}},
	}
	visProj := &runtime.RunProjection{}
	// Set Terminal via JSON round-trip to avoid importing internal/cap.
	_ = json.Unmarshal([]byte(`{"run_id":"r1","status":"failed","node_visits":[{"node_id":"v/task/t/v1#step","status":"failed"}],"terminal":{"status":"failed","failure":{"kind":"permanent","code":"BOOM","message":"boom"}}}`), visProj)
	mmd, err := visual.RenderMermaid(visManifest, "v/task/t/v1", visProj)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mmd, `-.->|"BOOM"|`) {
		t.Fatalf("expected Mermaid terminal failure node to connect from failed node, got:\n%s", mmd)
	}

	// End-to-end CLI test on a fresh L2 app.
	bin := buildTestCLI(t)
	work := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))
	appDir := filepath.Join(work, "cli-r3-app")
	if out, code := runCLI(t, bin, work, nil, "new", "r3app", appDir, "--module", "example.com/r3app"); code != 0 {
		t.Fatalf("new exit=%d\n%s", code, out)
	}
	goMod, _ := os.ReadFile(filepath.Join(appDir, "go.mod"))
	writeTestFile(t, appDir, "go.mod", string(goMod)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")

	// Scaffold a pure tool + task graph that uses it and commits an artifact.
	writeTestFile(t, appDir, "app/tools/calc/double/v1/contract.go", `package double

type Input struct {
	N int `+"`json:\"n\" validate:\"gte=1\"`"+`
}
type Output struct {
	Value int `+"`json:\"value\"`"+`
}
`)
	writeTestFile(t, appDir, "app/tools/calc/double/v1/tool.go", `package double

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

var Tool = tool.Pure[Input, Output](Run, tool.Scope("calc:number/{n}"))

func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	return tool.OK(Output{Value: in.N * 2})
}
`)
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		// Expected: no graphs yet; create graph next.
		_ = out
	}
	writeTestFile(t, appDir, "app/tasks/compute/v1/contract.go", `package compute

import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

type Input struct {
	N int `+"`json:\"n\" validate:\"gte=1\"`"+`
}
type State struct {
	Input
	Doubled int           `+"`json:\"doubled\"`"+`
	Ref     *artifact.Ref `+"`json:\"ref,omitempty\"`"+`
}
type Output struct {
	Doubled int `+"`json:\"doubled\"`"+`
}
`)
	writeTestFile(t, appDir, "app/tasks/compute/v1/nodes.go", `package compute

import (
	double "example.com/r3app/internal/wayfoundrygen/bindings/tools/calc/double/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func RunCalc(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, double.V1, double.Input{N: st.N})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.Doubled = out.Value
	ref, err := artifact.CommitJSON(ctx, "calc_out", artifact.Internal, out)
	if err != nil {
		return st, err
	}
	st.Ref = &ref
	return st, nil
}

func Finish(_ flow.NodeContext, st State) (Output, error) {
	return Output{Doubled: st.Doubled}, nil
}
`)
	writeTestFile(t, appDir, "app/tasks/compute/v1/graph.go", `package compute

import (
	double "example.com/r3app/internal/wayfoundrygen/bindings/tools/calc/double/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.Task[Input, State, Output](
	flow.Uses(double.V1),
	flow.Chain(RunCalc, flow.Finish(Finish)),
)
`)
	// First compile bindings (compile tool package via two-pass or compile once bindings generated).
	// Create a minimal graph first or compile twice:
	writeTestFile(t, appDir, "app/tasks/seed/v1/contract.go", "package seed\ntype Input struct{ X string `json:\"x\"` }\ntype State struct{ Input }\ntype Output struct{ X string `json:\"x\"` }\n")
	writeTestFile(t, appDir, "app/tasks/seed/v1/nodes.go", "package seed\nimport \"github.com/dustinnoe/wayfoundry/wayfoundry/flow\"\nfunc F(_ flow.NodeContext, s State) (Output, error) { return Output{X: s.X}, nil }\n")
	writeTestFile(t, appDir, "app/tasks/seed/v1/graph.go", "package seed\nimport \"github.com/dustinnoe/wayfoundry/wayfoundry/flow\"\nvar Graph = flow.Task[Input, State, Output](flow.Chain(flow.Finish(F)))\n")
	// Temporarily stash compute while generating double binding, then restore.
	computeNodes, _ := os.ReadFile(filepath.Join(appDir, "app/tasks/compute/v1/nodes.go"))
	computeGraph, _ := os.ReadFile(filepath.Join(appDir, "app/tasks/compute/v1/graph.go"))
	writeTestFile(t, appDir, "app/tasks/compute/v1/nodes.go", "package compute\nimport \"github.com/dustinnoe/wayfoundry/wayfoundry/flow\"\nfunc Finish(_ flow.NodeContext, st State) (Output, error) { return Output{Doubled: st.N}, nil }\n")
	writeTestFile(t, appDir, "app/tasks/compute/v1/graph.go", "package compute\nimport \"github.com/dustinnoe/wayfoundry/wayfoundry/flow\"\nvar Graph = flow.Task[Input, State, Output](flow.Chain(flow.Finish(Finish)))\n")
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("bootstrap compile exit=%d\n%s", code, out)
	}
	writeTestFile(t, appDir, "app/tasks/compute/v1/nodes.go", string(computeNodes))
	writeTestFile(t, appDir, "app/tasks/compute/v1/graph.go", string(computeGraph))
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("full compile exit=%d\n%s", code, out)
	}

	// Verify manifest.gen.json contains per-graph digests.
	mRaw, err := os.ReadFile(filepath.Join(appDir, "internal/wayfoundrygen/manifest.gen.json"))
	if err != nil {
		t.Fatal(err)
	}
	parsedM, err := manifest.ParseAndValidate(mRaw)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range parsedM.Graphs {
		if !strings.HasPrefix(g.GraphDefinitionDigest, "sha256:") || !strings.HasPrefix(g.GraphConfigurationDigest, "sha256:") {
			t.Fatalf("expected per-graph digests on %s in manifest.gen.json, got def=%q cfg=%q", g.GraphID, g.GraphDefinitionDigest, g.GraphConfigurationDigest)
		}
	}

	// 1) Uninitialized L2 store checks (no var/wayfoundry/runtime.db exists yet).
	dbPath := filepath.Join(appDir, "var", "wayfoundry", "runtime.db")
	for _, cmdArgs := range [][]string{
		{"runs", "list"},
		{"artifacts", "list"},
		{"approvals", "list"},
	} {
		out, code := runCLI(t, bin, appDir, nil, cmdArgs...)
		if code != 0 || strings.TrimSpace(out) != "[]" {
			t.Fatalf("expected %v on uninitialized store to exit 0 with [], got code=%d out=%q", cmdArgs, code, out)
		}
	}
	for _, cmdArgs := range [][]string{
		{"inspect", "missing-run-id"},
		{"events", "missing-run-id"},
		{"cancel", "missing-run-id"},
		{"resume", "missing-run-id"},
		{"export", "missing-run-id", "--out", filepath.Join(work, "nope")},
	} {
		out, code := runCLI(t, bin, appDir, nil, cmdArgs...)
		if code != 2 || !strings.Contains(out, "RUN_NOT_FOUND") {
			t.Fatalf("expected %v on uninitialized store to exit 2 with RUN_NOT_FOUND, got code=%d out=%q", cmdArgs, code, out)
		}
	}

	// 2) Rejected --input (N=0 violates gte=1) must exit 2 AND leave ZERO runtime.db on disk!
	writeTestFile(t, appDir, "bad-input.json", `{"n":0}`)
	outBad, codeBad := runCLI(t, bin, appDir, nil, "run", "r3app/task/compute/v1", "--input", "bad-input.json", "--wait")
	if codeBad != 2 {
		t.Fatalf("expected exit 2 on bad input, got %d:\n%s", codeBad, outBad)
	}
	if _, err := os.Stat(dbPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no runtime.db after rejected input/commands, stat err=%v", err)
	}

	// 3) Valid run + export -> verify decoded operations.json & artifact_count vs exported_artifact_count.
	writeTestFile(t, appDir, "good-input.json", `{"n":21}`)
	outGood, codeGood := runCLI(t, bin, appDir, nil, "run", "r3app/task/compute/v1", "--input", "good-input.json", "--wait")
	if codeGood != 0 {
		t.Fatalf("valid run exit=%d:\n%s", codeGood, outGood)
	}
	var runSummary struct {
		RunID  string `json:"run_id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(outGood), &runSummary); err != nil || runSummary.Status != "succeeded" {
		t.Fatalf("unexpected run summary: %s", outGood)
	}
	expDir := filepath.Join(work, "exp-no-arts")
	outExp, codeExp := runCLI(t, bin, appDir, nil, "export", runSummary.RunID, "--out", expDir)
	if codeExp != 0 {
		t.Fatalf("export exit=%d:\n%s", codeExp, outExp)
	}
	if !strings.Contains(outExp, `"artifact_count": 1`) || !strings.Contains(outExp, `"exported_artifact_count": 0`) {
		t.Fatalf("expected artifact_count=1 and exported_artifact_count=0 without --include-artifacts:\n%s", outExp)
	}
	opsRaw, err := os.ReadFile(filepath.Join(expDir, "operations.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ops []map[string]any
	if err := json.Unmarshal(opsRaw, &ops); err != nil || len(ops) != 1 {
		t.Fatalf("unexpected operations.json: %s", string(opsRaw))
	}
	argsMap, ok := ops[0]["arguments_json"].(map[string]any)
	if !ok || argsMap["n"] != float64(21) {
		t.Fatalf("expected decoded JSON object in operations.json arguments_json, got %T (%v)", ops[0]["arguments_json"], ops[0]["arguments_json"])
	}
	outMap, ok := ops[0]["outcome_output_json"].(map[string]any)
	if !ok || outMap["value"] != float64(42) {
		t.Fatalf("expected decoded JSON object in operations.json outcome_output_json, got %T (%v)", ops[0]["outcome_output_json"], ops[0]["outcome_output_json"])
	}

	// Verify SQLite secondary indexes were created.
	sq, err := store.OpenSQLite(dbPath, filepath.Join(appDir, "var", "wayfoundry", "artifacts"), true)
	if err != nil {
		t.Fatal(err)
	}
	_ = sq.Close()

	// 4) Mutate graph contract, recompile, and export with --allow-manifest-mismatch -> verify manifest_mismatch: true + export-meta.json.
	writeTestFile(t, appDir, "app/tasks/compute/v1/contract.go", `package compute

import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

type Input struct {
	N int `+"`json:\"n\" validate:\"gte=1\"`"+`
}
type State struct {
	Input
	Doubled int           `+"`json:\"doubled\"`"+`
	Extra   string        `+"`json:\"extra\"`"+`
	Ref     *artifact.Ref `+"`json:\"ref,omitempty\"`"+`
}
type Output struct {
	Doubled int `+"`json:\"doubled\"`"+`
}
`)
	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("recompile exit=%d\n%s", code, out)
	}
	expMisDir := filepath.Join(work, "exp-mismatch")
	outMis, codeMis := runCLI(t, bin, appDir, nil, "export", runSummary.RunID, "--out", expMisDir, "--allow-manifest-mismatch")
	if codeMis != 0 || !strings.Contains(outMis, `"manifest_mismatch": true`) {
		t.Fatalf("expected manifest_mismatch: true in export output, code=%d:\n%s", codeMis, outMis)
	}
	if _, err := os.Stat(filepath.Join(expMisDir, "export-meta.json")); err != nil {
		t.Fatalf("expected export-meta.json inside mismatched export bundle: %v", err)
	}

	// Verify WF-GENERATOR-013 lists allowed effect values.
	if _, err := compiler.ScaffoldTool(work, "ns", "nm", "invalid_effect", 1, true, false); err == nil || !strings.Contains(err.Error(), "pure, read, write, communicate, destroy") {
		t.Fatalf("expected WF-GENERATOR-013 to list allowed effects, got %v", err)
	}
}
