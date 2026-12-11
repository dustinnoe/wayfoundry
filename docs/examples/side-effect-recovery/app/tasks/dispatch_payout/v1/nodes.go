package dispatchpayout

import (
	notifytool "example.com/side-effect-recovery/internal/wayfoundrygen/bindings/tools/ledger/notify/v1"
	transfertool "example.com/side-effect-recovery/internal/wayfoundrygen/bindings/tools/ledger/transfer/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// SubmitTransfer posts the payout to the external ledger using reconciliation-backed recovery.
func SubmitTransfer(ctx flow.NodeContext, state State) (State, error) {
	res := tool.Call(ctx, transfertool.V1, transfertool.Input{
		PayoutID:    state.PayoutID,
		Account:     state.Account,
		AmountCents: state.AmountCents,
	})
	out, ok := res.Output()
	if !ok {
		return state, res.Err()
	}
	ref := out.LedgerRef
	state.LedgerRef = &ref
	state.Reconciled = out.Reconciled
	return state, res.Err()
}

// SendReceipt dispatches a payout receipt using a deterministic idempotency key.
func SendReceipt(ctx flow.NodeContext, state State) (State, error) {
	if state.LedgerRef == nil {
		return state, flow.Fail(tool.NewFailure("LEDGER_REF_MISSING", tool.FailureBug, "ledger reference missing before notification"))
	}
	res := tool.Call(ctx, notifytool.V1, notifytool.Input{
		PayoutID:  state.PayoutID,
		Account:   state.Account,
		LedgerRef: *state.LedgerRef,
	})
	out, ok := res.Output()
	if !ok {
		return state, res.Err()
	}
	rcpt := out.ReceiptID
	state.ReceiptID = &rcpt
	return state, res.Err()
}

// ConfirmPayout projects the confirmed transfer and receipt across the public boundary.
func ConfirmPayout(_ flow.NodeContext, state State) (Output, error) {
	if state.LedgerRef == nil || state.ReceiptID == nil {
		return Output{}, flow.Fail(tool.NewFailure("PAYOUT_INCOMPLETE", tool.FailureBug, "payout or receipt missing"))
	}
	return Output{
		LedgerRef:  *state.LedgerRef,
		Reconciled: state.Reconciled,
		ReceiptID:  *state.ReceiptID,
	}, nil
}
