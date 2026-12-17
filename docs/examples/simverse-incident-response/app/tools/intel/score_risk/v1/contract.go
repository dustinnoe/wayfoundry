package scorerisk

type Input struct {
	JiraKey           string   `json:"jira_key"`
	JiraPriority      string   `json:"jira_priority"`
	JiraSummary       string   `json:"jira_summary"`
	JiraDescription   string   `json:"jira_description"`
	JiraLabels        []string `json:"jira_labels"`
	SlackMessages     []string `json:"slack_messages"`
	ActiveTokenIDs    []string `json:"active_token_ids"`
	CompromisedUser   string   `json:"compromised_user"`
	SwitchPortsUp     []string `json:"switch_ports_up"`
	FirewallRuleNames []string `json:"firewall_rule_names"`
}

type Output struct {
	RiskScore           int      `json:"risk_score"`
	Severity            string   `json:"severity"` // "critical" | "medium" | "low"
	SuspectedC2IP       string   `json:"suspected_c2_ip"`
	SuspectedSwitchPort string   `json:"suspected_switch_port"`
	CompromisedTokens   []string `json:"compromised_tokens"`
	CompromisedRepo     string   `json:"compromised_repo"`
	CompromisedUser     string   `json:"compromised_user"`
	CompromisedSlackID  string   `json:"compromised_slack_id"`
	Signals             []string `json:"signals"`
}
