// Package removecollaborator removes a compromised collaborator from a private
// GitHub repository (Destroy) with preview and read-only reconciliation.
package removecollaborator

import (
	"slices"

	githubtarget "example.com/simverse-incident-response/app/targets/github"
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Destroy[Input, Output](
	Run,
	tool.Scope("github:repo/{owner}/{repo}/{username}"),
	tool.Preview(BuildPreview),
	tool.Target(
		githubtarget.Target,
		tool.VerifyWith(Reconcile),
	),
)

func BuildPreview(_ tool.PreviewContext, in Input) (PreviewData, error) {
	return PreviewData{
		Action:     "DELETE https://github.simverse/repos/" + in.Owner + "/" + in.Repo + "/collaborators/" + in.Username,
		Repository: in.Owner + "/" + in.Repo,
		Username:   in.Username,
		Reason:     in.Reason,
	}, nil
}

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	if err := simclient.Default().RemoveGitHubCollaborator(ctx, in.Owner, in.Repo, in.Username); err != nil {
		return tool.Unknown[Output](tool.NewFailure("GITHUB_REMOVE_COLLAB_UNCERTAIN", tool.FailureDependency, err.Error()))
	}
	return tool.OK(Output{Repository: in.Owner + "/" + in.Repo, Username: in.Username, Removed: true, Reconciled: false})
}

func Reconcile(ctx tool.Context, req tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	collabs, err := simclient.Default().ListGitHubCollaborators(ctx, req.Input.Owner, req.Input.Repo)
	if err != nil {
		return tool.ReconcileUnknown[Output](tool.NewFailure("GITHUB_RECONCILE_COLLAB_FAILED", tool.FailureDependency, err.Error()))
	}
	if !slices.Contains(collabs, req.Input.Username) {
		return tool.Reconciled(tool.OK(Output{
			Repository: req.Input.Owner + "/" + req.Input.Repo,
			Username:   req.Input.Username,
			Removed:    true,
			Reconciled: true,
		}))
	}
	return tool.Absent[Output]()
}
