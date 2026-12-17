package readissue

type Input struct {
	IssueKey string `json:"issue_key"`
}

type Output struct {
	Key         string   `json:"key"`
	Summary     string   `json:"summary"`
	Description string   `json:"description"`
	Priority    string   `json:"priority"`
	Status      string   `json:"status"`
	Labels      []string `json:"labels"`
}
