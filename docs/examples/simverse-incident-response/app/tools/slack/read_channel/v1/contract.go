package readchannel

type Input struct {
	Channel string `json:"channel"`
}

type UserSummary struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	SessionRevoked bool   `json:"session_revoked"`
}

type Output struct {
	Channel  string        `json:"channel"`
	Messages []string      `json:"messages"`
	Users    []UserSummary `json:"users"`
}
