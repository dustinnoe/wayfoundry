package reportandclose

import (
	"fmt"
	"strings"

	jiraupdate "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/jira/update_issue/v1"
	slackpost "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/slack/post_alert/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

type dossierPayload struct {
	Severity         string `json:"severity"`
	RiskScore        int    `json:"risk_score"`
	AnalystRationale string `json:"analyst_rationale"`
}

func InitReporting(_ flow.NodeContext, in Input) (State, error) {
	if in.RevokedTokens == nil {
		in.RevokedTokens = []string{}
	}
	return State{Input: in}, nil
}

func LoadDossier(ctx flow.NodeContext, st State) (State, error) {
	doc, err := artifact.ReadJSON[dossierPayload](ctx, st.DossierArtifact)
	if err != nil {
		return st, err
	}
	st.DossierSeverity = doc.Severity
	st.DossierRiskScore = doc.RiskScore
	st.DossierRationale = doc.AnalystRationale
	return st, nil
}

func UpdateJiraTicket(ctx flow.NodeContext, st State) (State, error) {
	transition := "In Review"
	comment := fmt.Sprintf("WayFoundry [%s] (%s): risk=%d/100 (%s). %s",
		st.IncidentID, st.ResolutionMode, st.DossierRiskScore, st.DossierSeverity, st.DossierRationale)
	if st.ResolutionMode == "contained" {
		transition = "Done"
		comment = fmt.Sprintf(
			"WayFoundry [%s] containment verified: revoked tokens=[%s], fw01 rule=%s, sw01 port=%s down. Risk=%d/100. Dossier=%s",
			st.IncidentID, strings.Join(st.RevokedTokens, ","), st.FirewallRule, st.SwitchPort,
			st.DossierRiskScore, st.DossierArtifact.Digest(),
		)
	}
	res := tool.Call(ctx, jiraupdate.V1, jiraupdate.Input{
		IssueKey:       st.JiraKey,
		IncidentID:     st.IncidentID,
		Comment:        comment,
		TransitionName: transition,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.JiraNewStatus = out.NewStatus
	return st, nil
}

func NotifySecOps(ctx flow.NodeContext, st State) (State, error) {
	msg := fmt.Sprintf("[%s] %s -> %s (%s). Risk=%d/100.",
		st.IncidentID, st.JiraKey, st.JiraNewStatus, st.ResolutionMode, st.DossierRiskScore)
	if st.ResolutionMode == "contained" {
		msg = fmt.Sprintf(
			"[%s] Contained %s -> %s: revoked GitHub PATs [%s], blocked C2 on fw01 (%s), isolated sw01 (%s).",
			st.IncidentID, st.JiraKey, st.JiraNewStatus, strings.Join(st.RevokedTokens, ", "), st.FirewallRule, st.SwitchPort,
		)
	}
	res := tool.Call(ctx, slackpost.V1, slackpost.Input{
		Channel: st.SlackChannel,
		Message: msg,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.SlackMessageTS = out.TS
	return st, nil
}

type ComplianceAuditReport struct {
	IncidentID         string   `json:"incident_id"`
	OpenedAt           string   `json:"opened_at"`
	JiraKey            string   `json:"jira_key"`
	JiraNewStatus      string   `json:"jira_new_status"`
	ResolutionMode     string   `json:"resolution_mode"`
	RiskScore          int      `json:"risk_score"`
	Severity           string   `json:"severity"`
	RevokedTokens      []string `json:"revoked_tokens"`
	FirewallRule       string   `json:"firewall_rule"`
	SwitchPort         string   `json:"switch_port"`
	SlackMessageTS     string   `json:"slack_message_ts"`
	DossierArtifactRef string   `json:"dossier_artifact_digest"`
}

func CommitAuditReport(ctx flow.NodeContext, st State) (State, error) {
	ref, err := artifact.CommitJSON(ctx, "compliance_audit_report", artifact.Internal, ComplianceAuditReport{
		IncidentID:         st.IncidentID,
		OpenedAt:           st.OpenedAt,
		JiraKey:            st.JiraKey,
		JiraNewStatus:      st.JiraNewStatus,
		ResolutionMode:     st.ResolutionMode,
		RiskScore:          st.DossierRiskScore,
		Severity:           st.DossierSeverity,
		RevokedTokens:      st.RevokedTokens,
		FirewallRule:       st.FirewallRule,
		SwitchPort:         st.SwitchPort,
		SlackMessageTS:     st.SlackMessageTS,
		DossierArtifactRef: st.DossierArtifact.Digest(),
	})
	if err != nil {
		return st, err
	}
	st.AuditArtifactRef = &ref
	return st, nil
}

func FinishReport(_ flow.NodeContext, st State) (Output, error) {
	if st.AuditArtifactRef == nil {
		return Output{}, flow.Fail(tool.NewFailure("AUDIT_REPORT_MISSING", tool.FailureBug, "audit report artifact missing"))
	}
	return Output{
		JiraNewStatus:    st.JiraNewStatus,
		SlackMessageTS:   st.SlackMessageTS,
		AuditArtifactRef: *st.AuditArtifactRef,
	}, nil
}
