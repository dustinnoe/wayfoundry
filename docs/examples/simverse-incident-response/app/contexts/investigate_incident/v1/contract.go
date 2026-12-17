package investigateincident

import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

type Input struct {
	IncidentID   string `json:"incident_id"`
	JiraKey      string `json:"jira_key"`
	Org          string `json:"org"`
	SlackChannel string `json:"slack_channel"`
	FirewallID   string `json:"firewall_id"`
	SwitchID     string `json:"switch_id"`
}

type State struct {
	Input
	JiraPriority        string        `json:"jira_priority"`
	JiraSummary         string        `json:"jira_summary"`
	JiraDescription     string        `json:"jira_description"`
	JiraLabels          []string      `json:"jira_labels"`
	ActiveTokenIDs      []string      `json:"active_token_ids"`
	SlackMessages       []string      `json:"slack_messages"`
	FirewallRuleNames   []string      `json:"firewall_rule_names"`
	SwitchPortsUp       []string      `json:"switch_ports_up"`
	RiskScore           int           `json:"risk_score"`
	Severity            string        `json:"severity"`
	SuspectedC2IP       string        `json:"suspected_c2_ip"`
	SuspectedSwitchPort string        `json:"suspected_switch_port"`
	CompromisedTokens   []string      `json:"compromised_tokens"`
	CompromisedRepo     string        `json:"compromised_repo"`
	CompromisedUser     string        `json:"compromised_user"`
	CompromisedSlackID  string        `json:"compromised_slack_id"`
	Signals             []string      `json:"signals"`
	RecommendedAction   string        `json:"recommended_action"` // "full_containment" | "monitor_only"
	AnalystRationale    string        `json:"analyst_rationale"`
	DossierArtifact     *artifact.Ref `json:"dossier_artifact,omitempty"`
}

type Output struct {
	RiskScore           int          `json:"risk_score"`
	Severity            string       `json:"severity"`
	RecommendedAction   string       `json:"recommended_action"`
	AnalystRationale    string       `json:"analyst_rationale"`
	SuspectedC2IP       string       `json:"suspected_c2_ip"`
	SuspectedSwitchPort string       `json:"suspected_switch_port"`
	CompromisedTokens   []string     `json:"compromised_tokens"`
	CompromisedRepo     string       `json:"compromised_repo"`
	CompromisedUser     string       `json:"compromised_user"`
	CompromisedSlackID  string       `json:"compromised_slack_id"`
	Signals             []string     `json:"signals"`
	DossierArtifact     artifact.Ref `json:"dossier_artifact"`
}
