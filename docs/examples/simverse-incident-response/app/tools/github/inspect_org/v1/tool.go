// Package inspectorg reads GitHub repositories, collaborators, and active PATs
// from the Simverse GitHub SaaS twin.
package inspectorg

import (
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Tool reads organization repositories and tokens (read-only).
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("github:org/{org}"),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	cli := simclient.Default()
	repos, err := cli.ListGitHubRepos(ctx)
	if err != nil {
		return tool.Fail[Output](tool.NewFailure("GITHUB_READ_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
	}
	tokens, err := cli.ListGitHubTokens(ctx)
	if err != nil {
		return tool.Fail[Output](tool.NewFailure("GITHUB_TOKENS_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
	}
	out := Output{
		Org:    in.Org,
		Repos:  make([]RepoSummary, 0, len(repos)),
		Tokens: make([]TokenSummary, 0, len(tokens)),
	}
	for _, r := range repos {
		if r.Owner == in.Org {
			collabs := r.Collaborators
			if collabs == nil {
				collabs = []string{}
			}
			out.Repos = append(out.Repos, RepoSummary{FullName: r.FullName, Collaborators: collabs})
		}
	}
	for _, t := range tokens {
		scopes := t.Scopes
		if scopes == nil {
			scopes = []string{}
		}
		out.Tokens = append(out.Tokens, TokenSummary{ID: t.ID, Owner: t.Owner, Scopes: scopes, Revoked: t.Revoked})
	}
	return tool.OK(out)
}
