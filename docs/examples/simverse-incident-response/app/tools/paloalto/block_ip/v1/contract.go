package blockip

type Input struct {
	DeviceID      string `json:"device_id"`
	RuleName      string `json:"rule_name"`
	DestinationIP string `json:"destination_ip"`
	Reason        string `json:"reason"`
}

type PreviewData struct {
	Device        string `json:"device"`
	RuleName      string `json:"rule_name"`
	Direction     string `json:"direction"`
	DestinationIP string `json:"destination_ip"`
	Action        string `json:"action"`
	Reason        string `json:"reason"`
}

type Output struct {
	DeviceID      string `json:"device_id"`
	RuleName      string `json:"rule_name"`
	DestinationIP string `json:"destination_ip"`
	Committed     bool   `json:"committed"`
	Reconciled    bool   `json:"reconciled"`
}
