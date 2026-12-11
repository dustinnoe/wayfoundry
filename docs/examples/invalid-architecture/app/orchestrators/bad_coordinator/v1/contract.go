package badcoordinator

type Input struct {
	RecordID string `json:"record_id" validate:"required,max=128,resource_name"`
	Value    string `json:"value" validate:"required,max=256"`
}

type State struct {
	Input
	Updated bool `json:"updated"`
}

type Output struct {
	Updated bool `json:"updated"`
}
