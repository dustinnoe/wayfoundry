package reportandclose

import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

type Input struct {
	IncidentID      string       `json:"incident_id"`
	OpenedAt        string       `json:"opened_at"`
	JiraKey         string       `json:"jira_key"`
	SlackChannel    string       `json:"slack_channel"`
	ResolutionMode  string       `json:"resolution_mode"` // "contained" | "monitor_only"
	RevokedTokens   []string     `json:"revoked_tokens"`
	FirewallRule    string       `json:"firewall_rule"`
	SwitchPort      string       `json:"switch_port"`
	DossierArtifact artifact.Ref `json:"dossier_artifact"`
}

type State struct {
	Input
	DossierSeverity   string        `json:"dossier_severity"`
	DossierRiskScore  int           `json:"dossier_risk_score"`
	DossierRationale  string        `json:"dossier_rationale"`
	JiraNewStatus     string        `json:"jira_new_status"`
	SlackMessageTS    string        `json:"slack_message_ts"`
	AuditArtifactRef  *artifact.Ref `json:"audit_artifact_ref,omitempty"`
}

type Output struct {
	JiraNewStatus    string       `json:"jira_new_status"`
	SlackMessageTS   string       `json:"slack_message_ts"`
	AuditArtifactRef artifact.Ref `json:"audit_artifact_ref"`
}
