// Package transfer implements a write tool with read-only reconciliation for
// uncertain outcomes after process crashes.
package transfer

import (
	ledgertarget "example.com/side-effect-recovery/app/targets/ledger"
	"example.com/side-effect-recovery/internal/simledger"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Transfers funds and reconciles remote settlement state if execution crashes
// between the remote write and WayFoundry's local checkpoint commit.
// Inherits StrongConsistency() from ledger.Target and overrides idempotency
// because the legacy transfer endpoint does not accept idempotency keys.
var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("account:{account}"),
	tool.Target(
		ledgertarget.Target,
		tool.NoIdempotencyKeys(),
		tool.VerifyWith(Reconcile),
	),
)

// Run posts a payout transfer to the external ledger.
func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	ref, dropped := simledger.DefaultLedger.Post(in.PayoutID)
	if dropped {
		return tool.Unknown[Output](tool.NewFailure("LEDGER_TIMEOUT", tool.FailureTimeout, "connection dropped before settlement confirmation"))
	}
	return tool.OK(Output{LedgerRef: ref, Reconciled: false})
}

// Reconcile performs a read-only lookup to establish whether the external
// transfer actually settled before a crash or timeout.
func Reconcile(_ tool.Context, req tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	ref, found, outage := simledger.DefaultLedger.Lookup(req.Input.PayoutID)
	if outage {
		return tool.ReconcileUnknown[Output](tool.NewFailure("LEDGER_UNREACHABLE", tool.FailureDependency, "unable to verify remote settlement state"))
	}
	if found {
		return tool.Reconciled(tool.OK(Output{LedgerRef: ref, Reconciled: true}))
	}
	return tool.Absent[Output]()
}
