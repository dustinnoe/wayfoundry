package dispatchpayout_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"example.com/side-effect-recovery/internal/simledger"
	"example.com/side-effect-recovery/internal/wayfoundrygen"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
)

func copyRepoToTemp(t *testing.T) string {
	t.Helper()
	repoRoot, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	for _, rel := range []string{
		"config/application.yaml",
		"config/policies.yaml",
		"internal/wayfoundrygen/manifest.gen.json",
	} {
		data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func openTestRuntime(t *testing.T, repoDir string, faultHook runtime.FaultHook) *runtime.Runtime {
	t.Helper()
	reg, err := wayfoundrygen.Registry(wayfoundrygen.Adapters{}, wayfoundrygen.Providers{})
	if err != nil {
		t.Fatalf("Registry: %v", err)
	}
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:        repoDir,
		Environment:     "test",
		Registry:        reg,
		ContractSchemas: wayfoundrygen.ContractSchemas,
		PromptTemplates: wayfoundrygen.PromptTemplates,
		FaultHook:       faultHook,
	})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	return rt
}

// TestScenarioB_CrashAfterExternalTransferReconcilesWithoutDuplicate proves:
// 1. The external ledger commits the payout transfer.
// 2. The WayFoundry process crashes BEFORE committing the local outcome.
// 3. On restart, WayFoundry calls transfer.Reconcile (read-only), observes the
//    committed ledger entry, and completes the workflow with ZERO duplicate transfers.
func TestScenarioB_CrashAfterExternalTransferReconcilesWithoutDuplicate(t *testing.T) {
	simledger.DefaultLedger.Reset()
	simledger.DefaultNotifier.Reset()

	repoDir := copyRepoToTemp(t)
	crashedOnce := false
	rt1 := openTestRuntime(t, repoDir, func(boundary string) error {
		if boundary == "after_adapter_before_commit" && !crashedOnce {
			crashedOnce = true
			return errors.New("simulated process crash right after external ledger transfer")
		}
		return nil
	})

	input := []byte(`{"payout_id":"PAY-CRASH-01","account":"acme/treasury","amount_cents":12500}`)
	resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   "payco/task/dispatch-payout/v1",
		InputJSON: input,
		Principal: runtime.Principal{
			PrincipalID: "user:operator", PrincipalClass: "operator",
			AuthenticationMethod: "local", Assurance: "substantial",
		},
		Wait: true,
	})
	_ = rt1.Shutdown(context.Background())

	// Confirm the external transfer already committed before the crash.
	unique, writes, recs := simledger.DefaultLedger.Stats()
	if unique != 1 || writes != 1 || recs != 0 {
		t.Fatalf("pre-recovery ledger stats: expected 1 unique / 1 write / 0 reconciles, got %d/%d/%d", unique, writes, recs)
	}

	// Process 2 starts up -> RecoverAll invokes transfer.Reconcile() -> ResumeRun finishes without duplicating!
	rt2 := openTestRuntime(t, repoDir, nil)
	defer rt2.Shutdown(context.Background())

	finalRec, err := rt2.ResumeRun(context.Background(), resp.RunID)
	if err != nil {
		t.Fatalf("ResumeRun: %v", err)
	}
	if finalRec.Status != "succeeded" {
		t.Fatalf("expected succeeded after reconciliation, got %s (fail=%+v)", finalRec.Status, finalRec.Failure)
	}

	unique, writes, recs = simledger.DefaultLedger.Stats()
	if unique != 1 || writes != 1 || recs != 1 {
		t.Fatalf("post-recovery ledger stats: expected 1 unique / 1 write / 1 reconcile (ZERO duplicate write!), got %d/%d/%d", unique, writes, recs)
	}

	var out struct {
		LedgerRef  string `json:"ledger_ref"`
		Reconciled bool   `json:"reconciled"`
		ReceiptID  string `json:"receipt_id"`
	}
	if err := json.Unmarshal(finalRec.OutputJSON, &out); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if !out.Reconciled || out.LedgerRef != "LEDGER-PAY-CRASH-01-1" {
		t.Fatalf("expected reconciled output for LEDGER-PAY-CRASH-01-1, got %+v", out)
	}
	uniqueReceipts, notifyAttempts := simledger.DefaultNotifier.Stats()
	if uniqueReceipts != 1 || notifyAttempts != 1 {
		t.Fatalf("expected 1 receipt / 1 attempt, got %d/%d", uniqueReceipts, notifyAttempts)
	}
}

// TestScenarioB_CrashAfterNotifyDeduplicatesByIdempotencyKey proves that when a
// crash occurs right after the second tool (idempotency_key policy), recovery
// replays with the exact same idempotency key and produces 1 unique receipt.
func TestScenarioB_CrashAfterNotifyDeduplicatesByIdempotencyKey(t *testing.T) {
	simledger.DefaultLedger.Reset()
	simledger.DefaultNotifier.Reset()

	repoDir := copyRepoToTemp(t)
	afterAdapterHits := 0
	rt1 := openTestRuntime(t, repoDir, func(boundary string) error {
		if boundary == "after_adapter_before_commit" {
			afterAdapterHits++
			if afterAdapterHits == 2 {
				return errors.New("simulated process crash right after notify receipt delivery")
			}
		}
		return nil
	})

	input := []byte(`{"payout_id":"PAY-IDEM-02","account":"acme/treasury","amount_cents":8900}`)
	resp, _ := rt1.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID:   "payco/task/dispatch-payout/v1",
		InputJSON: input,
		Principal: runtime.Principal{
			PrincipalID: "user:operator", PrincipalClass: "operator",
			AuthenticationMethod: "local", Assurance: "substantial",
		},
		Wait: true,
	})
	_ = rt1.Shutdown(context.Background())

	rt2 := openTestRuntime(t, repoDir, nil)
	defer rt2.Shutdown(context.Background())

	finalRec, err := rt2.ResumeRun(context.Background(), resp.RunID)
	if err != nil {
		t.Fatalf("ResumeRun: %v", err)
	}
	if finalRec.Status != "succeeded" {
		t.Fatalf("expected succeeded after idempotent replay, got %s (fail=%+v)", finalRec.Status, finalRec.Failure)
	}

	// Transfer committed once before crash and was NOT re-executed on recovery.
	unique, writes, _ := simledger.DefaultLedger.Stats()
	if unique != 1 || writes != 1 {
		t.Fatalf("expected transfer not re-run (1/1), got %d/%d", unique, writes)
	}
	// Notifier saw 2 calls with the SAME idempotency key and created exactly 1 logical receipt.
	uniqueReceipts, attempts := simledger.DefaultNotifier.Stats()
	if uniqueReceipts != 1 || attempts != 2 {
		t.Fatalf("expected 1 unique receipt across 2 idempotent attempts, got %d/%d", uniqueReceipts, attempts)
	}
}
