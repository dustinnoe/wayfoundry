package simops_test

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"example.com/simverse-incident-response/internal/simclient"
	"example.com/simverse-incident-response/internal/wayfoundrygen"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
)

// deterministicAnalystProvider implements model.Provider for repeatable E2E tests
// without requiring a running Ollama instance or external API credentials.
type deterministicAnalystProvider struct{}

func (deterministicAnalystProvider) Invoke(_ context.Context, req model.Request) (model.Response, *model.ProviderError) {
	action := "monitor_only"
	rationale := "Low/medium severity ticket without confirmed active C2 egress or leaked CI credentials; monitor and track in Jira."
	if strings.Contains(req.Prompt, "SEC-102") || strings.Contains(req.Prompt, "Severity: critical") {
		action = "full_containment"
		rationale = "Confirmed critical incident with active C2 egress (198.51.100.44), leaked CI tokens (tok-ci-001, tok-ci-002), and compromised workstation port GigabitEthernet1/0/2; execute full identity and network containment."
	}
	payload, _ := json.Marshal(map[string]string{
		"recommended_action": action,
		"rationale":          rationale,
	})
	return model.Response{
		StructuredJSON:    payload,
		ProviderRequestID: "simops-test-req-" + req.ModelCallID,
		Usage:             model.ProviderUsage(180, 48, 0),
	}, nil
}

func operatorPrincipal() runtime.Principal {
	return runtime.Principal{
		PrincipalID:          "alice-soc",
		PrincipalClass:       "operator",
		AuthenticationMethod: "mtls",
		Assurance:            "high",
	}
}

func approverPrincipal() runtime.Principal {
	return runtime.Principal{
		PrincipalID:          "bob-ic",
		PrincipalClass:       "approver",
		AuthenticationMethod: "oidc",
		Assurance:            "high",
	}
}

// copyConfigToTemp copies config/ from the example repo into a temporary directory
// so each test gets an isolated .wayfoundry/ SQLite database and artifact store.
func copyConfigToTemp(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	srcConfig := filepath.Join(".", "config")
	dstConfig := filepath.Join(tmp, "config")
	err := filepath.WalkDir(srcConfig, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcConfig, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstConfig, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy config to temp dir: %v", err)
	}
	manifestSrc := filepath.Join(".", "internal", "wayfoundrygen", "manifest.gen.json")
	if mBytes, err := os.ReadFile(manifestSrc); err == nil {
		dstGen := filepath.Join(tmp, "internal", "wayfoundrygen")
		_ = os.MkdirAll(dstGen, 0o755)
		_ = os.WriteFile(filepath.Join(dstGen, "manifest.gen.json"), mBytes, 0o644)
	}
	return tmp
}

func openTestRuntime(t *testing.T, repoRoot, env string, durability string, faultHook runtime.FaultHook, maxRetries *int) *runtime.Runtime {
	t.Helper()
	reg, err := wayfoundrygen.Registry(wayfoundrygen.Adapters{}, wayfoundrygen.Providers{
		AnalystLlm: deterministicAnalystProvider{},
	})
	if err != nil {
		t.Fatalf("build registry: %v", err)
	}
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:              repoRoot,
		Environment:           env,
		Durability:            durability,
		Registry:              reg,
		ContractSchemas:       wayfoundrygen.ContractSchemas,
		PromptTemplates:       wayfoundrygen.PromptTemplates,
		AcknowledgeL1DataLoss: durability == "L1",
		FaultHook:             faultHook,
		RetrySleepFn:          func(context.Context, time.Duration) error { return nil },
		MaxToolRetries:        maxRetries,
	})
	if err != nil {
		t.Fatalf("runtime.Open(env=%q, durability=%q): %v", env, durability, err)
	}
	return rt
}

func requireLiveSimverse(t *testing.T) *simclient.Client {
	t.Helper()
	client := simclient.Default()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	health, err := client.AdminHealth(ctx)
	if err != nil || health.Status != "ok" {
		t.Skipf("live Simverse not reachable at %s (err=%v, status=%q); skipping live integration test",
			simclient.DefaultConfig().AdminBaseURL, err, health.Status)
	}
	return client
}

func withSimverseSnapshot(t *testing.T, client *simclient.Client, name string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = client.AdminClearFaults(ctx)
	if err := client.AdminSnapshot(ctx, name); err != nil {
		t.Fatalf("simverse snapshot %q failed: %v", name, err)
	}
	t.Cleanup(func() {
		c, cancelCleanup := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelCleanup()
		_ = client.AdminClearFaults(c)
		if err := client.AdminRollback(c, name); err != nil {
			t.Errorf("simverse rollback %q failed: %v", name, err)
		}
	})
}

// TestSimops_ConfigEnvironmentsAndRegistry runs offline (no Simverse needed)
// and verifies that all provider environment overlays and generated bindings load cleanly.
func TestSimops_ConfigEnvironmentsAndRegistry(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-openai-key")
	t.Setenv("ANTHROPIC_API_KEY", "test-anthropic-key")
	t.Setenv("GEMINI_API_KEY", "test-gemini-key")

	for _, env := range []string{"development", "openai", "anthropic", "gemini"} {
		t.Run(env, func(t *testing.T) {
			tmp := copyConfigToTemp(t)
			rt := openTestRuntime(t, tmp, env, "L1", nil, nil)
			defer func() { _ = rt.Shutdown(context.Background()) }()
			capStmt := rt.CapabilityStatement()
			if capStmt.DefinitionDigest == "" {
				t.Fatalf("expected non-empty definition digest")
			}
		})
	}
}

// TestSimops_Live_FullContainmentSEC102_MultiStageApprovalsAndBranchCheckpointing
// exercises every WayFoundry feature against the live Simverse twins:
//   - Orchestrator -> ContextGraph (5-way Parallel reads + Pure score + Structured LLM + Artifact)
//   - Router -> Workflow Approval Gate (with self_approval=false enforcement)
//   - Task 1: Collection (2 concurrent destroy approvals + per-item checkpointing) + destroy tools
//   - Task 2: Parallel IndependentEffects (2 concurrent device approvals + per-branch checkpointing) + bounded Loop
//   - Task 3: Artifact Read + IdempotencyKey Jira Write + Unverifiable Slack Communicate + Compliance Artifact
//   - Live twin state verification + /_admin/audit cross-check + portable export bundle.
func TestSimops_Live_FullContainmentSEC102_MultiStageApprovalsAndBranchCheckpointing(t *testing.T) {
	client := requireLiveSimverse(t)
	withSimverseSnapshot(t, client, "wf-e2e-full-sec102")

	ctx := context.Background()
	_ = client.AdminClearAudit(ctx)

	tmp := copyConfigToTemp(t)
	rt := openTestRuntime(t, tmp, "development", "L2", nil, nil)
	defer func() { _ = rt.Shutdown(ctx) }()

	inputJSON, err := os.ReadFile("input.json")
	if err != nil {
		t.Fatalf("read input.json: %v", err)
	}

	startResp, err := rt.StartRun(ctx, runtime.StartRunRequest{
		GraphID:        "simops/orchestrator/incident-response/v1",
		InputJSON:      inputJSON,
		Principal:      operatorPrincipal(),
		IdempotencyKey: "e2e-sec102-start",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("StartRun failed: %v", err)
	}
	if startResp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval at workflow gate, got %q", startResp.Status)
	}

	// Stage 1: Workflow approval gate (approve_containment_plan).
	approvals, err := rt.ListReadyApprovals(startResp.RunID)
	if err != nil || len(approvals) != 1 {
		t.Fatalf("expected 1 pending workflow approval, got %d (err=%v)", len(approvals), err)
	}
	wfGate := approvals[0]
	if wfGate.Proposal.ToolID != "simops/tool/workflow/approve/v1" {
		t.Fatalf("expected workflow approval gate (simops/tool/workflow/approve/v1), got tool_id=%q", wfGate.Proposal.ToolID)
	}

	// Approve workflow gate as authorized incident commander (approver role).
	if _, err := rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
		ApprovalID:     wfGate.ApprovalID,
		Approve:        true,
		BindingDigest:  wfGate.BindingDigest,
		Principal:      approverPrincipal(),
		IdempotencyKey: "e2e-approve-workflow-gate",
		Reason:         "approved full containment plan for SEC-102",
		ResumeNow:      true,
	}); err != nil {
		t.Fatalf("approve workflow gate: %v", err)
	}

	// Stage 2: contain-identities Collection should pause with 2 concurrent token destroy approvals.
	tokenApprovals, err := rt.ListReadyApprovals(startResp.RunID)
	if err != nil {
		t.Fatalf("ListReadyApprovals (tokens): %v", err)
	}
	if len(tokenApprovals) != 2 {
		rec, _ := rt.GetRun(startResp.RunID)
		evs, _ := rt.StreamEvents(startResp.RunID, 0)
		for _, ev := range evs {
			t.Logf("event #%d %s data=%+v", ev.Sequence, ev.Type, ev.Data)
		}
		t.Fatalf("expected 2 concurrent pending token approvals in Collection, got %d (status=%q failure=%+v)", len(tokenApprovals), rec.Status, rec.Failure)
	}

	// Verify self_approval: false and role enforcement on tool approval: operator must be denied.
	if _, err := rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
		ApprovalID:     tokenApprovals[0].ApprovalID,
		Approve:        true,
		BindingDigest:  tokenApprovals[0].BindingDigest,
		Principal:      operatorPrincipal(),
		IdempotencyKey: "e2e-self-approve-attempt",
		Reason:         "operator attempting self-approval on destroy tool",
		ResumeNow:      false,
	}); err == nil {
		t.Fatalf("expected operator self-approval on destroy tool to be rejected by policy")
	}

	// Approve ONLY the first token and resume — branch-level checkpointing must settle item 0
	// while keeping item 1 waiting for approval without re-prompting item 0.
	if _, err := rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
		ApprovalID:     tokenApprovals[0].ApprovalID,
		Approve:        true,
		BindingDigest:  tokenApprovals[0].BindingDigest,
		Principal:      approverPrincipal(),
		IdempotencyKey: "e2e-approve-tok-0",
		Reason:         "revoke first leaked token",
		ResumeNow:      true,
	}); err != nil {
		t.Fatalf("approve token[0]: %v", err)
	}
	remainingTokens, err := rt.ListReadyApprovals(startResp.RunID)
	if err != nil {
		t.Fatalf("ListReadyApprovals after token[0]: %v", err)
	}
	if len(remainingTokens) != 1 || remainingTokens[0].ApprovalID != tokenApprovals[1].ApprovalID {
		t.Fatalf("expected only token[1] (%s) remaining after branch checkpoint, got %+v", tokenApprovals[1].ApprovalID, remainingTokens)
	}

	// Approve remaining token[1] -> advances to remove_collaborator.
	if _, err := rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
		ApprovalID:     remainingTokens[0].ApprovalID,
		Approve:        true,
		BindingDigest:  remainingTokens[0].BindingDigest,
		Principal:      approverPrincipal(),
		IdempotencyKey: "e2e-approve-tok-1",
		Reason:         "revoke second leaked token",
		ResumeNow:      true,
	}); err != nil {
		t.Fatalf("approve token[1]: %v", err)
	}

	// Approve sequential identity destroys (remove_collaborator, revoke_slack_session)
	// and then Parallel network containment (2 concurrent approvals: fw01 + sw01).
	seenParallelNetwork := false
	for step := 0; step < 10; step++ {
		runRec, err := rt.GetRun(startResp.RunID)
		if err != nil {
			t.Fatalf("GetRun: %v", err)
		}
		if runRec.Status == "succeeded" {
			break
		}
		if runRec.Status != "waiting_approval" {
			t.Fatalf("unexpected run status %q at step %d (failure=%+v)", runRec.Status, step, runRec.Failure)
		}
		pending, err := rt.ListReadyApprovals(startResp.RunID)
		if err != nil || len(pending) == 0 {
			t.Fatalf("waiting_approval with no ready approvals: %v", err)
		}
		if len(pending) == 2 {
			seenParallelNetwork = true
			// Prove Parallel branch-level checkpointing: approve branch 0, verify branch 1 stays pending.
			if _, err := rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
				ApprovalID:     pending[0].ApprovalID,
				Approve:        true,
				BindingDigest:  pending[0].BindingDigest,
				Principal:      approverPrincipal(),
				IdempotencyKey: "e2e-approve-net-0",
				Reason:         "approve first network containment branch",
				ResumeNow:      true,
			}); err != nil {
				t.Fatalf("approve network[0]: %v", err)
			}
			remNet, err := rt.ListReadyApprovals(startResp.RunID)
			if err != nil || len(remNet) != 1 || remNet[0].ApprovalID != pending[1].ApprovalID {
				t.Fatalf("expected only network[1] remaining after branch checkpoint, got %+v (err=%v)", remNet, err)
			}
			if _, err := rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
				ApprovalID:     remNet[0].ApprovalID,
				Approve:        true,
				BindingDigest:  remNet[0].BindingDigest,
				Principal:      approverPrincipal(),
				IdempotencyKey: "e2e-approve-net-1",
				Reason:         "approve second network containment branch",
				ResumeNow:      true,
			}); err != nil {
				t.Fatalf("approve network[1]: %v", err)
			}
			continue
		}
		if _, err := rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
			ApprovalID:     pending[0].ApprovalID,
			Approve:        true,
			BindingDigest:  pending[0].BindingDigest,
			Principal:      approverPrincipal(),
			IdempotencyKey: "e2e-approve-seq-" + pending[0].ApprovalID,
			Reason:         "approve containment action",
			ResumeNow:      true,
		}); err != nil {
			t.Fatalf("approve sequential action %s: %v", pending[0].ApprovalID, err)
		}
	}

	if !seenParallelNetwork {
		t.Fatalf("expected to observe 2 concurrent pending approvals in contain-network Parallel group")
	}

	finalRun, err := rt.GetRun(startResp.RunID)
	if err != nil {
		t.Fatalf("GetRun final: %v", err)
	}
	if finalRun.Status != "succeeded" {
		t.Fatalf("expected final status succeeded, got %q (failure=%+v)", finalRun.Status, finalRun.Failure)
	}

	// Verify RunProjection & artifacts.
	proj, err := rt.InspectRun(startResp.RunID)
	if err != nil {
		t.Fatalf("InspectRun: %v", err)
	}
	if len(proj.ArtifactRefs) < 2 {
		t.Fatalf("expected >= 2 artifacts (evidence_dossier + compliance_audit_report), got %d", len(proj.ArtifactRefs))
	}

	// Cross-verify live Simverse twins directly!
	tok1, err := client.GetGitHubToken(ctx, "tok-ci-001")
	if err != nil || !tok1.Revoked {
		t.Fatalf("expected tok-ci-001 revoked on live GitHub twin, got %+v err=%v", tok1, err)
	}
	tok2, err := client.GetGitHubToken(ctx, "tok-ci-002")
	if err != nil || !tok2.Revoked {
		t.Fatalf("expected tok-ci-002 revoked on live GitHub twin, got %+v err=%v", tok2, err)
	}
	collabs, err := client.ListGitHubCollaborators(ctx, "acme", "payments-api")
	if err != nil {
		t.Fatalf("ListGitHubCollaborators: %v", err)
	}
	for _, c := range collabs {
		if c == "svc-ci" {
			t.Fatalf("expected svc-ci removed from acme/payments-api, still present in %v", collabs)
		}
	}

	slackUsers, err := client.ListSlackUsers(ctx)
	if err != nil {
		t.Fatalf("ListSlackUsers: %v", err)
	}
	foundRevokedSlack := false
	for _, u := range slackUsers {
		if u.ID == "U00000004" && u.SessionRevoked {
			foundRevokedSlack = true
		}
	}
	if !foundRevokedSlack {
		t.Fatalf("expected Slack user U00000004 session_revoked=true")
	}

	fwRules, err := client.ListFirewallRules(ctx)
	if err != nil {
		t.Fatalf("ListFirewallRules: %v", err)
	}
	foundBlock := false
	for _, r := range fwRules {
		if r.Name == "block-c2-198-51-100-44" && strings.EqualFold(r.Action, "deny") {
			foundBlock = true
		}
	}
	if !foundBlock {
		t.Fatalf("expected block-c2-198-51-100-44 deny rule on fw01, got %+v", fwRules)
	}

	swIfaces, err := client.ListSwitchInterfaces(ctx)
	if err != nil {
		t.Fatalf("ListSwitchInterfaces: %v", err)
	}
	foundDownPort := false
	for _, iface := range swIfaces {
		if iface.Name == "GigabitEthernet1/0/2" && !iface.AdminUp {
			foundDownPort = true
		}
	}
	if !foundDownPort {
		t.Fatalf("expected GigabitEthernet1/0/2 administratively down on sw01, got %+v", swIfaces)
	}

	jiraIssue, err := client.GetJiraIssue(ctx, "SEC-102")
	if err != nil {
		t.Fatalf("GetJiraIssue SEC-102: %v", err)
	}
	if !strings.EqualFold(jiraIssue.Fields.Status.Name, "Done") {
		t.Fatalf("expected Jira SEC-102 status Done, got %q", jiraIssue.Fields.Status.Name)
	}

	slackHistory, err := client.ListSlackHistory(ctx, "#secops")
	if err != nil {
		t.Fatalf("ListSlackHistory: %v", err)
	}
	foundSummaryMsg := false
	for _, msg := range slackHistory {
		if strings.Contains(msg.Text, "SEC-102") && strings.Contains(msg.Text, "Contained SEC-102 -> Done") {
			foundSummaryMsg = true
		}
	}
	if !foundSummaryMsg {
		t.Fatalf("expected closure summary message for SEC-102 in #secops, got %+v", slackHistory)
	}

	// Cross-verify Simverse /_admin/audit captured traffic across twins.
	audit, err := client.AdminQueryAudit(ctx, url.Values{"limit": {"500"}})
	if err != nil {
		t.Fatalf("AdminQueryAudit: %v", err)
	}
	twinsSeen := map[string]bool{}
	for _, e := range audit.Entries {
		twinsSeen[e.Twin] = true
	}
	for _, expectedTwin := range []string{"github", "jira", "slack", "fw01"} {
		if !twinsSeen[expectedTwin] {
			t.Fatalf("expected Simverse audit log to contain twin %q, saw %v", expectedTwin, twinsSeen)
		}
	}

	// Verify portable export bundle CLI works against the L2 SQLite store.
	wfBin := filepath.Join("..", "..", "..", "wayfoundry.exe")
	if _, statErr := os.Stat(wfBin); statErr == nil {
		bundlePath := filepath.Join(tmp, "simops-sec102-bundle.zip")
		cmd := exec.Command(wfBin, "export", "--repo", tmp, "--out", bundlePath, startResp.RunID)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("wayfoundry export failed: %v\n%s", err, string(out))
		}
		zr, err := zip.OpenReader(bundlePath)
		if err != nil {
			t.Fatalf("open exported zip bundle: %v", err)
		}
		defer zr.Close()
		if len(zr.File) < 2 {
			t.Fatalf("expected exported bundle zip to contain multiple files, got %d", len(zr.File))
		}
	}
}

// TestSimops_Live_MonitorOnlySEC101 verifies the low/medium severity router path:
// zero approvals required, Jira transitions to "In Review", and all security controls stay untouched.
func TestSimops_Live_MonitorOnlySEC101(t *testing.T) {
	client := requireLiveSimverse(t)
	withSimverseSnapshot(t, client, "wf-e2e-monitor-sec101")

	ctx := context.Background()
	tmp := copyConfigToTemp(t)
	rt := openTestRuntime(t, tmp, "development", "L2", nil, nil)
	defer func() { _ = rt.Shutdown(ctx) }()

	inputJSON, err := os.ReadFile("input-monitor.json")
	if err != nil {
		t.Fatalf("read input-monitor.json: %v", err)
	}

	resp, err := rt.StartRun(ctx, runtime.StartRunRequest{
		GraphID:        "simops/orchestrator/incident-response/v1",
		InputJSON:      inputJSON,
		Principal:      operatorPrincipal(),
		IdempotencyKey: "e2e-sec101-start",
		Wait:           true,
	})
	if err != nil {
		t.Fatalf("StartRun SEC-101: %v", err)
	}
	if resp.Status != "succeeded" {
		rec, _ := rt.GetRun(resp.RunID)
		t.Fatalf("expected SEC-101 monitor_only run to succeed without approvals, got %q (failure=%+v)", resp.Status, rec.Failure)
	}

	jiraIssue, err := client.GetJiraIssue(ctx, "SEC-101")
	if err != nil {
		t.Fatalf("GetJiraIssue SEC-101: %v", err)
	}
	if !strings.EqualFold(jiraIssue.Fields.Status.Name, "In Review") {
		t.Fatalf("expected SEC-101 status 'In Review', got %q", jiraIssue.Fields.Status.Name)
	}

	tok1, err := client.GetGitHubToken(ctx, "tok-ci-001")
	if err != nil || tok1.Revoked {
		t.Fatalf("expected tok-ci-001 untouched on monitor_only run, got %+v err=%v", tok1, err)
	}
}

// TestSimops_Live_ChaosCrashReconcileAndJira429Retry exercises:
//   1. Crash right after Palo Alto fw01 PAN-OS commit (after_adapter_before_commit) -> L2 reopen +
//      ResumeRun -> Reconcile proves block rule exists on fw01 without issuing a duplicate PAN-OS commit!
//   2. Live Simverse HTTP 429 fault injection on Jira -> WayFoundry retries safely with IdempotencyKey.
func TestSimops_Live_ChaosCrashReconcileAndJira429Retry(t *testing.T) {
	client := requireLiveSimverse(t)
	withSimverseSnapshot(t, client, "wf-e2e-chaos")

	ctx := context.Background()

	// Part 1: Crash after adapter commit on contain-network -> Reconcile proves effect without duplicate write.
	t.Run("CrashAfterFirewallCommitReconcilesWithoutDuplicateWrite", func(t *testing.T) {
		_ = client.AdminClearAudit(ctx)
		tmp := copyConfigToTemp(t)

		var injected atomic.Bool
		faultHook := func(boundary string) error {
			if boundary == "after_adapter_before_commit" && injected.CompareAndSwap(false, true) {
				return errors.New("simulated SIGKILL after PAN-OS commit before local SQLite commit")
			}
			return nil
		}

		rt1 := openTestRuntime(t, tmp, "development", "L2", faultHook, nil)
		defer func() {
			if rt1 != nil {
				_ = rt1.Shutdown(ctx)
			}
		}()
		netInput, _ := json.Marshal(map[string]string{
			"incident_id": "INC-CHAOS-01",
			"firewall_id": "fw01",
			"switch_id":   "sw01",
			"c2_ip":       "198.51.100.44",
			"rule_name":   "block-c2-198-51-100-44",
			"switch_port": "GigabitEthernet1/0/2",
		})
		startResp, err := rt1.StartRun(ctx, runtime.StartRunRequest{
			GraphID:        "simops/task/contain-network/v1",
			InputJSON:      netInput,
			Principal:      operatorPrincipal(),
			IdempotencyKey: "chaos-net-start",
			Wait:           true,
		})
		if err != nil {
			t.Fatalf("StartRun contain-network: %v", err)
		}
		pending, err := rt1.ListReadyApprovals(startResp.RunID)
		if err != nil || len(pending) != 2 {
			rec, _ := rt1.GetRun(startResp.RunID)
			evs, _ := rt1.StreamEvents(startResp.RunID, 0)
			for _, ev := range evs {
				t.Logf("net event #%d %s data=%+v", ev.Sequence, ev.Type, ev.Data)
			}
			t.Fatalf("expected 2 pending network approvals, got %d (err=%v, status=%q, failure=%+v)", len(pending), err, rec.Status, rec.Failure)
		}

		// Approve both; the first tool execution will trigger the simulated crash right after committing to Simverse!
		for i, ap := range pending {
			_, _ = rt1.DecideApproval(ctx, runtime.DecideApprovalRequest{
				ApprovalID:     ap.ApprovalID,
				Approve:        true,
				BindingDigest:  ap.BindingDigest,
				Principal:      approverPrincipal(),
				IdempotencyKey: "chaos-net-approve-" + ap.ApprovalID,
				Reason:         "approve for chaos recovery test",
				ResumeNow:      i == len(pending)-1,
			})
		}
		_ = rt1.Shutdown(ctx)
		rt1 = nil

		if !injected.Load() {
			t.Fatalf("expected faultHook to trigger on after_adapter_before_commit")
		}

		// Reopen fresh L2 runtime (startup recovery runs automatically) and resume.
		rt2 := openTestRuntime(t, tmp, "development", "L2", nil, nil)
		defer func() { _ = rt2.Shutdown(ctx) }()

		resumed, err := rt2.ResumeRun(ctx, startResp.RunID)
		if err != nil {
			t.Fatalf("ResumeRun after crash: %v", err)
		}
		if resumed.Status != "succeeded" {
			t.Fatalf("expected recovered contain-network run to succeed, got %q (failure=%+v)", resumed.Status, resumed.Failure)
		}

		// Verify Simverse fw01 audit log recorded exactly 2 POST calls (1 config set + 1 commit)
		// across the crash + L2 reopen + Reconcile — proving zero duplicate PAN-OS writes!
		audit, err := client.AdminQueryAudit(ctx, url.Values{"twin": {"fw01"}, "limit": {"100"}})
		if err != nil {
			t.Fatalf("AdminQueryAudit fw01: %v", err)
		}
		postCount := 0
		for _, e := range audit.Entries {
			if e.Method == "POST" {
				postCount++
			}
		}
		if postCount != 2 {
			t.Fatalf("expected exactly 2 PAN-OS POST calls (1 set + 1 commit, no duplicate write after crash+reconcile), got %d (entries=%+v)", postCount, audit.Entries)
		}
	})

	// Part 2: Inject live HTTP 429 fault on Jira comments -> WayFoundry retries safely with IdempotencyKey.
	t.Run("Jira429FaultInjectionRetriesSafely", func(t *testing.T) {
		if err := client.AdminAddFault(ctx, simclient.FaultRule{
			Twin:        "jira",
			PathPrefix:  "/rest/api/3/issue/SEC-101/comment",
			HTTPStatus:  429,
			HTTPBody:    `{"errorMessages":["rate limited by simverse chaos test"]}`,
			Probability: 0.5,
		}); err != nil {
			t.Fatalf("AdminAddFault jira 429: %v", err)
		}
		defer func() { _ = client.AdminClearFaults(ctx) }()

		tmp := copyConfigToTemp(t)
		maxRetries := 10
		rt := openTestRuntime(t, tmp, "development", "L2", nil, &maxRetries)
		defer func() { _ = rt.Shutdown(ctx) }()

		inputJSON, err := os.ReadFile("input-monitor.json")
		if err != nil {
			t.Fatalf("read input-monitor.json: %v", err)
		}
		resp, err := rt.StartRun(ctx, runtime.StartRunRequest{
			GraphID:        "simops/orchestrator/incident-response/v1",
			InputJSON:      inputJSON,
			Principal:      operatorPrincipal(),
			IdempotencyKey: "chaos-jira-429-start",
			Wait:           true,
		})
		if err != nil {
			t.Fatalf("StartRun with Jira 429 chaos: %v", err)
		}
		if resp.Status != "succeeded" {
			rec, _ := rt.GetRun(resp.RunID)
			t.Fatalf("expected run to recover from Jira 429 faults and succeed, got %q (failure=%+v)", resp.Status, rec.Failure)
		}
	})
}
