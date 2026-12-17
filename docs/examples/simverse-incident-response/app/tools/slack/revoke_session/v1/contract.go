package revokesession

type Input struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Reason   string `json:"reason"`
}

type PreviewData struct {
	Action   string `json:"action"`
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Reason   string `json:"reason"`
}

type Output struct {
	UserID     string `json:"user_id"`
	Revoked    bool   `json:"revoked"`
	Reconciled bool   `json:"reconciled"`
}
