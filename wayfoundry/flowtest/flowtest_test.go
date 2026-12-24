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
