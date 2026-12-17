package shutdownport

type Input struct {
	DeviceID  string `json:"device_id"`
	Interface string `json:"interface"`
	Reason    string `json:"reason"`
}

type PreviewData struct {
	Device    string `json:"device"`
	Interface string `json:"interface"`
	Command   string `json:"command"`
	Reason    string `json:"reason"`
}

type Output struct {
	DeviceID   string `json:"device_id"`
	Interface  string `json:"interface"`
	AdminDown  bool   `json:"admin_down"`
	Reconciled bool   `json:"reconciled"`
}
