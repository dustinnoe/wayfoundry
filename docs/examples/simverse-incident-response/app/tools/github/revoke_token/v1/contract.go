package revoketoken

type Input struct {
	TokenID string `json:"token_id"`
	Reason  string `json:"reason"`
}

type PreviewData struct {
	Action  string `json:"action"`
	TokenID string `json:"token_id"`
	Reason  string `json:"reason"`
	Impact  string `json:"impact"`
}

type Output struct {
	TokenID    string `json:"token_id"`
	Revoked    bool   `json:"revoked"`
	Reconciled bool   `json:"reconciled"`
}
