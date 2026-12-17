package containnetwork

type Input struct {
	IncidentID string `json:"incident_id"`
	FirewallID string `json:"firewall_id"`
	SwitchID   string `json:"switch_id"`
	C2IP       string `json:"c2_ip"`
	RuleName   string `json:"rule_name"`
	SwitchPort string `json:"switch_port"`
}

type State struct {
	Input
	FirewallCommitted bool `json:"firewall_committed"`
	PortShutDown      bool `json:"port_shut_down"`
	FirewallVerified  bool `json:"firewall_verified"`
	SwitchVerified    bool `json:"switch_verified"`
	VerifyAttempts    int  `json:"verify_attempts"`
}

type Output struct {
	FirewallRule     string `json:"firewall_rule"`
	SwitchPort       string `json:"switch_port"`
	FirewallVerified bool   `json:"firewall_verified"`
	SwitchVerified   bool   `json:"switch_verified"`
	VerifyAttempts   int    `json:"verify_attempts"`
}
