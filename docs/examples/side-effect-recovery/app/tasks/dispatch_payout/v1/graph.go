// Package dispatchpayout coordinates a crash-resilient external payout and receipt.
package dispatchpayout

import (
	notifytool "example.com/side-effect-recovery/internal/wayfoundrygen/bindings/tools/ledger/notify/v1"
	transfertool "example.com/side-effect-recovery/internal/wayfoundrygen/bindings/tools/ledger/transfer/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Transfers funds with read-only reconciliation and emits an idempotent receipt.
var Graph = flow.Task[Input, State, Output](
	flow.Uses(transfertool.V1, notifytool.V1),
	flow.Chain(SubmitTransfer, SendReceipt, flow.Finish(ConfirmPayout)),
)
