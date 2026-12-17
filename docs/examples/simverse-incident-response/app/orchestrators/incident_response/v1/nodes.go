package incidentresponse

import (
	"fmt"
	"strings"
	"time"

	investigate "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/contexts/investigate_incident/v1"
	containid "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tasks/contain_identities/v1"
	containnet "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tasks/contain_network/v1"
	reportclose "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tasks/report_and_close/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func InitIncident(_ flow.NodeContext, in Input) (State, error) {
	return State{
		Input:             in,
		CompromisedTokens: []string{},
		RevokedTokens:     []string{},
	}, nil
}

// StampIncidentID records deterministic wall-clock time and random sequence ID
// via WayFoundry's replay-safe ctx.Now and ctx.RandomUint64 primitives.
func StampIncidentID(ctx flow.NodeContext, st State) (State, error) {
	now, err := ctx.Now("incident_opened")
	if err != nil {
		return st, err
	}
	seq, err := ctx.RandomUint64("incident_seq", 9000)
	if err != nil {
		return st, err
	}
	st.OpenedAt = now.UTC().Format(time.RFC3339)
	st.IncidentID = fmt.Sprintf("INC-%s-%04d", st.JiraKey, 1000+seq)
	return st, nil
}

func RunInvestigation(st State) (investigate.Input, error) {
	return investigate.Input{
		IncidentID:   st.IncidentID,
		JiraKey:      st.JiraKey,
		Org:          st.Org,
		SlackChannel: st.SlackChannel,
		FirewallID:   st.FirewallID,
		SwitchID:     st.SwitchID,
	}, nil
}

func MergeInvestigation(_ flow.NodeContext, st State, child investigate.Output) (State, error) {
	st.RiskScore = child.RiskScore
	st.Severity = child.Severity
	st.RecommendedAction = child.RecommendedAction
	st.AnalystRationale = child.AnalystRationale
	st.SuspectedC2IP = child.SuspectedC2IP
	st.SuspectedSwitchPort = child.SuspectedSwitchPort
	st.CompromisedTokens = child.CompromisedTokens
	st.CompromisedRepo = child.CompromisedRepo
	st.CompromisedUser = child.CompromisedUser
	st.CompromisedSlackID = child.CompromisedSlackID
	ref := child.DossierArtifact
	st.DossierArtifact = &ref
	return st, nil
}

func RouteSeverity(_ flow.NodeContext, st State) (flow.Route, error) {
	if st.RecommendedAction == "full_containment" || st.Severity == "critical" {
		return flow.Route("full_containment"), nil
	}
	return flow.Route("monitor_only"), nil
}

func ApproveContainmentPlan(_ flow.NodeContext, st State) (flow.ApprovalRequest[ContainmentPlanPreview], error) {
	return flow.ApprovalRequest[ContainmentPlanPreview]{
		Summary: fmt.Sprintf("Authorize full incident containment for %s (%s, risk=%d/100)", st.JiraKey, st.IncidentID, st.RiskScore),
		Preview: ContainmentPlanPreview{
			IncidentID:        st.IncidentID,
			JiraKey:           st.JiraKey,
			RiskScore:         st.RiskScore,
			Severity:          st.Severity,
			Rationale:         st.AnalystRationale,
			TokensToRevoke:    st.CompromisedTokens,
			CollaboratorDrop:  st.Org + "/" + st.CompromisedRepo + ":" + st.CompromisedUser,
			SlackUserToRevoke: st.CompromisedSlackID,
			C2IPToBlock:       st.SuspectedC2IP,
			SwitchPortToShut:  st.SuspectedSwitchPort,
		},
		ExpiresAfterMS: uint64((24 * time.Hour).Milliseconds()),
	}, nil
}

func RunIdentityContainment(st State) (containid.Input, error) {
	return containid.Input{
		IncidentID:         st.IncidentID,
		Org:                st.Org,
		CompromisedTokens:  st.CompromisedTokens,
		CompromisedRepo:    st.CompromisedRepo,
		CompromisedUser:    st.CompromisedUser,
		CompromisedSlackID: st.CompromisedSlackID,
	}, nil
}

func MergeIdentityContainment(_ flow.NodeContext, st State, child containid.Output) (State, error) {
	st.RevokedTokens = child.RevokedTokens
	st.CollaboratorRemoved = child.CollaboratorRemoved
	st.SlackSessionRevoked = child.SlackSessionRevoked
	return st, nil
}

func RunNetworkContainment(st State) (containnet.Input, error) {
	ruleName := ""
	if st.SuspectedC2IP != "" {
		ruleName = "block-c2-" + strings.ReplaceAll(st.SuspectedC2IP, ".", "-")
	}
	return containnet.Input{
		IncidentID: st.IncidentID,
		FirewallID: st.FirewallID,
		SwitchID:   st.SwitchID,
		C2IP:       st.SuspectedC2IP,
		RuleName:   ruleName,
		SwitchPort: st.SuspectedSwitchPort,
	}, nil
}

func MergeNetworkContainment(_ flow.NodeContext, st State, child containnet.Output) (State, error) {
	st.FirewallRule = child.FirewallRule
	st.SwitchPort = child.SwitchPort
	st.FirewallVerified = child.FirewallVerified
	st.SwitchVerified = child.SwitchVerified
	st.ResolutionMode = "contained"
	return st, nil
}

func MarkMonitorOnly(_ flow.NodeContext, st State) (State, error) {
	st.ResolutionMode = "monitor_only"
	return st, nil
}

func RunReportAndClose(st State) (reportclose.Input, error) {
	var dossier artifact.Ref
	if st.DossierArtifact != nil {
		dossier = *st.DossierArtifact
	}
	return reportclose.Input{
		IncidentID:      st.IncidentID,
		OpenedAt:        st.OpenedAt,
		JiraKey:         st.JiraKey,
		SlackChannel:    st.SlackChannel,
		ResolutionMode:  st.ResolutionMode,
		RevokedTokens:   st.RevokedTokens,
		FirewallRule:    st.FirewallRule,
		SwitchPort:      st.SwitchPort,
		DossierArtifact: dossier,
	}, nil
}

func MergeReportAndClose(_ flow.NodeContext, st State, child reportclose.Output) (State, error) {
	st.JiraNewStatus = child.JiraNewStatus
	st.SlackMessageTS = child.SlackMessageTS
	ref := child.AuditArtifactRef
	st.AuditArtifactRef = &ref
	return st, nil
}

func FinishIncident(_ flow.NodeContext, st State) (Output, error) {
	if st.DossierArtifact == nil || st.AuditArtifactRef == nil {
		return Output{}, flow.Fail(tool.NewFailure("ARTIFACTS_MISSING", tool.FailureBug, "required dossier or audit report artifact missing"))
	}
	return Output{
		IncidentID:          st.IncidentID,
		JiraKey:             st.JiraKey,
		ResolutionMode:      st.ResolutionMode,
		RiskScore:           st.RiskScore,
		RevokedTokens:       st.RevokedTokens,
		CollaboratorRemoved: st.CollaboratorRemoved,
		SlackSessionRevoked: st.SlackSessionRevoked,
		FirewallRule:        st.FirewallRule,
		FirewallVerified:    st.FirewallVerified,
		SwitchVerified:      st.SwitchVerified,
		JiraNewStatus:       st.JiraNewStatus,
		DossierArtifact:     *st.DossierArtifact,
		AuditArtifact:       *st.AuditArtifactRef,
	}, nil
}
