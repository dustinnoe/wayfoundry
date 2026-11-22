package issuetriage

type Input struct {
    RequestID   string `json:"request_id" validate:"required,max=128"`
    Repository  string `json:"repository" validate:"required,max=255,resource_name"`
    Title       string `json:"title" validate:"required,max=240"`
    Description string `json:"description" validate:"required,max=20000"`
}

type State struct {
    RequestID         string     `json:"request_id" validate:"required,max=128"`
    Repository        string     `json:"repository" validate:"required,max=255,resource_name"`
    Title             string     `json:"title" validate:"required,max=240"`
    Description       string     `json:"description" validate:"required,max=20000"`
    Evidence          []Evidence `json:"evidence" validate:"max=32"`
    Resolution        string     `json:"resolution" validate:"max=32"`
    CreatedIssueID    *string    `json:"created_issue_id,omitempty" validate:"omitempty,max=64"`
    SummaryArtifact   *artifact.Ref `json:"summary_artifact,omitempty"`
}

type Output struct {
    IssueID           string `json:"issue_id" validate:"required,max=64"`
    SummaryArtifact artifact.Ref `json:"summary_artifact"`
}

type Evidence struct {
    Source  string `json:"source" validate:"required,max=32"`
    Path    string `json:"path" validate:"required,max=1024"`
    Summary string `json:"summary" validate:"required,max=2000"`
    Line    int64  `json:"line" validate:"gte=1"`
}
