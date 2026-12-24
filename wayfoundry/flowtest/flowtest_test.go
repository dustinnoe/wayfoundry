package flowtest_test

import (
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flowtest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func TestNodeContext_ClockRandomArtifactsToolsAndModels(t *testing.T) {
	type payload struct {
		Host  string `json:"host"`
		Score int    `json:"score"`
	}
	type lookupIn struct {
		Host string `json:"host"`
	}
	type lookupOut struct {
		Risk int `json:"risk"`
	}
	type llmView struct {
		Host string `json:"host"`
	}
	type llmResp struct {
		Summary string `json:"summary"`
	}

	lookupRef := generated.ToolReference[lookupIn, lookupOut]("secops/tool/intel/lookup/v1")
	fixed := time.Date(2026, 7, 15, 10, 30, 0, 0, time.UTC)

	ctx := flowtest.NewNodeContext(
		flowtest.WithFixedClock(fixed),
		flowtest.WithRandomSeed(42),
		flowtest.WithToolStub(lookupRef, func(in lookupIn) tool.Outcome[lookupOut] {
			return tool.OK(lookupOut{Risk: len(in.Host) * 10})
		}),
		flowtest.WithModelStub("analyst", func(v llmView) (llmResp, error) {
			return llmResp{Summary: "checked " + v.Host}, nil
		}),
	)

	// Deterministic clock + replay by key.
	t1, err := ctx.Now("triage_start")
	if err != nil || !t1.Equal(fixed) {
		t.Fatalf("Now(triage_start) = %v, %v", t1, err)
	}
	ctx.AdvanceClock(5 * time.Minute)
	t1Replay, err := ctx.Now("triage_start")
	if err != nil || !t1Replay.Equal(fixed) {
		t.Fatalf("expected same key to replay identical timestamp, got %v", t1Replay)
	}
	t2, err := ctx.Now("triage_end")
	if err != nil || !t2.Equal(fixed.Add(5*time.Minute)) {
		t.Fatalf("Now(triage_end) = %v, %v", t2, err)
	}

	// Deterministic RNG + replay by key.
	r1, err := ctx.RandomUint64("sample", 1000)
	if err != nil {
		t.Fatalf("RandomUint64: %v", err)
	}
	r1Replay, err := ctx.RandomUint64("sample", 1000)
	if err != nil || r1Replay != r1 {
		t.Fatalf("expected deterministic replay for random key: %d vs %d", r1, r1Replay)
	}

	// Artifact CommitJSON + ReadJSON roundtrip with SHA-256 verification.
	ref, err := artifact.CommitJSON(ctx, "triage_report", artifact.Internal, payload{Host: "web-01", Score: 90})
	if err != nil {
		t.Fatalf("CommitJSON: %v", err)
	}
	got, err := artifact.ReadJSON[payload](ctx, ref)
	if err != nil || got.Host != "web-01" || got.Score != 90 {
		t.Fatalf("ReadJSON = %+v, %v", got, err)
	}
	if len(ctx.Artifacts()) != 1 {
		t.Fatalf("expected 1 committed artifact, got %d", len(ctx.Artifacts()))
	}
	if raw, ok := ctx.ArtifactBytes(ref.ArtifactID()); !ok || len(raw) == 0 {
		t.Fatalf("expected stored bytes for %s", ref.ArtifactID())
	}

	// Tool stub invocation + recording.
	toolRes := tool.Call(ctx, lookupRef, lookupIn{Host: "web-01"})
	if toolRes.Status() != tool.StatusOK {
		t.Fatalf("tool.Call failed: %v", toolRes.Err())
	}
	out, _ := toolRes.Output()
	if out.Risk != 60 {
		t.Fatalf("expected risk=60, got %d", out.Risk)
	}
	if len(ctx.ToolCalls()) != 1 || ctx.ToolCalls()[0].ToolID != lookupRef.ToolID() {
		t.Fatalf("unexpected ToolCalls: %+v", ctx.ToolCalls())
	}

	// Model stub invocation + recording.
	mResp, err := model.Structured[llmView, llmResp](ctx, "analyst", llmView{Host: "web-01"})
	if err != nil || mResp.Summary != "checked web-01" {
		t.Fatalf("model.Structured = %+v, %v", mResp, err)
	}
	if len(ctx.ModelCalls()) != 1 || ctx.ModelCalls()[0].Profile != "analyst" {
		t.Fatalf("unexpected ModelCalls: %+v", ctx.ModelCalls())
	}

	// Collection item context + join BranchResult helpers.
	itemCtx := flowtest.NewItemContext("web-01", "host:web-01", 0, flowtest.WithFixedClock(fixed))
	if itemCtx.Item() != "web-01" || itemCtx.Key() != "host:web-01" || itemCtx.Index() != 0 {
		t.Fatalf("unexpected ItemContext metadata")
	}
	branches := flow.NewBranches(payload{}, []flow.BranchResult[payload]{
		flow.NewSucceededBranchResult(0, "a", payload{Host: "web-01", Score: 80}),
		flow.NewFailedBranchResult[payload](1, "b", flow.BranchFailed, tool.NewFailure("DOWN", tool.FailureDependency, "down")),
	})
	if branches.Len() != 2 || branches.At(0).Status() != flow.BranchSucceeded || branches.At(1).Status() != flow.BranchFailed {
		t.Fatalf("unexpected Branches helper state")
	}
}

type fakeHTTPAdapter interface {
	Fetch(path string) (string, error)
}

type stubHTTPAdapter struct {
	body string
}

func (s *stubHTTPAdapter) Fetch(path string) (string, error) {
	return s.body + ":" + path, nil
}

func TestNewToolContextAndPreviewContext(t *testing.T) {
	dl := time.Date(2026, 12, 24, 15, 0, 0, 0, time.UTC)
	tctx := flowtest.NewToolContext(
		flowtest.WithAdapter(&stubHTTPAdapter{body: "ok"}),
		flowtest.WithOperationID("op-test-001"),
		flowtest.WithAttempt(2),
		flowtest.WithIdempotencyKey("idem-42"),
		flowtest.WithToolDeadline(dl),
		flowtest.WithToolEffects(tool.EffectWrite),
		flowtest.WithToolScopes("ticket:123"),
	)
	ad := tool.Adapter[fakeHTTPAdapter](tctx)
	got, err := ad.Fetch("/items")
	if err != nil || got != "ok:/items" {
		t.Fatalf("adapter Fetch = %q, %v", got, err)
	}
	if tctx.OperationID() != "op-test-001" || tctx.Attempt() != 2 {
		t.Fatalf("unexpected op/attempt: %s / %d", tctx.OperationID(), tctx.Attempt())
	}
	if key, ok := tctx.IdempotencyKey(); !ok || key != "idem-42" {
		t.Fatalf("unexpected idempotency key: %q, %v", key, ok)
	}
	if gotDL, ok := tctx.Deadline(); !ok || !gotDL.Equal(dl) {
		t.Fatalf("unexpected deadline: %v, %v", gotDL, ok)
	}
	if len(tctx.Effects()) != 1 || tctx.Effects()[0] != tool.EffectWrite {
		t.Fatalf("unexpected effects: %v", tctx.Effects())
	}
	if len(tctx.Scopes()) != 1 || tctx.Scopes()[0] != "ticket:123" {
		t.Fatalf("unexpected scopes: %v", tctx.Scopes())
	}

	pctx := flowtest.NewPreviewContext(
		flowtest.WithOperationID("op-prev-001"),
		flowtest.WithToolEffects(tool.EffectDestroy),
		flowtest.WithToolScopes("record:99"),
	)
	if pctx.OperationID() != "op-prev-001" || len(pctx.Scopes()) != 1 || pctx.Scopes()[0] != "record:99" {
		t.Fatalf("unexpected PreviewContext: op=%s scopes=%v", pctx.OperationID(), pctx.Scopes())
	}
}
