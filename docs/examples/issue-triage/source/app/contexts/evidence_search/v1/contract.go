package evidencesearch

type Input struct {
    Repository string `json:"repository" validate:"required,max=255,resource_name"`
    Problem    string `json:"problem" validate:"required,max=20000"`
}

type State struct {
    Repository string     `json:"repository" validate:"required,max=255,resource_name"`
    Problem    string     `json:"problem" validate:"required,max=20000"`
    Query      string     `json:"query" validate:"max=500"`
    Code       []Evidence `json:"code" validate:"max=16"`
    Docs       []Evidence `json:"docs" validate:"max=16"`
    Merged     []Evidence `json:"merged" validate:"max=32"`
    Ranked     []Evidence `json:"ranked" validate:"max=32"`
}

type Output struct {
    Ranked []Evidence `json:"ranked" validate:"max=32"`
}

type Evidence struct {
    Source  string `json:"source" validate:"required,max=32"`
    Path    string `json:"path" validate:"required,max=1024"`
    Summary string `json:"summary" validate:"required,max=2000"`
    Line    int64  `json:"line" validate:"gte=1"`
    Rank    int64  `json:"rank" validate:"gte=0,lte=32"`
}
