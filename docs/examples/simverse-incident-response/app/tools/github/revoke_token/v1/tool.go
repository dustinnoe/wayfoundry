// Package revoketoken revokes a compromised GitHub Personal Access Token (Destroy)
// with an explicit human preview and read-only reconciliation against GET /user/tokens/{id}.
package revoketoken

import (
	githubtarget "example.com/simverse-incident-response/app/targets/github"
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Tool revokes a GitHub PAT under strict action-bound approval and read-only reconciliation.
var Tool = tool.Destroy[Input, Output](
	Run,
	tool.Scope("github:token/{token_id}"),
	tool.Preview(BuildPreview),
	tool.Target(
		githubtarget.Target,
		tool.VerifyWith(Reconcile),
	),
)

func BuildPreview(_ tool.PreviewContext, in Input) (PreviewData, error) {
	return PreviewData{
		Action:  "POST https://github.simverse/applications/tokens/revoke",
		TokenID: in.TokenID,
		Reason:  in.Reason,
		Impact:  "Irreversibly revokes GitHub PAT; all CI workflows using this token will lose access immediately.",
	}, nil
}

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	if err := simclient.Default().RevokeGitHubToken(ctx, in.TokenID); err != nil {
		return tool.Unknown[Output](tool.NewFailure("GITHUB_REVOKE_UNCERTAIN", tool.FailureDependency, err.Error()))
	}
	return tool.OK(Output{TokenID: in.TokenID, Revoked: true, Reconciled: false})
}

func Reconcile(ctx tool.Context, req tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	tok, err := simclient.Default().GetGitHubToken(ctx, req.Input.TokenID)
	if err != nil {
		return tool.ReconcileUnknown[Output](tool.NewFailure("GITHUB_RECONCILE_FAILED", tool.FailureDependency, err.Error()))
	}
	if tok.Revoked {
		return tool.Reconciled(tool.OK(Output{TokenID: tok.ID, Revoked: true, Reconciled: true}))
	}
	return tool.Absent[Output]()
}
