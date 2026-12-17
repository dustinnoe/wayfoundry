package incidentresponse

import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

type Input struct {
	JiraKey      string `json:"jira_key"`
	Org          string `json:"org"`
	SlackChannel string `json:"slack_channel"`
	FirewallID   string `json:"firewall_id"`
	SwitchID     string `json:"switch_id"`
}

type State struct {
	Input
	IncidentID          string        `json:"incident_id"`
	OpenedAt            string        `json:"opened_at"`
	RiskScore           int           `json:"risk_score"`
	Severity            string        `json:"severity"`
	RecommendedAction   string        `json:"recommended_action"`
	AnalystRationale    string        `json:"analyst_rationale"`
	SuspectedC2IP       string        `json:"suspected_c2_ip"`
	SuspectedSwitchPort string        `json:"suspected_switch_port"`
	CompromisedTokens   []string      `json:"compromised_tokens"`
	CompromisedRepo     string        `json:"compromised_repo"`
	CompromisedUser     string        `json:"compromised_user"`
	CompromisedSlackID  string        `json:"compromised_slack_id"`
	DossierArtifact     *artifact.Ref `json:"dossier_artifact,omitempty"`
	ResolutionMode      string        `json:"resolution_mode"`
	RevokedTokens       []string      `json:"revoked_tokens"`
	CollaboratorRemoved bool          `json:"collaborator_removed"`
	SlackSessionRevoked bool          `json:"slack_session_revoked"`
	FirewallRule        string        `json:"firewall_rule"`
	SwitchPort          string        `json:"switch_port"`
	FirewallVerified    bool          `json:"firewall_verified"`
	SwitchVerified      bool          `json:"switch_verified"`
	JiraNewStatus       string        `json:"jira_new_status"`
	SlackMessageTS      string        `json:"slack_message_ts"`
	AuditArtifactRef    *artifact.Ref `json:"audit_artifact_ref,omitempty"`
}

type ContainmentPlanPreview struct {
	IncidentID        string   `json:"incident_id"`
	JiraKey           string   `json:"jira_key"`
	RiskScore         int      `json:"risk_score"`
	Severity          string   `json:"severity"`
	Rationale         string   `json:"rationale"`
	TokensToRevoke    []string `json:"tokens_to_revoke"`
	CollaboratorDrop  string   `json:"collaborator_drop"`
	SlackUserToRevoke string   `json:"slack_user_to_revoke"`
	C2IPToBlock       string   `json:"c2_ip_to_block"`
	SwitchPortToShut  string   `json:"switch_port_to_shut"`
}

type Output struct {
	IncidentID          string       `json:"incident_id"`
	JiraKey             string       `json:"jira_key"`
	ResolutionMode      string       `json:"resolution_mode"`
	RiskScore           int          `json:"risk_score"`
	RevokedTokens       []string     `json:"revoked_tokens"`
	CollaboratorRemoved bool         `json:"collaborator_removed"`
	SlackSessionRevoked bool         `json:"slack_session_revoked"`
	FirewallRule        string       `json:"firewall_rule"`
	FirewallVerified    bool         `json:"firewall_verified"`
	SwitchVerified      bool         `json:"switch_verified"`
	JiraNewStatus       string       `json:"jira_new_status"`
	DossierArtifact     artifact.Ref `json:"dossier_artifact"`
	AuditArtifact       artifact.Ref `json:"audit_artifact"`
}
