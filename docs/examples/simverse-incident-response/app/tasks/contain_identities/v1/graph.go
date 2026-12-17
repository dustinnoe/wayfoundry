// Package containidentities revokes compromised GitHub PATs concurrently via
// flow.Collection (with branch-level checkpointing and disjoint scopes), removes
// the compromised collaborator, and revokes the Slack session.
package containidentities

import (
	ghremovecollab "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/github/remove_collaborator/v1"
	ghrevoketok "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/github/revoke_token/v1"
	slackrevoke "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/slack/revoke_session/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.Task[Input, State, Output](
	flow.Init(InitIdentityContainment),
	flow.Uses(ghrevoketok.V1, ghremovecollab.V1, slackrevoke.V1),
	flow.Edges(
		flow.StartAt(SelectTokens),
		flow.Edge(JoinTokenRevocations, RemoveCollaborator),
		flow.Edge(RemoveCollaborator, RevokeSlackSession),
		flow.Edge(RevokeSlackSession, flow.Finish(FinishIdentityContainment)),
	),
	flow.Collection[State, TokenTarget]("revoke_tokens", SelectTokens, TokenKey, RevokeOneToken).
		Max(8).
		IndependentEffects().
		Join(JoinTokenRevocations),
)
