package readpolicy

type Input struct {
	DeviceID string `json:"device_id"`
}

type RuleSummary struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Action      string `json:"action"`
}

type Output struct {
	DeviceID string        `json:"device_id"`
	Rules    []RuleSummary `json:"rules"`
}
