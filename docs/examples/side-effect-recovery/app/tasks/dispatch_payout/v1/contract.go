package dispatchpayout

type Input struct {
	PayoutID    string `json:"payout_id" validate:"required,max=64"`
	Account     string `json:"account" validate:"required,max=255,resource_name"`
	AmountCents int64  `json:"amount_cents" validate:"gte=1,lte=100000000"`
}

type State struct {
	Input
	LedgerRef  *string `json:"ledger_ref,omitempty" validate:"omitempty,max=128"`
	Reconciled bool    `json:"reconciled"`
	ReceiptID  *string `json:"receipt_id,omitempty" validate:"omitempty,max=128"`
}

type Output struct {
	LedgerRef  string `json:"ledger_ref" validate:"required,max=128"`
	Reconciled bool   `json:"reconciled"`
	ReceiptID  string `json:"receipt_id" validate:"required,max=128"`
}
