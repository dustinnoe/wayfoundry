package resolveissue

type Input struct {
    RequestID      string `json:"request_id" validate:"required,max=128"`
    Repository     string `json:"repository" validate:"required,max=255,resource_name"`
    Title          string `json:"title" validate:"required,max=240"`
    Body           string `json:"body" validate:"required,max=20000"`
}

type State struct {
    RequestID      string  `json:"request_id" validate:"required,max=128"`
    Repository     string  `json:"repository" validate:"required,max=255,resource_name"`
    Title          string  `json:"title" validate:"required,max=240"`
    Body           string  `json:"body" validate:"required,max=20000"`
    IssueID        *string            `json:"issue_id,omitempty" validate:"omitempty,max=64"`
    URL            *wayfoundry.URI    `json:"url,omitempty" validate:"omitempty,max=2048"`
}

type Output struct {
    IssueID string         `json:"issue_id" validate:"required,max=64"`
    URL     wayfoundry.URI `json:"url" validate:"required,max=2048"`
}
