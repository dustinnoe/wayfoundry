package containidentities

type Input struct {
	IncidentID         string   `json:"incident_id"`
	Org                string   `json:"org"`
	CompromisedTokens  []string `json:"compromised_tokens"`
	CompromisedRepo    string   `json:"compromised_repo"`
	CompromisedUser    string   `json:"compromised_user"`
	CompromisedSlackID string   `json:"compromised_slack_id"`
}

type TokenTarget struct {
	TokenID string `json:"token_id"`
}

type State struct {
	Input
	LastRevokedToken    string   `json:"last_revoked_token"`
	RevokedTokens       []string `json:"revoked_tokens"`
	CollaboratorRemoved bool     `json:"collaborator_removed"`
	SlackSessionRevoked bool     `json:"slack_session_revoked"`
}

type Output struct {
	RevokedTokens       []string `json:"revoked_tokens"`
	CollaboratorRemoved bool     `json:"collaborator_removed"`
	SlackSessionRevoked bool     `json:"slack_session_revoked"`
}
