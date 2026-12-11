package mutate

type Input struct {
	RecordID string `json:"record_id" validate:"required,max=128,resource_name"`
	Value    string `json:"value" validate:"required,max=256"`
}

type Output struct {
	Updated bool `json:"updated"`
}
