package readinterfaces

type Input struct {
	DeviceID string `json:"device_id"`
}

type InterfaceSummary struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
	AdminUp   bool   `json:"admin_up"`
	Status    string `json:"status"`
}

type Output struct {
	DeviceID   string             `json:"device_id"`
	Interfaces []InterfaceSummary `json:"interfaces"`
}
