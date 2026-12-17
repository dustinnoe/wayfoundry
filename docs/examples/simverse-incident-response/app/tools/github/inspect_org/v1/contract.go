package inspectorg

type Input struct {
	Org string `json:"org"`
}

type RepoSummary struct {
	FullName      string   `json:"full_name"`
	Collaborators []string `json:"collaborators"`
}

type TokenSummary struct {
	ID      string   `json:"id"`
	Owner   string   `json:"owner"`
	Scopes  []string `json:"scopes"`
	Revoked bool     `json:"revoked"`
}

type Output struct {
	Org    string         `json:"org"`
	Repos  []RepoSummary  `json:"repos"`
	Tokens []TokenSummary `json:"tokens"`
}
