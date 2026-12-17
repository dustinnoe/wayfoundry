package updateissue

type Input struct {
	IssueKey       string `json:"issue_key"`
	IncidentID     string `json:"incident_id"`
	Comment        string `json:"comment"`
	TransitionName string `json:"transition_name"`
}

type Output struct {
	IssueKey   string `json:"issue_key"`
	NewStatus  string `json:"new_status"`
	Commented  bool   `json:"commented"`
	Transition string `json:"transition"`
}
