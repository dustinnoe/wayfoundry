package tests

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV1Features_RunsCancelArtifactsExportAndInspectTable(t *testing.T) {
	bin := buildTestCLI(t)
	work := t.TempDir()
	wfRoot := filepath.ToSlash(repoRootDir(t))

	appDir := filepath.Join(work, "ops-app")
	if out, code := runCLI(t, bin, work, nil, "new", "ops", appDir, "--module", "example.com/ops"); code != 0 {
		t.Fatalf("new exit=%d\n%s", code, out)
	}
	goModBytes, err := os.ReadFile(filepath.Join(appDir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, appDir, "go.mod", string(goModBytes)+"\nreplace github.com/dustinnoe/wayfoundry/wayfoundry => "+wfRoot+"\n")

	// Graph 1: commits a JSON artifact and succeeds (or fails when Mode == "fail").
	writeTestFile(t, appDir, "app/tasks/report/v1/contract.go", `package report

import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

type Input struct {
	Mode string `+"`json:\"mode\"`"+`
}

type State struct {
	Mode      string        `+"`json:\"mode\"`"+`
	ReportRef *artifact.Ref `+"`json:\"report_ref,omitempty\"`"+`
}

type Output struct {
	ArtifactID string `+"`json:\"artifact_id\"`"+`
}
`)
	writeTestFile(t, appDir, "app/tasks/report/v1/nodes.go", `package report

import (
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

type reportBody struct {
	Mode string `+"`json:\"mode\"`"+`
	OK   bool   `+"`json:\"ok\"`"+`
}

func WriteReport(ctx flow.NodeContext, st State) (State, error) {
	if st.Mode == "fail" {
		return st, flow.Fail(tool.NewFailure("FORCED_FAIL", tool.FailurePermanent, "intentional test failure"))
	}
	ref, err := artifact.CommitJSON(ctx, "triage_report", artifact.Internal, reportBody{Mode: st.Mode, OK: true})
	if err != nil {
		return st, err
	}
	st.ReportRef = &ref
	return st, nil
}

func FinishReport(_ flow.NodeContext, st State) (Output, error) {
	id := ""
	if st.ReportRef != nil {
		id = st.ReportRef.ArtifactID()
	}
	return Output{ArtifactID: id}, nil
}
`)
	writeTestFile(t, appDir, "app/tasks/report/v1/graph.go", `package report

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

var Graph = flow.Task[Input, State, Output](
	flow.Chain(WriteReport, flow.Finish(FinishReport)),
)
`)

	// Graph 2: pauses on an approval gate so we can test `wayfoundry cancel`.
	writeTestFile(t, appDir, "app/tasks/gated/v1/contract.go", `package gated

type Input struct {
	Note string `+"`json:\"note\"`"+`
}

type State struct {
	Note string `+"`json:\"note\"`"+`
}

type Output struct {
	Note string `+"`json:\"note\"`"+`
}

type Preview struct {
	Note string `+"`json:\"note\"`"+`
}
`)
	writeTestFile(t, appDir, "app/tasks/gated/v1/nodes.go", `package gated

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

func ReviewGate(_ flow.NodeContext, st State) (flow.ApprovalRequest[Preview], error) {
	return flow.ApprovalRequest[Preview]{
		Summary:        "approve " + st.Note,
		Preview:        Preview{Note: st.Note},
		ExpiresAfterMS: 60000,
	}, nil
}

func FinishGate(_ flow.NodeContext, st State) (Output, error) {
	return Output{Note: st.Note}, nil
}
`)
	writeTestFile(t, appDir, "app/tasks/gated/v1/graph.go", `package gated

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

var Graph = flow.Task[Input, State, Output](
	flow.Chain(flow.Approve(ReviewGate), flow.Finish(FinishGate)),
)
`)

	if out, code := runCLI(t, bin, appDir, nil, "compile"); code != 0 {
		t.Fatalf("compile exit=%d\n%s", code, out)
	}

	// Run 1: Succeeds and commits an artifact.
	writeTestFile(t, appDir, "in_ok.json", `{"mode":"ok"}`)
	outOK, code := runCLI(t, bin, appDir, nil, "run", "ops/task/report/v1", "--input", "in_ok.json", "--wait")
	if code != 0 {
		t.Fatalf("run ok exit=%d\n%s", code, outOK)
	}
	var runOK struct {
		RunID  string `json:"run_id"`
		Output struct {
			ArtifactID string `json:"artifact_id"`
		} `json:"output"`
	}
	if err := json.Unmarshal([]byte(outOK), &runOK); err != nil || runOK.RunID == "" || runOK.Output.ArtifactID == "" {
		t.Fatalf("parse runOK: err=%v out=%s", err, outOK)
	}

	// Run 2: Fails intentionally.
	writeTestFile(t, appDir, "in_fail.json", `{"mode":"fail"}`)
	outFail, code := runCLI(t, bin, appDir, nil, "run", "ops/task/report/v1", "--input", "in_fail.json", "--wait")
	if code != 6 {
		t.Fatalf("expected exit 6 on failed run, got %d\n%s", code, outFail)
	}
	var runFail struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal([]byte(outFail), &runFail); err != nil || runFail.RunID == "" {
		t.Fatalf("parse runFail: err=%v out=%s", err, outFail)
	}

	// Run 3: Pauses at approval gate.
	writeTestFile(t, appDir, "in_gate.json", `{"note":"deploy"}`)
	outGate, code := runCLI(t, bin, appDir, nil, "run", "ops/task/gated/v1", "--input", "in_gate.json", "--wait")
	if code != 0 {
		t.Fatalf("run gated exit=%d\n%s", code, outGate)
	}
	var runGate struct {
		RunID  string `json:"run_id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(outGate), &runGate); err != nil || runGate.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got err=%v out=%s", err, outGate)
	}

	// Feature 1a: wayfoundry runs list (all, filtered by status/graph, table format, invalid status).
	outList, code := runCLI(t, bin, appDir, nil, "runs", "list")
	if code != 0 {
		t.Fatalf("runs list exit=%d\n%s", code, outList)
	}
	var allRuns []map[string]any
	if err := json.Unmarshal([]byte(outList), &allRuns); err != nil || len(allRuns) != 3 {
		t.Fatalf("expected 3 runs, got len=%d err=%v\n%s", len(allRuns), err, outList)
	}
	outFailedList, code := runCLI(t, bin, appDir, nil, "runs", "list", "--status", "failed", "--graph", "ops/task/report/v1")
	if code != 0 || !strings.Contains(outFailedList, runFail.RunID) || strings.Contains(outFailedList, runOK.RunID) {
		t.Fatalf("unexpected filtered runs list (exit=%d):\n%s", code, outFailedList)
	}
	outListTable, code := runCLI(t, bin, appDir, nil, "runs", "list", "--format", "table", "--limit", "2")
	if code != 0 || !strings.Contains(outListTable, "RUN_ID") || !strings.Contains(outListTable, "GRAPH_ID") {
		t.Fatalf("unexpected runs list table (exit=%d):\n%s", code, outListTable)
	}
	if _, code := runCLI(t, bin, appDir, nil, "runs", "list", "--status", "bogus"); code != 2 {
		t.Fatalf("expected exit 2 on invalid --status, got %d", code)
	}

	// Feature 1b: wayfoundry cancel <RUN_ID>.
	outCancel, code := runCLI(t, bin, appDir, nil, "cancel", runGate.RunID, "--reason", "aborted by operator")
	if code != 0 || !strings.Contains(outCancel, `"status": "cancelled"`) {
		t.Fatalf("cancel exit=%d\n%s", code, outCancel)
	}
	outCancelledList, code := runCLI(t, bin, appDir, nil, "runs", "list", "--status", "cancelled")
	if code != 0 || !strings.Contains(outCancelledList, runGate.RunID) {
		t.Fatalf("expected cancelled run in runs list (exit=%d):\n%s", code, outCancelledList)
	}

	// Feature 2a: wayfoundry artifacts list & artifacts get (stdout + --out + --run mismatch).
	outArtList, code := runCLI(t, bin, appDir, nil, "artifacts", "list", "--run", runOK.RunID)
	if code != 0 || !strings.Contains(outArtList, runOK.Output.ArtifactID) {
		t.Fatalf("artifacts list exit=%d\n%s", code, outArtList)
	}
	outArtTable, code := runCLI(t, bin, appDir, nil, "artifacts", "list", "--format", "table")
	if code != 0 || !strings.Contains(outArtTable, "ARTIFACT_ID") || !strings.Contains(outArtTable, "triage_report") {
		t.Fatalf("artifacts list table exit=%d\n%s", code, outArtTable)
	}
	outArtRaw, code := runCLI(t, bin, appDir, nil, "artifacts", "get", runOK.Output.ArtifactID, "--run", runOK.RunID)
	if code != 0 || !strings.Contains(outArtRaw, `"mode":"ok"`) {
		t.Fatalf("artifacts get stdout exit=%d\n%s", code, outArtRaw)
	}
	artFile := filepath.Join(work, "downloaded-report.json")
	outArtSave, code := runCLI(t, bin, appDir, nil, "artifacts", "get", runOK.Output.ArtifactID, "--out", artFile)
	if code != 0 || !strings.Contains(outArtSave, `"output_path"`) {
		t.Fatalf("artifacts get --out exit=%d\n%s", code, outArtSave)
	}
	savedBytes, err := os.ReadFile(artFile)
	if err != nil || !strings.Contains(string(savedBytes), `"ok":true`) {
		t.Fatalf("saved artifact bytes mismatch: err=%v body=%q", err, string(savedBytes))
	}
	if _, code := runCLI(t, bin, appDir, nil, "artifacts", "get", runOK.Output.ArtifactID, "--run", runFail.RunID); code != 2 {
		t.Fatalf("expected exit 2 on --run ownership mismatch, got %d", code)
	}

	// Feature 2b: wayfoundry export --include-artifacts (dir & zip).
	expDir := filepath.Join(work, "export-dir")
	outExpDir, code := runCLI(t, bin, appDir, nil, "export", runOK.RunID, "--out", expDir, "--include-artifacts")
	if code != 0 || !strings.Contains(outExpDir, `"artifact_count": 1`) {
		t.Fatalf("export dir --include-artifacts exit=%d\n%s", code, outExpDir)
	}
	artExportedPath := filepath.Join(expDir, "artifacts", runOK.Output.ArtifactID+"_v1.json")
	if b, err := os.ReadFile(artExportedPath); err != nil || !strings.Contains(string(b), `"mode":"ok"`) {
		t.Fatalf("expected exported artifact at %s: err=%v body=%q", artExportedPath, err, string(b))
	}

	expZip := filepath.Join(work, "export.zip")
	if outExpZip, code := runCLI(t, bin, appDir, nil, "export", runOK.RunID, "--out", expZip, "--include-artifacts"); code != 0 {
		t.Fatalf("export zip --include-artifacts exit=%d\n%s", code, outExpZip)
	}
	zr, err := zip.OpenReader(expZip)
	if err != nil {
		t.Fatalf("open export.zip: %v", err)
	}
	defer zr.Close()
	foundZipArt := false
	for _, f := range zr.File {
		if f.Name == "artifacts/"+runOK.Output.ArtifactID+"_v1.json" {
			foundZipArt = true
		}
	}
	if !foundZipArt {
		t.Fatalf("expected artifacts/%s_v1.json inside export.zip", runOK.Output.ArtifactID)
	}

	// Feature 3: Richer wayfoundry inspect --format table (succeeded + failed runs).
	outInspOK, code := runCLI(t, bin, appDir, nil, "inspect", runOK.RunID, "--format", "table")
	if code != 0 ||
		!strings.Contains(outInspOK, "GRAPH_ID") ||
		!strings.Contains(outInspOK, "BUDGETS") ||
		!strings.Contains(outInspOK, "NODE") ||
		!strings.Contains(outInspOK, "write_report") ||
		!strings.Contains(outInspOK, "finish_report") {
		t.Fatalf("unexpected richer inspect table (ok) exit=%d:\n%s", code, outInspOK)
	}
	outInspFail, code := runCLI(t, bin, appDir, nil, "inspect", runFail.RunID, "--format", "table")
	if code != 0 || !strings.Contains(outInspFail, "FORCED_FAIL") || !strings.Contains(outInspFail, "FAILURE") {
		t.Fatalf("unexpected richer inspect table (fail) exit=%d:\n%s", code, outInspFail)
	}
}
