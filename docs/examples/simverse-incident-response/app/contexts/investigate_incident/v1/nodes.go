package investigateincident

import (
	ciscoread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/cisco/read_interfaces/v1"
	ghinspect "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/github/inspect_org/v1"
	scorerisk "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/intel/score_risk/v1"
	jiraread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/jira/read_issue/v1"
	panosread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/paloalto/read_policy/v1"
	slackread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/slack/read_channel/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func InitInvestigation(_ flow.NodeContext, in Input) (State, error) {
	return State{
		Input:             in,
		JiraLabels:        []string{},
		ActiveTokenIDs:    []string{},
		SlackMessages:     []string{},
		FirewallRuleNames: []string{},
		SwitchPortsUp:     []string{},
		CompromisedTokens: []string{},
		Signals:           []string{},
	}, nil
}

func StartInvestigation(_ flow.NodeContext, st State) (State, error) { return st, nil }

func InspectJira(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, jiraread.V1, jiraread.Input{IssueKey: st.JiraKey})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.JiraPriority = out.Priority
	st.JiraSummary = out.Summary
	st.JiraDescription = out.Description
	st.JiraLabels = out.Labels
	return st, nil
}

func InspectGitHub(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, ghinspect.V1, ghinspect.Input{Org: st.Org})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	for _, tok := range out.Tokens {
		if !tok.Revoked {
			st.ActiveTokenIDs = append(st.ActiveTokenIDs, tok.ID)
		}
	}
	return st, nil
}

func InspectSlack(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, slackread.V1, slackread.Input{Channel: st.SlackChannel})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.SlackMessages = out.Messages
	return st, nil
}

func InspectFirewall(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, panosread.V1, panosread.Input{DeviceID: st.FirewallID})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	for _, r := range out.Rules {
		st.FirewallRuleNames = append(st.FirewallRuleNames, r.Name)
	}
	return st, nil
}

func InspectSwitch(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, ciscoread.V1, ciscoread.Input{DeviceID: st.SwitchID})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	for _, iface := range out.Interfaces {
		if iface.AdminUp {
			st.SwitchPortsUp = append(st.SwitchPortsUp, iface.Name)
		}
	}
	return st, nil
}

func JoinEvidence(_ flow.NodeContext, branches flow.Branches[State]) (State, error) {
	st := branches.Base()
	for i := 0; i < branches.Len(); i++ {
		b := branches.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		switch i {
		case 0:
			st.JiraPriority = bs.JiraPriority
			st.JiraSummary = bs.JiraSummary
			st.JiraDescription = bs.JiraDescription
			st.JiraLabels = bs.JiraLabels
		case 1:
			st.ActiveTokenIDs = bs.ActiveTokenIDs
		case 2:
			st.SlackMessages = bs.SlackMessages
		case 3:
			st.FirewallRuleNames = bs.FirewallRuleNames
		case 4:
			st.SwitchPortsUp = bs.SwitchPortsUp
		}
	}
	return st, nil
}

func ScoreRisk(ctx flow.NodeContext, st State) (State, error) {
	res := tool.Call(ctx, scorerisk.V1, scorerisk.Input{
		JiraKey:           st.JiraKey,
		JiraPriority:      st.JiraPriority,
		JiraSummary:       st.JiraSummary,
		JiraDescription:   st.JiraDescription,
		JiraLabels:        st.JiraLabels,
		SlackMessages:     st.SlackMessages,
		ActiveTokenIDs:    st.ActiveTokenIDs,
		SwitchPortsUp:     st.SwitchPortsUp,
		FirewallRuleNames: st.FirewallRuleNames,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.RiskScore = out.RiskScore
	st.Severity = out.Severity
	st.SuspectedC2IP = out.SuspectedC2IP
	st.SuspectedSwitchPort = out.SuspectedSwitchPort
	st.CompromisedTokens = out.CompromisedTokens
	st.CompromisedRepo = out.CompromisedRepo
	st.CompromisedUser = out.CompromisedUser
	st.CompromisedSlackID = out.CompromisedSlackID
	st.Signals = out.Signals
	return st, nil
}

type PromptItem struct {
	Value string `json:"value" validate:"max=256"`
}

func toPromptItems(vals []string) []PromptItem {
	out := make([]PromptItem, 0, len(vals))
	for _, v := range vals {
		out = append(out, PromptItem{Value: v})
	}
	return out
}

type AnalystPromptView struct {
	JiraKey           string       `json:"jira_key" validate:"required,max=64"`
	JiraSummary       string       `json:"jira_summary" validate:"required,max=1000"`
	Severity          string       `json:"severity" validate:"required,max=32"`
	RiskScore         int          `json:"risk_score"`
	Signals           []PromptItem `json:"signals" validate:"max=32"`
	SuspectedC2IP     string       `json:"suspected_c2_ip" validate:"max=64"`
	SuspectedPort     string       `json:"suspected_port" validate:"max=64"`
	CompromisedTokens []PromptItem `json:"compromised_tokens" validate:"max=16"`
}

type AnalystResponse struct {
	RecommendedAction string `json:"recommended_action" validate:"required,max=64"`
	Rationale         string `json:"rationale" validate:"required,max=2000"`
}

func AssessIncident(ctx flow.NodeContext, st State) (State, error) {
	resp, err := model.Structured[AnalystPromptView, AnalystResponse](
		ctx,
		"incident_analyst",
		AnalystPromptView{
			JiraKey:           st.JiraKey,
			JiraSummary:       st.JiraSummary,
			Severity:          st.Severity,
			RiskScore:         st.RiskScore,
			Signals:           toPromptItems(st.Signals),
			SuspectedC2IP:     st.SuspectedC2IP,
			SuspectedPort:     st.SuspectedSwitchPort,
			CompromisedTokens: toPromptItems(st.CompromisedTokens),
		},
	)
	if err != nil {
		return st, err
	}
	st.RecommendedAction = resp.RecommendedAction
	st.AnalystRationale = resp.Rationale
	return st, nil
}

type EvidenceDossier struct {
	IncidentID          string   `json:"incident_id"`
	JiraKey             string   `json:"jira_key"`
	Severity            string   `json:"severity"`
	RiskScore           int      `json:"risk_score"`
	RecommendedAction   string   `json:"recommended_action"`
	AnalystRationale    string   `json:"analyst_rationale"`
	Signals             []string `json:"signals"`
	SuspectedC2IP       string   `json:"suspected_c2_ip"`
	SuspectedSwitchPort string   `json:"suspected_switch_port"`
	CompromisedTokens   []string `json:"compromised_tokens"`
	CompromisedUser     string   `json:"compromised_user"`
}

func CommitDossier(ctx flow.NodeContext, st State) (State, error) {
	ref, err := artifact.CommitJSON(ctx, "evidence_dossier", artifact.Confidential, EvidenceDossier{
		IncidentID:          st.IncidentID,
		JiraKey:             st.JiraKey,
		Severity:            st.Severity,
		RiskScore:           st.RiskScore,
		RecommendedAction:   st.RecommendedAction,
		AnalystRationale:    st.AnalystRationale,
		Signals:             st.Signals,
		SuspectedC2IP:       st.SuspectedC2IP,
		SuspectedSwitchPort: st.SuspectedSwitchPort,
		CompromisedTokens:   st.CompromisedTokens,
		CompromisedUser:     st.CompromisedUser,
	})
	if err != nil {
		return st, err
	}
	st.DossierArtifact = &ref
	return st, nil
}

func FinishInvestigation(_ flow.NodeContext, st State) (Output, error) {
	if st.DossierArtifact == nil {
		return Output{}, flow.Fail(tool.NewFailure("DOSSIER_MISSING", tool.FailureBug, "evidence dossier artifact not committed"))
	}
	return Output{
		RiskScore:           st.RiskScore,
		Severity:            st.Severity,
		RecommendedAction:   st.RecommendedAction,
		AnalystRationale:    st.AnalystRationale,
		SuspectedC2IP:       st.SuspectedC2IP,
		SuspectedSwitchPort: st.SuspectedSwitchPort,
		CompromisedTokens:   st.CompromisedTokens,
		CompromisedRepo:     st.CompromisedRepo,
		CompromisedUser:     st.CompromisedUser,
		CompromisedSlackID:  st.CompromisedSlackID,
		Signals:             st.Signals,
		DossierArtifact:     *st.DossierArtifact,
	}, nil
}
