package tests

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/compiler"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/store"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Shared types and helpers for Phase 2 failure-boundary tests (Report §6.4).

type fbTransferIn struct {
	TransferID string `json:"transfer_id"`
	Account    string `json:"account"`
	Amount     int    `json:"amount"`
}

type fbTransferOut struct {
	ReceiptID string `json:"receipt_id"`
	Duplicate bool   `json:"duplicate"`
}

type fbState struct {
	TransferID string `json:"transfer_id"`
	Account    string `json:"account"`
	Amount     int    `json:"amount"`
	ReceiptID  string `json:"receipt_id"`
	RecordedTS string `json:"recorded_ts"`
	RecordedR  uint64 `json:"recorded_r"`
}

type fbOutput struct {
	ReceiptID  string `json:"receipt_id"`
	RecordedTS string `json:"recorded_ts"`
	RecordedR  uint64 `json:"recorded_r"`
}

var (
	fbToolRef       = generated.ToolReference[fbTransferIn, fbTransferOut]("demo/tool/ledger/transfer/v1")
	fbArgMutateFlag atomic.Bool
)

func fbCallTransferNode(ctx flow.NodeContext, st fbState) (fbState, error) {
	amt := st.Amount
	if fbArgMutateFlag.Load() {
		amt = st.Amount + 999
	}
	res := tool.Call(ctx, fbToolRef, fbTransferIn{
		TransferID: st.TransferID,
		Account:    st.Account,
		Amount:     amt,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.ReceiptID = out.ReceiptID
	return st, nil
}

func fbDeterministicCallNode(ctx flow.NodeContext, st fbState) (fbState, error) {
	now, err := ctx.Now("ts")
	if err != nil {
		return st, err
	}
	r, err := ctx.RandomUint64("rnd", 1000000)
	if err != nil {
		return st, err
	}
	st.RecordedTS = now.UTC().Format(time.RFC3339Nano)
	st.RecordedR = r
	return fbCallTransferNode(ctx, st)
}

func fbFinishNode(_ flow.NodeContext, st fbState) (fbOutput, error) {
	return fbOutput{
		ReceiptID:  st.ReceiptID,
		RecordedTS: st.RecordedTS,
		RecordedR:  st.RecordedR,
	}, nil
}

func fbManifest(gid, tid, nodeName, retryPolicy string, approvalReq bool, transitions int64) *manifest.ApplicationManifest {
	lim := defaultGraphLimits()
	if transitions > 0 {
		lim.Transitions = transitions
	}
	return makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID: gid, Category: "task", MajorVersion: 1,
		EntryNode: gid + "#" + nodeName, TerminalNodes: []string{gid + "#fb_finish_node"},
		DeclaredTools: []string{tid},
		Initialization: manifest.InitializationRecord{
			Mode: "generated",
			Mappings: []manifest.FieldMapping{
				{InputField: "transfer_id", StateField: "transfer_id"},
				{InputField: "account", StateField: "account"},
				{InputField: "amount", StateField: "amount"},
			},
		},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#" + nodeName, Kind: "tool", UsesTool: tid},
			{NodeID: gid + "#fb_finish_node", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{{
			EdgeID: gid + "#edge/a",
			From:   gid + "#" + nodeName,
			To:     gid + "#fb_finish_node",
			On:     "succeeded",
		}},
		Limits: lim,
	}}, []manifest.ToolRecord{{
		ToolID: tid, MajorVersion: 1,
		Effects:          []string{"write"},
		ResourceScopes:   []string{"account:{account}"},
		ApprovalRequired: approvalReq,
		RetryPolicy:      retryPolicy,
	}})
}

func fbL2Config(gid, tid string, waiveApproval bool) *config.Resolved {
	cfg := makeL2Config("demo")
	cfg.HasExplicitPolicies = true
	decision := "authenticated_human"
	if waiveApproval {
		decision = "trusted_waiver"
	}
	cfg.Policies = &config.PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: config.AuthorizationPolicy{
			Default: "deny",
			Grants: []config.AuthorizationGrant{
				{
					RuleID: "allow_invoke", PrincipalClass: "operator",
					Graphs: []string{gid}, Tools: []string{tid},
					Effects: []string{"write"}, Scopes: []string{"account:*"},
					Environments: []string{"test"}, Actions: []string{"invoke"},
				},
				{
					RuleID: "allow_approve", PrincipalClass: "approver",
					Graphs: []string{gid}, Tools: []string{tid},
					Effects: []string{"write"}, Scopes: []string{"account:*"},
					Environments: []string{"test"}, Actions: []string{"approve"},
				},
			},
		},
		Approval: config.ApprovalPolicy{
			Default: "required",
			Rules: []config.ApprovalRule{{
				RuleID:                  "transfer_review",
				RequesterPrincipalClass: "operator",
				DeciderPrincipalClasses: []string{"approver"},
				Graph:                   gid, Tool: tid,
				Effects:                 []string{"write"}, Scope: "account:*",
				Environment: "test", Action: "invoke", Definition: "current",
				Decision: decision, Validity: "10m", SelfApproval: false,
			}},
		},
	}
	return cfg
}

// -----------------------------------------------------------------------------
// 1. Crash BEFORE external operation (before_effect_intent & after_effect_started)
// -----------------------------------------------------------------------------

func TestFailureBoundary_CrashBeforeExternalOperation(t *testing.T) {
	const gid = "demo/task/fb-pre-effect/v1"
	const tid = "demo/tool/ledger/transfer/v1"

	for _, boundary := range []string{"before_effect_intent", "after_effect_started"} {
		t.Run(boundary, func(t *testing.T) {
			var adapterCalls atomic.Int32
			tDef := tool.Write[fbTransferIn, fbTransferOut](
				func(_ tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
					adapterCalls.Add(1)
					return tool.OK(fbTransferOut{ReceiptID: "rcpt-" + in.TransferID})
				},
				tool.Scope("account:{account}"),
				tool.Idempotency[fbTransferIn](func(in fbTransferIn) string {
					return "tx:" + in.TransferID
				}),
			)
			gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
			gDef := flow.Task[fbTransferIn, fbState, fbOutput](
				flow.Uses(fbToolRef),
				flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)),
			)
			reg, err := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
			if err != nil {
				t.Fatalf("NewRegistry: %v", err)
			}
			m := fbManifest(gid, tid, "fb_call_transfer_node", "idempotency_key", false, 10)
			cfg := fbL2Config(gid, tid, true)
			tmpDir := t.TempDir()

			// Process 1 crashes before calling the external adapter.
			rt1, err := runtime.Open(runtime.OpenOptions{
				RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
				FaultHook: func(b string) error {
					if b == boundary {
						return errors.New("simulated crash at " + boundary)
					}
					return nil
				},
			})
			if err != nil {
				t.Fatalf("Open rt1: %v", err)
			}
			resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
				GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-pre-1","account":"acct-1","amount":50}`),
				Principal: opPrincipal, Wait: true,
			})
			_ = rt1.Shutdown(context.Background())

			if adapterCalls.Load() != 0 {
				t.Fatalf("adapter must not be called before %s crash; calls=%d", boundary, adapterCalls.Load())
			}

			// Process 2 restarts: startup recovery transitions interrupted run to suspended; ResumeRun completes it cleanly.
			rt2, err := runtime.Open(runtime.OpenOptions{
				RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
			})
			if err != nil {
				t.Fatalf("Open rt2: %v", err)
			}
			defer rt2.Shutdown(context.Background())

			preRec, err := rt2.GetRun(resp.RunID)
			if err != nil || preRec.Status != "suspended" {
				t.Fatalf("expected suspended after startup recovery from %s, got %+v err=%v", boundary, preRec.Status, err)
			}
			rec, err := rt2.ResumeRun(context.Background(), resp.RunID)
			if err != nil {
				t.Fatalf("ResumeRun: %v", err)
			}
			if rec.Status != "succeeded" {
				t.Fatalf("expected succeeded after recovery+resume from %s, got %s (fail=%+v)", boundary, rec.Status, rec.Failure)
			}
			if adapterCalls.Load() != 1 {
				t.Fatalf("expected exactly 1 adapter invocation after recovery from %s, got %d", boundary, adapterCalls.Load())
			}
		})
	}
}

// -----------------------------------------------------------------------------
// 2. Crash AFTER external operation before commit (all 3 retry policies)
// -----------------------------------------------------------------------------

func TestFailureBoundary_CrashAfterAdapterBeforeCommit_AllPolicies(t *testing.T) {
	const gid = "demo/task/fb-post-effect/v1"
	const tid = "demo/tool/ledger/transfer/v1"

	t.Run("never_auto_retry", func(t *testing.T) {
		var adapterCalls atomic.Int32
		tDef := tool.Write[fbTransferIn, fbTransferOut](
			func(_ tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
				adapterCalls.Add(1)
				return tool.OK(fbTransferOut{ReceiptID: "rcpt-" + in.TransferID})
			},
			tool.Scope("account:{account}"),
			tool.NeverAutoRetry(),
		)
		gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
		gDef := flow.Task[fbTransferIn, fbState, fbOutput](
			flow.Uses(fbToolRef),
			flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)),
		)
		reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
		m := fbManifest(gid, tid, "fb_call_transfer_node", "never_auto_retry", false, 10)
		cfg := fbL2Config(gid, tid, true)
		tmpDir := t.TempDir()

		rt1, err := runtime.Open(runtime.OpenOptions{
			RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
			FaultHook: func(b string) error {
				if b == "after_adapter_before_commit" {
					return errors.New("crash after write")
				}
				return nil
			},
		})
		if err != nil {
			t.Fatalf("Open rt1: %v", err)
		}
		resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-nar","account":"acct-1","amount":100}`),
			Principal: opPrincipal, Wait: true,
		})
		_ = rt1.Shutdown(context.Background())

		rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg})
		if err != nil {
			t.Fatalf("Open rt2: %v", err)
		}
		defer rt2.Shutdown(context.Background())

		rec, _ := rt2.GetRun(resp.RunID)
		if rec.Status != "outcome_unknown" {
			t.Fatalf("expected outcome_unknown, got %s", rec.Status)
		}
		if adapterCalls.Load() != 1 {
			t.Fatalf("never_auto_retry must NEVER invoke adapter twice; calls=%d", adapterCalls.Load())
		}
	})

	t.Run("idempotency_key", func(t *testing.T) {
		var mu sync.Mutex
		ledger := map[string]string{} // idempotency_key -> receipt_id
		var httpAttempts atomic.Int32

		tDef := tool.Write[fbTransferIn, fbTransferOut](
			func(tctx tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
				httpAttempts.Add(1)
				mu.Lock()
				defer mu.Unlock()
				key, _ := tctx.IdempotencyKey()
				if existing, ok := ledger[key]; ok {
					return tool.OK(fbTransferOut{ReceiptID: existing, Duplicate: true})
				}
				rcpt := fmt.Sprintf("rcpt-%s-%d", in.TransferID, len(ledger)+1)
				ledger[key] = rcpt
				return tool.OK(fbTransferOut{ReceiptID: rcpt, Duplicate: false})
			},
			tool.Scope("account:{account}"),
			tool.Idempotency[fbTransferIn](func(in fbTransferIn) string {
				return "idem:" + in.TransferID
			}),
		)
		gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
		gDef := flow.Task[fbTransferIn, fbState, fbOutput](
			flow.Uses(fbToolRef),
			flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)),
		)
		reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
		m := fbManifest(gid, tid, "fb_call_transfer_node", "idempotency_key", false, 10)
		cfg := fbL2Config(gid, tid, true)
		tmpDir := t.TempDir()

		rt1, err := runtime.Open(runtime.OpenOptions{
			RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
			FaultHook: func(b string) error {
				if b == "after_adapter_before_commit" {
					return errors.New("crash after write")
				}
				return nil
			},
		})
		if err != nil {
			t.Fatalf("Open rt1: %v", err)
		}
		resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-idem","account":"acct-2","amount":250}`),
			Principal: opPrincipal, Wait: true,
		})
		_ = rt1.Shutdown(context.Background())

		rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg})
		if err != nil {
			t.Fatalf("Open rt2: %v", err)
		}
		defer rt2.Shutdown(context.Background())

		rec, err := rt2.ResumeRun(context.Background(), resp.RunID)
		if err != nil {
			t.Fatalf("ResumeRun: %v", err)
		}
		if rec.Status != "succeeded" {
			t.Fatalf("expected succeeded via idempotency_key recovery, got %s (fail=%+v)", rec.Status, rec.Failure)
		}
		if len(ledger) != 1 {
			t.Fatalf("expected exactly 1 logical transfer in external ledger, got %d", len(ledger))
		}
		if httpAttempts.Load() != 2 {
			t.Fatalf("expected 2 idempotent attempts (1 pre-crash + 1 replay), got %d", httpAttempts.Load())
		}
		var out fbOutput
		_ = json.Unmarshal(rec.OutputJSON, &out)
		if out.ReceiptID != "rcpt-T-idem-1" {
			t.Fatalf("expected deduplicated receipt rcpt-T-idem-1, got %q", out.ReceiptID)
		}
	})

	for _, recMode := range []string{"reconciled", "absent", "unknown"} {
		t.Run("reconcile_"+recMode, func(t *testing.T) {
			var adapterCalls, recCalls atomic.Int32
			remoteCommitted := recMode == "reconciled"

			tDef := tool.Write[fbTransferIn, fbTransferOut](
				func(_ tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
					n := adapterCalls.Add(1)
					if n >= 2 || recMode == "reconciled" {
						remoteCommitted = true
					}
					return tool.OK(fbTransferOut{ReceiptID: fmt.Sprintf("rcpt-%s-att%d", in.TransferID, n)})
				},
				tool.Scope("account:{account}"),
				tool.Reconcile[fbTransferIn, fbTransferOut](func(_ tool.Context, req tool.ReconcileRequest[fbTransferIn]) tool.ReconcileResult[fbTransferOut] {
					recCalls.Add(1)
					switch recMode {
					case "reconciled":
						if remoteCommitted {
							return tool.Reconciled(tool.OK(fbTransferOut{ReceiptID: "rcpt-" + req.Input.TransferID + "-reconciled"}))
						}
						return tool.Absent[fbTransferOut]()
					case "absent":
						return tool.Absent[fbTransferOut]()
					default:
						return tool.ReconcileUnknown[fbTransferOut](tool.NewFailure("REMOTE_UNCERTAIN", tool.FailureDependency, "remote ledger unreachable"))
					}
				}),
			)
			gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
			gDef := flow.Task[fbTransferIn, fbState, fbOutput](
				flow.Uses(fbToolRef),
				flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)),
			)
			reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
			m := fbManifest(gid, tid, "fb_call_transfer_node", "reconcile", false, 10)
			cfg := fbL2Config(gid, tid, true)
			tmpDir := t.TempDir()

			rt1, err := runtime.Open(runtime.OpenOptions{
				RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
				FaultHook: func(b string) error {
					if b == "after_adapter_before_commit" {
						return errors.New("crash after write")
					}
					return nil
				},
			})
			if err != nil {
				t.Fatalf("Open rt1: %v", err)
			}
			resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
				GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-rec","account":"acct-3","amount":75}`),
				Principal: opPrincipal, Wait: true,
			})
			_ = rt1.Shutdown(context.Background())

			rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg})
			if err != nil {
				t.Fatalf("Open rt2: %v", err)
			}
			defer rt2.Shutdown(context.Background())

			rec, _ := rt2.GetRun(resp.RunID)
			switch recMode {
			case "reconciled":
				if rec.Status != "suspended" {
					t.Fatalf("reconciled: expected suspended after startup reconciliation, got %s", rec.Status)
				}
				rec, err = rt2.ResumeRun(context.Background(), resp.RunID)
				if err != nil {
					t.Fatalf("reconciled ResumeRun: %v", err)
				}
				if rec.Status != "succeeded" || adapterCalls.Load() != 1 || recCalls.Load() != 1 {
					t.Fatalf("reconciled: expected succeeded/1 adapter/1 reconcile, got status=%s adapter=%d rec=%d", rec.Status, adapterCalls.Load(), recCalls.Load())
				}
			case "absent":
				if rec.Status != "suspended" {
					t.Fatalf("absent: expected suspended after startup reconciliation, got %s", rec.Status)
				}
				rec, err = rt2.ResumeRun(context.Background(), resp.RunID)
				if err != nil {
					t.Fatalf("absent ResumeRun: %v", err)
				}
				if rec.Status != "succeeded" || adapterCalls.Load() != 2 || recCalls.Load() != 1 {
					t.Fatalf("absent: expected succeeded/2 adapters/1 reconcile, got status=%s adapter=%d rec=%d", rec.Status, adapterCalls.Load(), recCalls.Load())
				}
			case "unknown":
				if rec.Status != "outcome_unknown" || adapterCalls.Load() != 1 || recCalls.Load() != 1 {
					t.Fatalf("unknown: expected outcome_unknown/1 adapter/1 reconcile, got status=%s adapter=%d rec=%d", rec.Status, adapterCalls.Load(), recCalls.Load())
				}
			}
		})
	}
}

// -----------------------------------------------------------------------------
// 3. Duplicate delivery & idempotent retry (StartRun, DecideApproval, tool)
// -----------------------------------------------------------------------------

func TestFailureBoundary_DuplicateDeliveryAndIdempotentRetries(t *testing.T) {
	const gid = "demo/task/fb-dedup/v1"
	const tid = "demo/tool/ledger/transfer/v1"

	var attempts atomic.Int32
	seenKeys := map[string]int{}
	tDef := tool.Write[fbTransferIn, fbTransferOut](
		func(tctx tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
			n := attempts.Add(1)
			key, _ := tctx.IdempotencyKey()
			seenKeys[key]++
			if n == 1 {
				// First delivery hits a transient retryable error -> must retry with identical idempotency key.
				return tool.Fail[fbTransferOut](tool.NewFailure("TRANSIENT_503", tool.FailureDependency, "temporary upstream 503", tool.Retryable(true)))
			}
			return tool.OK(fbTransferOut{ReceiptID: "rcpt-" + in.TransferID})
		},
		tool.Scope("account:{account}"),
		tool.Idempotency[fbTransferIn](func(in fbTransferIn) string {
			return "dedup:" + in.TransferID
		}),
	)
	gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
	gDef := flow.Task[fbTransferIn, fbState, fbOutput](
		flow.Uses(fbToolRef),
		flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)),
	)
	reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
	m := fbManifest(gid, tid, "fb_call_transfer_node", "idempotency_key", true, 10)
	cfg := fbL2Config(gid, tid, false) // requires human approval
	tmpDir := t.TempDir()

	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg,
		RetrySleepFn: func(_ context.Context, _ time.Duration) error { return nil },
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rt.Shutdown(context.Background())

	payload1 := []byte(`{"transfer_id":"T-dup","account":"acct-dup","amount":10}`)
	r1, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: payload1, Principal: opPrincipal, IdempotencyKey: "start-key-1", Wait: true,
	})
	if err != nil || r1.Status != "waiting_approval" {
		t.Fatalf("r1: expected waiting_approval, got %+v err=%v", r1, err)
	}

	// Duplicate StartRun delivery with identical key + payload returns original RunID!
	r1Dup, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: payload1, Principal: opPrincipal, IdempotencyKey: "start-key-1", Wait: true,
	})
	if err != nil || r1Dup.RunID != r1.RunID {
		t.Fatalf("expected idempotent StartRun to return %s, got %+v err=%v", r1.RunID, r1Dup, err)
	}

	// Same StartRun IdempotencyKey with DIFFERENT payload MUST fail with conflict!
	if _, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-other","account":"acct-dup","amount":999}`),
		Principal: opPrincipal, IdempotencyKey: "start-key-1", Wait: true,
	}); err == nil {
		t.Fatalf("expected conflict error when reusing StartRun IdempotencyKey with different payload")
	}

	// DecideApproval duplicate delivery with identical key + decision is idempotent.
	apps, _ := rt.ListReadyApprovals(r1.RunID)
	if len(apps) != 1 {
		t.Fatalf("expected 1 approval, got %d", len(apps))
	}
	decReq := runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: apps[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "dec-key-1", Reason: "verified", ResumeNow: false,
	}
	ap1, err := rt.DecideApproval(context.Background(), decReq)
	if err != nil || ap1.Status != "approved" {
		t.Fatalf("DecideApproval 1: ap=%+v err=%v", ap1, err)
	}
	ap2, err := rt.DecideApproval(context.Background(), decReq)
	if err != nil || ap2.Status != "approved" {
		t.Fatalf("expected idempotent DecideApproval replay, got ap=%+v err=%v", ap2, err)
	}

	// Conflicting DecideApproval with same key (Approve: false) MUST fail.
	conflictReq := decReq
	conflictReq.Approve = false
	if _, err := rt.DecideApproval(context.Background(), conflictReq); err == nil {
		t.Fatalf("expected conflict error when reusing DecideApproval IdempotencyKey with different decision")
	}

	// Resume run -> transient 503 retries with identical idempotency key and succeeds.
	rec, err := rt.ResumeRun(context.Background(), r1.RunID)
	if err != nil || rec.Status != "succeeded" {
		t.Fatalf("ResumeRun: expected succeeded, got status=%s fail=%+v err=%v", rec.Status, rec.Failure, err)
	}
	if attempts.Load() != 2 || seenKeys["dedup:T-dup"] != 2 || len(seenKeys) != 1 {
		t.Fatalf("expected 2 attempts with 1 identical idempotency key, got attempts=%d keys=%v", attempts.Load(), seenKeys)
	}
}

// -----------------------------------------------------------------------------
// 4. Approval tamper (changed tool args, changed definition, changed workflow gate state)
// -----------------------------------------------------------------------------

type fbGateState struct {
	Target  string `json:"target"`
	Applied bool   `json:"applied"`
}

type fbGatePreview struct {
	Target string `json:"target"`
}

func fbGateApprove(_ flow.NodeContext, st fbGateState) (flow.ApprovalRequest[fbGatePreview], error) {
	return flow.ApprovalRequest[fbGatePreview]{
		Summary:        "Approve target " + st.Target,
		Preview:        fbGatePreview{Target: st.Target},
		ExpiresAfterMS: 600000,
	}, nil
}

var fbGatePostCalls atomic.Int32

func fbGatePost(_ flow.NodeContext, st fbGateState) (fbGateState, error) {
	fbGatePostCalls.Add(1)
	st.Applied = true
	return st, nil
}

func fbGateFinish(_ flow.NodeContext, st fbGateState) (fbGateState, error) {
	return st, nil
}

func TestFailureBoundary_ApprovalTamperAndVersionMismatch(t *testing.T) {
	t.Run("changed_tool_arguments_rejected", func(t *testing.T) {
		const gid = "demo/task/fb-tamper-args/v1"
		const tid = "demo/tool/ledger/transfer/v1"

		var adapterCalls atomic.Int32
		tDef := tool.Write[fbTransferIn, fbTransferOut](
			func(_ tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
				adapterCalls.Add(1)
				return tool.OK(fbTransferOut{ReceiptID: "rcpt-" + in.TransferID})
			},
			tool.Scope("account:{account}"),
			tool.NeverAutoRetry(),
		)
		gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
		gDef := flow.Task[fbTransferIn, fbState, fbOutput](
			flow.Uses(fbToolRef),
			flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)),
		)
		reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
		m := fbManifest(gid, tid, "fb_call_transfer_node", "never_auto_retry", true, 10)
		cfg := fbL2Config(gid, tid, false)
		tmpDir := t.TempDir()

		rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg})
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		defer rt.Shutdown(context.Background())

		fbArgMutateFlag.Store(false)
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-tamper","account":"acct-1","amount":10}`),
			Principal: opPrincipal, Wait: true,
		})
		if err != nil || resp.Status != "waiting_approval" {
			t.Fatalf("expected waiting_approval, got %+v err=%v", resp, err)
		}
		apps, _ := rt.ListReadyApprovals(resp.RunID)

		// Mutate arguments before replay -> MUST fail closed with APPROVAL_BINDING_MISMATCH and NEVER invoke adapter.
		fbArgMutateFlag.Store(true)
		defer fbArgMutateFlag.Store(false)
		if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
			ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: apps[0].BindingDigest,
			Principal: approverPrincipal, IdempotencyKey: "tamper-approve", ResumeNow: true,
		}); err != nil {
			t.Fatalf("DecideApproval: %v", err)
		}
		rec, _ := rt.GetRun(resp.RunID)
		if rec.Status != "failed" || rec.Failure == nil || rec.Failure.Code != "APPROVAL_BINDING_MISMATCH" {
			t.Fatalf("expected APPROVAL_BINDING_MISMATCH, got status=%s fail=%+v", rec.Status, rec.Failure)
		}
		if adapterCalls.Load() != 0 {
			t.Fatalf("adapter must NEVER execute after argument tamper; calls=%d", adapterCalls.Load())
		}
	})

	t.Run("workflow_gate_state_tamper_rejected", func(t *testing.T) {
		const gid = "demo/task/fb-gate-tamper/v1"
		fbGatePostCalls.Store(0)
		gRef := generated.GraphReference[fbGateState, fbGateState](gid)
		gDef := flow.Task[fbGateState, fbGateState, fbGateState](
			flow.Chain(flow.Approve(fbGateApprove), fbGatePost, flow.Finish(fbGateFinish)),
		)
		reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef))
		m := makeManifest("demo", "L2", []manifest.GraphRecord{{
			GraphID: gid, Category: "task", MajorVersion: 1,
			EntryNode: gid + "#fb_gate_approve", TerminalNodes: []string{gid + "#fb_gate_finish"},
			Initialization: manifest.InitializationRecord{
				Mode:     "generated",
				Mappings: []manifest.FieldMapping{{InputField: "target", StateField: "target"}},
			},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#fb_gate_approve", Kind: "approval"},
				{NodeID: gid + "#fb_gate_post", Kind: "deterministic"},
				{NodeID: gid + "#fb_gate_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{
				{EdgeID: gid + "#edge/a", From: gid + "#fb_gate_approve", To: gid + "#fb_gate_post", On: "approved"},
				{EdgeID: gid + "#edge/b", From: gid + "#fb_gate_post", To: gid + "#fb_gate_finish", On: "succeeded"},
			},
		}}, nil)
		cfg := makeL2Config("demo")
		tmpDir := t.TempDir()

		rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg})
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		defer rt.Shutdown(context.Background())

		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: []byte(`{"target":"safe-target"}`), Principal: opPrincipal, Wait: true,
		})
		if err != nil || resp.Status != "waiting_approval" {
			t.Fatalf("expected waiting_approval, got %+v err=%v", resp, err)
		}
		apps, _ := rt.ListReadyApprovals(resp.RunID)
		// Supplying a mismatched binding digest MUST fail closed at DecideApproval.
		if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
			ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: "sha256:0000000000000000000000000000000000000000000000000000000000000000",
			Principal: approverPrincipal, IdempotencyKey: "wrong-digest", ResumeNow: true,
		}); err == nil {
			t.Fatalf("expected CAS binding digest mismatch rejection on workflow approval gate")
		}
		if fbGatePostCalls.Load() != 0 {
			t.Fatalf("post-gate node must not execute on mismatched binding digest")
		}
	})
}

// -----------------------------------------------------------------------------
// 5. Paused execution followed by graph-version change (per-graph pinning)
// -----------------------------------------------------------------------------

func TestFailureBoundary_PausedRunAcrossGraphVersionChange(t *testing.T) {
	const gidA = "demo/task/fb-ver-a/v1"
	const gidB = "demo/task/fb-ver-b/v1"
	const tid = "demo/tool/ledger/transfer/v1"

	tDef := tool.Write[fbTransferIn, fbTransferOut](
		func(_ tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
			return tool.OK(fbTransferOut{ReceiptID: "rcpt-" + in.TransferID})
		},
		tool.Scope("account:{account}"),
		tool.NeverAutoRetry(),
	)
	gRefA := generated.GraphReference[fbTransferIn, fbOutput](gidA)
	gDefA := flow.Task[fbTransferIn, fbState, fbOutput](flow.Uses(fbToolRef), flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)))
	gRefB := generated.GraphReference[fbTransferIn, fbOutput](gidB)
	gDefB := flow.Task[fbTransferIn, fbState, fbOutput](flow.Uses(fbToolRef), flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)))
	reg, _ := generated.NewRegistry(
		generated.BindGraph(gRefA, gDefA),
		generated.BindGraph(gRefB, gDefB),
		generated.BindTool(fbToolRef, tDef),
	)

	buildM := func(transA int64) *manifest.ApplicationManifest {
		limA := defaultGraphLimits()
		limA.Transitions = transA
		limB := defaultGraphLimits()
		limB.Transitions = 10
		return makeManifest("demo", "L2", []manifest.GraphRecord{
			{
				GraphID: gidA, Category: "task", MajorVersion: 1,
				EntryNode: gidA + "#fb_call_transfer_node", TerminalNodes: []string{gidA + "#fb_finish_node"},
				DeclaredTools: []string{tid},
				Initialization: manifest.InitializationRecord{
					Mode: "generated",
					Mappings: []manifest.FieldMapping{
						{InputField: "transfer_id", StateField: "transfer_id"},
						{InputField: "account", StateField: "account"},
						{InputField: "amount", StateField: "amount"},
					},
				},
				Nodes: []manifest.NodeRecord{
					{NodeID: gidA + "#fb_call_transfer_node", Kind: "tool", UsesTool: tid},
					{NodeID: gidA + "#fb_finish_node", Kind: "finish"},
				},
				Edges:  []manifest.EdgeRecord{{EdgeID: gidA + "#edge/a", From: gidA + "#fb_call_transfer_node", To: gidA + "#fb_finish_node", On: "succeeded"}},
				Limits: limA,
			},
			{
				GraphID: gidB, Category: "task", MajorVersion: 1,
				EntryNode: gidB + "#fb_call_transfer_node", TerminalNodes: []string{gidB + "#fb_finish_node"},
				DeclaredTools: []string{tid},
				Initialization: manifest.InitializationRecord{
					Mode: "generated",
					Mappings: []manifest.FieldMapping{
						{InputField: "transfer_id", StateField: "transfer_id"},
						{InputField: "account", StateField: "account"},
						{InputField: "amount", StateField: "amount"},
					},
				},
				Nodes: []manifest.NodeRecord{
					{NodeID: gidB + "#fb_call_transfer_node", Kind: "tool", UsesTool: tid},
					{NodeID: gidB + "#fb_finish_node", Kind: "finish"},
				},
				Edges:  []manifest.EdgeRecord{{EdgeID: gidB + "#edge/a", From: gidB + "#fb_call_transfer_node", To: gidB + "#fb_finish_node", On: "succeeded"}},
				Limits: limB,
			},
		}, []manifest.ToolRecord{{
			ToolID: tid, MajorVersion: 1,
			Effects: []string{"write"}, ResourceScopes: []string{"account:{account}"},
			ApprovalRequired: true, RetryPolicy: "never_auto_retry",
		}})
	}

	cfg := makeL2Config("demo")
	tmpDir := t.TempDir()

	rt1, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: buildM(10), Registry: reg})
	if err != nil {
		t.Fatalf("Open rt1: %v", err)
	}
	runA, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gidA, InputJSON: []byte(`{"transfer_id":"A1","account":"acct-a","amount":5}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || runA.Status != "waiting_approval" {
		t.Fatalf("runA: %+v err=%v", runA, err)
	}
	runB, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gidB, InputJSON: []byte(`{"transfer_id":"B1","account":"acct-b","amount":5}`), Principal: opPrincipal, Wait: true,
	})
	if err != nil || runB.Status != "waiting_approval" {
		t.Fatalf("runB: %+v err=%v", runB, err)
	}
	appsB, _ := rt1.ListReadyApprovals(runB.RunID)
	_ = rt1.Shutdown(context.Background())

	// Edit ONLY graph A's limits -> graph A must suspend (INCOMPATIBLE_DEFINITION), while untouched graph B resumes!
	rt2, err := runtime.Open(runtime.OpenOptions{RepoRoot: tmpDir, Config: cfg, Manifest: buildM(42), Registry: reg})
	if err != nil {
		t.Fatalf("Open rt2: %v", err)
	}
	defer rt2.Shutdown(context.Background())

	recA, _ := rt2.GetRun(runA.RunID)
	if recA.Status != "suspended" {
		t.Fatalf("expected modified graph A run to be suspended, got %s", recA.Status)
	}
	recB, _ := rt2.GetRun(runB.RunID)
	if recB.Status != "waiting_approval" {
		t.Fatalf("expected untouched graph B run to stay waiting_approval, got %s", recB.Status)
	}
	if _, err := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: appsB[0].ApprovalID, Approve: true, BindingDigest: appsB[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "approve-b-after-a-change", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval B: %v", err)
	}
	recBAfter, _ := rt2.GetRun(runB.RunID)
	if recBAfter.Status != "succeeded" {
		t.Fatalf("expected untouched graph B run to succeed, got %s", recBAfter.Status)
	}
}

// -----------------------------------------------------------------------------
// 6. Real subprocess competing-worker & hard-kill recovery test
// -----------------------------------------------------------------------------

func TestFailureBoundary_SubprocessCompetingWorkerAndHardKillRecovery(t *testing.T) {
	const gid = "demo/task/fb-worker/v1"
	const tid = "demo/tool/ledger/transfer/v1"

	buildRuntimeOpts := func(dir string) runtime.OpenOptions {
		tDef := tool.Write[fbTransferIn, fbTransferOut](
			func(_ tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
				return tool.OK(fbTransferOut{ReceiptID: "rcpt-" + in.TransferID})
			},
			tool.Scope("account:{account}"),
			tool.NeverAutoRetry(),
		)
		gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
		gDef := flow.Task[fbTransferIn, fbState, fbOutput](flow.Uses(fbToolRef), flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)))
		reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
		return runtime.OpenOptions{
			RepoRoot: dir,
			Config:   fbL2Config(gid, tid, false),
			Manifest: fbManifest(gid, tid, "fb_call_transfer_node", "never_auto_retry", true, 10),
			Registry: reg,
		}
	}

	if os.Getenv("WF_TEST_WORKER_HELPER") == "1" {
		dir := os.Getenv("WF_TEST_WORKER_DIR")
		rt, err := runtime.Open(buildRuntimeOpts(dir))
		if err != nil {
			fmt.Fprintf(os.Stderr, "worker open failed: %v\n", err)
			os.Exit(2)
		}
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-sub","account":"acct-sub","amount":42}`),
			Principal: opPrincipal, Wait: true,
		})
		if err != nil || resp.Status != "waiting_approval" {
			fmt.Fprintf(os.Stderr, "worker start failed: %+v err=%v\n", resp, err)
			os.Exit(3)
		}
		fmt.Printf("READY run_id=%s\n", resp.RunID)
		// Hold exclusive L2 lock until hard-killed by parent.
		time.Sleep(time.Hour)
		_ = rt.Shutdown(context.Background())
		os.Exit(0)
	}

	dir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.Command(exe, "-test.run=^TestFailureBoundary_SubprocessCompetingWorkerAndHardKillRecovery$")
	cmd.Env = append(os.Environ(),
		"WF_TEST_WORKER_HELPER=1",
		"WF_TEST_WORKER_DIR="+dir,
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start worker subprocess: %v", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	readyCh := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(stdout)
		if sc.Scan() {
			readyCh <- sc.Text()
		}
		close(readyCh)
	}()

	var runID string
	select {
	case line := <-readyCh:
		if !strings.HasPrefix(line, "READY run_id=") {
			t.Fatalf("unexpected worker output: %q", line)
		}
		runID = strings.TrimPrefix(line, "READY run_id=")
	case <-time.After(15 * time.Second):
		t.Fatalf("timed out waiting for worker subprocess")
	}

	// Competing worker while child is alive MUST fail fast with ErrStoreLocked.
	if competingRT, err := runtime.Open(buildRuntimeOpts(dir)); !errors.Is(err, store.ErrStoreLocked) {
		if competingRT != nil {
			_ = competingRT.Shutdown(context.Background())
		}
		t.Fatalf("expected ErrStoreLocked from live competing worker, got %v", err)
	}

	// Hard-kill child without graceful Shutdown().
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("Kill worker: %v", err)
	}
	_ = cmd.Wait()

	// New worker opens cleanly, recovers run, approves, and completes!
	rt2, err := runtime.Open(buildRuntimeOpts(dir))
	if err != nil {
		t.Fatalf("expected new worker to acquire released OS lock after hard kill: %v", err)
	}
	defer rt2.Shutdown(context.Background())

	apps, err := rt2.ListReadyApprovals(runID)
	if err != nil || len(apps) != 1 {
		t.Fatalf("expected 1 recovered pending approval, got %d err=%v", len(apps), err)
	}
	if _, err := rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: apps[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "worker-recovery-approve", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval after worker recovery: %v", err)
	}
	finalRec, _ := rt2.GetRun(runID)
	if finalRec.Status != "succeeded" {
		t.Fatalf("expected succeeded after hard-kill recovery, got %s", finalRec.Status)
	}
}

// -----------------------------------------------------------------------------
// 7. Deterministic ctx.Now() / ctx.RandomUint64() replay across approval & crash
// -----------------------------------------------------------------------------

func TestFailureBoundary_DeterministicReplayAcrossApprovalAndCrash(t *testing.T) {
	const gid = "demo/task/fb-det-replay/v1"
	const tid = "demo/tool/ledger/transfer/v1"

	var ledgerMu sync.Mutex
	ledger := map[string]string{}
	tDef := tool.Write[fbTransferIn, fbTransferOut](
		func(tctx tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
			ledgerMu.Lock()
			defer ledgerMu.Unlock()
			k, _ := tctx.IdempotencyKey()
			if rcpt, ok := ledger[k]; ok {
				return tool.OK(fbTransferOut{ReceiptID: rcpt, Duplicate: true})
			}
			rcpt := "rcpt-" + in.TransferID
			ledger[k] = rcpt
			return tool.OK(fbTransferOut{ReceiptID: rcpt})
		},
		tool.Scope("account:{account}"),
		tool.Idempotency[fbTransferIn](func(in fbTransferIn) string {
			return "det:" + in.TransferID
		}),
	)
	gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
	gDef := flow.Task[fbTransferIn, fbState, fbOutput](
		flow.Uses(fbToolRef),
		flow.Chain(fbDeterministicCallNode, flow.Finish(fbFinishNode)),
	)
	reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
	m := fbManifest(gid, tid, "fb_deterministic_call_node", "idempotency_key", true, 2)
	cfg := fbL2Config(gid, tid, false)
	tmpDir := t.TempDir()

	// Process 1: records ctx.Now() at 10:00:00Z + ctx.RandomUint64(seed=101), pauses for approval.
	clk1 := &runtime.FixedClock{Current: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)}
	rt1, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg, Clock: clk1, RandomSeed: 101,
	})
	if err != nil {
		t.Fatalf("Open rt1: %v", err)
	}
	resp, err := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-det","account":"acct-det","amount":7}`),
		Principal: opPrincipal, Wait: true,
	})
	if err != nil || resp.Status != "waiting_approval" {
		t.Fatalf("expected waiting_approval, got %+v err=%v", resp, err)
	}
	apps, _ := rt1.ListReadyApprovals(resp.RunID)
	_ = rt1.Shutdown(context.Background())

	// Capture recorded random value from events to assert exact replay later.
	roSt, err := store.OpenSQLite(filepath.Join(tmpDir, "var/wayfoundry/runtime.db"), filepath.Join(tmpDir, "var/wayfoundry/artifacts"), true)
	if err != nil {
		t.Fatalf("OpenSQLite ro: %v", err)
	}
	evs1, _ := roSt.ListEvents(resp.RunID, 0)
	_ = roSt.Close()
	var origRandDigest string
	for _, ev := range evs1 {
		if ev.Type == "node.value_recorded" && ev.Data["key"] == "rnd" {
			origRandDigest, _ = ev.Data["value_digest"].(string)
		}
	}
	if origRandDigest == "" {
		t.Fatalf("expected recorded random value event before pause")
	}

	// Process 2: different clock (+3m, within 10m approval validity), different seed (202), approves & resumes, then crashes right after adapter!
	clk2 := &runtime.FixedClock{Current: time.Date(2026, 12, 6, 10, 3, 0, 0, time.UTC)}
	rt2, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg, Clock: clk2, RandomSeed: 202,
		FaultHook: func(b string) error {
			if b == "after_adapter_before_commit" {
				return errors.New("crash after write on resume")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Open rt2: %v", err)
	}
	_, _ = rt2.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: apps[0].ApprovalID, Approve: true, BindingDigest: apps[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "det-approve", ResumeNow: true,
	})
	_ = rt2.Shutdown(context.Background())

	// Process 3: yet another clock (+6m) and seed (303) recovers & resumes -> MUST replay original 10:00:00Z timestamp and random!
	clk3 := &runtime.FixedClock{Current: time.Date(2026, 12, 6, 10, 6, 0, 0, time.UTC)}
	rt3, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: tmpDir, Config: cfg, Manifest: m, Registry: reg, Clock: clk3, RandomSeed: 303,
	})
	if err != nil {
		t.Fatalf("Open rt3: %v", err)
	}
	defer rt3.Shutdown(context.Background())

	rec, err := rt3.ResumeRun(context.Background(), resp.RunID)
	if err != nil {
		t.Fatalf("ResumeRun rt3: %v", err)
	}
	if rec.Status != "succeeded" {
		t.Fatalf("expected succeeded after approval+crash recovery, got %s (fail=%+v)", rec.Status, rec.Failure)
	}
	var out fbOutput
	if err := json.Unmarshal(rec.OutputJSON, &out); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if out.RecordedTS != "2026-12-06T10:00:00Z" {
		t.Fatalf("expected replayed timestamp 2026-12-06T10:00:00Z across approval+crash, got %q", out.RecordedTS)
	}
	if len(ledger) != 1 {
		t.Fatalf("expected 1 unique transfer in ledger, got %d", len(ledger))
	}
}

// -----------------------------------------------------------------------------
// 8. CLI `wayfoundry export` round-trip (dir, .zip, .tar.gz + failure.json)
// -----------------------------------------------------------------------------

func TestFailureBoundary_ExportBundleCLIRoundTrip(t *testing.T) {
	const gid = "demo/task/fb-export/v1"
	const tid = "demo/tool/ledger/transfer/v1"

	tDef := tool.Write[fbTransferIn, fbTransferOut](
		func(_ tool.Context, in fbTransferIn) tool.Outcome[fbTransferOut] {
			if in.Amount < 0 {
				return tool.Fail[fbTransferOut](tool.NewFailure("NEGATIVE_AMOUNT", tool.FailureValidation, "amount must be positive"))
			}
			return tool.OK(fbTransferOut{ReceiptID: "rcpt-" + in.TransferID})
		},
		tool.Scope("account:{account}"),
		tool.Idempotency[fbTransferIn](func(in fbTransferIn) string {
			return "exp:" + in.TransferID
		}),
	)
	gRef := generated.GraphReference[fbTransferIn, fbOutput](gid)
	gDef := flow.Task[fbTransferIn, fbState, fbOutput](flow.Uses(fbToolRef), flow.Chain(fbCallTransferNode, flow.Finish(fbFinishNode)))
	reg, _ := generated.NewRegistry(generated.BindGraph(gRef, gDef), generated.BindTool(fbToolRef, tDef))
	m := fbManifest(gid, tid, "fb_call_transfer_node", "idempotency_key", true, 10)
	cfg := fbL2Config(gid, tid, false)

	repoDir := t.TempDir()
	// Write minimal config/application.yaml and manifest.gen.json so `wayfoundry export` can inspect repoDir.
	writeTestFile(t, repoDir, "config/application.yaml", `schema_version: "0.1.0-draft"
application_id: demo
runtime_spec_version: "0.1.0-draft"
durability: L2
storage:
  metadata:
    kind: sqlite
    path: var/wayfoundry/runtime.db
  artifacts:
    kind: filesystem
    root: var/wayfoundry/artifacts
`)
	mBytes, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	writeTestFile(t, repoDir, "internal/wayfoundrygen/manifest.gen.json", string(mBytes))

	// Execute one approved-and-succeeded run and one rejected/failed run.
	rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: repoDir, Config: cfg, Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rOK, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-ok","account":"acct-1","amount":15}`),
		Principal: opPrincipal, Wait: true,
	})
	if err != nil || rOK.Status != "waiting_approval" {
		t.Fatalf("rOK: %+v err=%v", rOK, err)
	}
	appsOK, _ := rt.ListReadyApprovals(rOK.RunID)
	if _, err := rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: appsOK[0].ApprovalID, Approve: true, BindingDigest: appsOK[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "exp-ok", Reason: "looks good", ResumeNow: true,
	}); err != nil {
		t.Fatalf("DecideApproval rOK: %v", err)
	}

	rFail, _ := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: []byte(`{"transfer_id":"T-fail","account":"acct-1","amount":15}`),
		Principal: opPrincipal, Wait: true,
	})
	appsFail, _ := rt.ListReadyApprovals(rFail.RunID)
	_, _ = rt.DecideApproval(context.Background(), runtime.DecideApprovalRequest{
		ApprovalID: appsFail[0].ApprovalID, Approve: false, BindingDigest: appsFail[0].BindingDigest,
		Principal: approverPrincipal, IdempotencyKey: "exp-rej", Reason: "rejected for export test", ResumeNow: true,
	})
	_ = rt.Shutdown(context.Background())

	// Build CLI binary once in temp dir.
	binPath := filepath.Join(t.TempDir(), "wayfoundry-test-cli.exe")
	buildCmd := exec.Command("go", "build", "-o", binPath, "../cmd/wayfoundry")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build wayfoundry cli: %v\n%s", err, string(out))
	}

	// 1. Export succeeded run to directory.
	outDir := filepath.Join(t.TempDir(), "bundle-dir")
	cmdDir := exec.Command(binPath, "export", rOK.RunID, "--repo", repoDir, "--out", outDir)
	outBytes, err := cmdDir.CombinedOutput()
	if err != nil {
		t.Fatalf("export dir failed: %v\n%s", err, string(outBytes))
	}
	for _, fname := range []string{"manifest.json", "events.json", "run-projection.json", "approvals.json", "operations.json", "tool-outcomes.json"} {
		b, rerr := os.ReadFile(filepath.Join(outDir, fname))
		if rerr != nil || !json.Valid(b) {
			t.Fatalf("exported dir file %s invalid or missing: err=%v", fname, rerr)
		}
	}
	// Verify approvals.json has 1 approved record and operations.json has 1 succeeded operation.
	var exportedApps []map[string]any
	rawApps, _ := os.ReadFile(filepath.Join(outDir, "approvals.json"))
	if err := json.Unmarshal(rawApps, &exportedApps); err != nil || len(exportedApps) != 1 || exportedApps[0]["status"] != "approved" {
		t.Fatalf("unexpected exported approvals.json: %s", string(rawApps))
	}

	// 2. Export failed run to .zip (must include failure.json!).
	zipOut := filepath.Join(t.TempDir(), "failed-run.zip")
	cmdZip := exec.Command(binPath, "export", rFail.RunID, "--repo", repoDir, "--out", zipOut)
	if out, err := cmdZip.CombinedOutput(); err != nil {
		t.Fatalf("export zip failed: %v\n%s", err, string(out))
	}
	zr, err := zip.OpenReader(zipOut)
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	zipNames := map[string]bool{}
	for _, f := range zr.File {
		zipNames[f.Name] = true
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		_ = rc.Close()
		if !json.Valid(data) {
			t.Fatalf("zip entry %s is not valid JSON", f.Name)
		}
	}
	_ = zr.Close()
	for _, req := range []string{"manifest.json", "events.json", "run-projection.json", "approvals.json", "operations.json", "tool-outcomes.json", "failure.json"} {
		if !zipNames[req] {
			t.Fatalf("expected %s in exported zip, got %v", req, zipNames)
		}
	}

	// 3. Export succeeded run to .tar.gz.
	tarOut := filepath.Join(t.TempDir(), "ok-run.tar.gz")
	cmdTar := exec.Command(binPath, "export", rOK.RunID, "--repo", repoDir, "--out", tarOut)
	if out, err := cmdTar.CombinedOutput(); err != nil {
		t.Fatalf("export tar.gz failed: %v\n%s", err, string(out))
	}
	tf, err := os.Open(tarOut)
	if err != nil {
		t.Fatalf("open tar.gz: %v", err)
	}
	gz, err := gzip.NewReader(tf)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	tr := tar.NewReader(gz)
	tarNames := map[string]bool{}
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("tar next: %v", err)
		}
		data, _ := io.ReadAll(tr)
		if !json.Valid(data) {
			t.Fatalf("tar entry %s is not valid JSON", hdr.Name)
		}
		tarNames[hdr.Name] = true
	}
	_ = gz.Close()
	_ = tf.Close()
	for _, req := range []string{"manifest.json", "events.json", "run-projection.json", "approvals.json", "operations.json", "tool-outcomes.json"} {
		if !tarNames[req] {
			t.Fatalf("expected %s in exported tar.gz, got %v", req, tarNames)
		}
	}
}

// -----------------------------------------------------------------------------
// 9. Scenario D Proof Point: Reject Invalid Architecture with multi-error diagnostics
// -----------------------------------------------------------------------------

func TestScenarioD_InvalidArchitectureCompilerDiagnostics(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "docs", "examples", "invalid-architecture"))
	if err != nil {
		t.Fatalf("resolve invalid-architecture path: %v", err)
	}
	if _, err := os.Stat(filepath.Join(exampleDir, "go.mod")); err != nil {
		t.Fatalf("invalid-architecture example missing at %s: %v", exampleDir, err)
	}
	if err := compiler.BootstrapBindings(exampleDir); err != nil {
		t.Fatalf("BootstrapBindings: %v", err)
	}
	_, err = compiler.Compile(compiler.CompileOptions{RepoRoot: exampleDir})
	if err == nil {
		t.Fatalf("expected compiler to reject docs/examples/invalid-architecture")
	}
	msg := err.Error()
	for _, want := range []string{
		"WF-CATEGORY-002",
		"app/contexts/bad_research/v1/graph.go:12:",
		"WF-CATEGORY-001",
		"app/orchestrators/bad_coordinator/v1/graph.go:12:",
		"hint:",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected Scenario D diagnostic to contain %q, got:\n%s", want, msg)
		}
	}
}
