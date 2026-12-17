package containidentities

import (
	ghremovecollab "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/github/remove_collaborator/v1"
	ghrevoketok "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/github/revoke_token/v1"
	slackrevoke "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/slack/revoke_session/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func InitIdentityContainment(_ flow.NodeContext, in Input) (State, error) {
	return State{
		Input:         in,
		RevokedTokens: []string{},
	}, nil
}

func SelectTokens(_ flow.NodeContext, st State) ([]TokenTarget, error) {
	out := make([]TokenTarget, 0, len(st.CompromisedTokens))
	for _, id := range st.CompromisedTokens {
		out = append(out, TokenTarget{TokenID: id})
	}
	return out, nil
}

func TokenKey(item TokenTarget) string { return item.TokenID }

func RevokeOneToken(ctx flow.ItemContext[TokenTarget], st State) (State, error) {
	tok := ctx.Item().TokenID
	res := tool.Call(ctx, ghrevoketok.V1, ghrevoketok.Input{
		TokenID: tok,
		Reason:  "Compromised PAT detected during incident " + st.IncidentID,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	out, _ := res.Output()
	st.LastRevokedToken = out.TokenID
	return st, nil
}

func JoinTokenRevocations(_ flow.NodeContext, br flow.Branches[State]) (State, error) {
	st := br.Base()
	st.RevokedTokens = make([]string, 0, br.Len())
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		if bs.LastRevokedToken != "" {
			st.RevokedTokens = append(st.RevokedTokens, bs.LastRevokedToken)
		}
	}
	return st, nil
}

func RemoveCollaborator(ctx flow.NodeContext, st State) (State, error) {
	if st.CompromisedRepo == "" || st.CompromisedUser == "" {
		return st, nil
	}
	res := tool.Call(ctx, ghremovecollab.V1, ghremovecollab.Input{
		Owner:    st.Org,
		Repo:     st.CompromisedRepo,
		Username: st.CompromisedUser,
		Reason:   "Remove compromised collaborator for incident " + st.IncidentID,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.CollaboratorRemoved = true
	return st, nil
}

func RevokeSlackSession(ctx flow.NodeContext, st State) (State, error) {
	if st.CompromisedSlackID == "" {
		return st, nil
	}
	res := tool.Call(ctx, slackrevoke.V1, slackrevoke.Input{
		UserID:   st.CompromisedSlackID,
		Username: st.CompromisedUser,
		Reason:   "Revoke compromised Slack session for incident " + st.IncidentID,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.SlackSessionRevoked = true
	return st, nil
}

func FinishIdentityContainment(_ flow.NodeContext, st State) (Output, error) {
	return Output{
		RevokedTokens:       st.RevokedTokens,
		CollaboratorRemoved: st.CollaboratorRemoved,
		SlackSessionRevoked: st.SlackSessionRevoked,
	}, nil
}
