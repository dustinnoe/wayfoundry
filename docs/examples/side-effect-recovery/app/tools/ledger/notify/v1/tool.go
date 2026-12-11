// Package notify implements an idempotent write tool whose remote target
// deduplicates retries by the persisted WayFoundry idempotency key.
package notify

import (
	"time"

	ledgertarget "example.com/side-effect-recovery/app/targets/ledger"
	"example.com/side-effect-recovery/internal/simledger"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Sends a payout receipt using a deterministic idempotency key.
// Inherits 24h idempotency key retention from ledger.Target and explicitly
// overrides consistency because receipt indexing is eventually consistent.
var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("account:{account}"),
	tool.Target(
		ledgertarget.Target,
		tool.EventualConsistency(15*time.Second, tool.MaxProbes(3)),
		tool.IdempotencyKey(func(in Input) string {
			return "notify:" + in.Account + ":" + in.PayoutID
		}),
	),
)

// Run delivers one receipt per idempotency key.
func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	key, _ := ctx.IdempotencyKey()
	if key == "" {
		key = "notify:" + in.Account + ":" + in.PayoutID
	}
	rcpt, dedup := simledger.DefaultNotifier.Deliver(key, in.PayoutID)
	return tool.OK(Output{ReceiptID: rcpt, Deduplicated: dedup})
}
