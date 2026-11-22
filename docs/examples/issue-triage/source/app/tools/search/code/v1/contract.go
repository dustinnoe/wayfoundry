package code

type Input struct {
    Repository string `json:"repository" validate:"required,max=255,resource_name"`
    Query      string `json:"query" validate:"required,max=500"`
    Limit      int64  `json:"limit" validate:"gte=1,lte=16"`
}

type Hit struct {
    Path    string `json:"path" validate:"required,max=1024"`
    Summary string `json:"summary" validate:"required,max=2000"`
    Line    int64  `json:"line" validate:"gte=1"`
}

type Output struct {
    Hits []Hit `json:"hits" validate:"max=16"`
}
