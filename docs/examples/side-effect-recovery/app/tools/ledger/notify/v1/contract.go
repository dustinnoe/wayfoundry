package notify

type Input struct {
	PayoutID  string `json:"payout_id" validate:"required,max=64"`
	Account   string `json:"account" validate:"required,max=255,resource_name"`
	LedgerRef string `json:"ledger_ref" validate:"required,max=128"`
}

type Output struct {
	ReceiptID    string `json:"receipt_id" validate:"required,max=128"`
	Deduplicated bool   `json:"deduplicated"`
}
