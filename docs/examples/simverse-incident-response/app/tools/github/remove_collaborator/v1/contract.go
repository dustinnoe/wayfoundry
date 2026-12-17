package removecollaborator

type Input struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	Username string `json:"username"`
	Reason   string `json:"reason"`
}

type PreviewData struct {
	Action     string `json:"action"`
	Repository string `json:"repository"`
	Username   string `json:"username"`
	Reason     string `json:"reason"`
}

type Output struct {
	Repository string `json:"repository"`
	Username   string `json:"username"`
	Removed    bool   `json:"removed"`
	Reconciled bool   `json:"reconciled"`
}
