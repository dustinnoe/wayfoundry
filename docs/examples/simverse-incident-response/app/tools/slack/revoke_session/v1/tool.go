// Package revokesession terminates a compromised Slack user's active sessions (Destroy)
// and overrides slack.Target with StrongConsistency() for direct session verification.
package revokesession

import (
	slacktarget "example.com/simverse-incident-response/app/targets/slack"
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Destroy[Input, Output](
	Run,
	tool.Scope("slack:user/{user_id}"),
	tool.Preview(BuildPreview),
	tool.Target(
		slacktarget.Target,
		tool.StrongConsistency(),
		tool.VerifyWith(Reconcile),
	),
)

func BuildPreview(_ tool.PreviewContext, in Input) (PreviewData, error) {
	return PreviewData{
		Action:   "POST https://slack.simverse/api/admin.users.revoke",
		UserID:   in.UserID,
		Username: in.Username,
		Reason:   in.Reason,
	}, nil
}

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	if err := simclient.Default().RevokeSlackUser(ctx, in.UserID); err != nil {
		return tool.Unknown[Output](tool.NewFailure("SLACK_REVOKE_UNCERTAIN", tool.FailureDependency, err.Error()))
	}
	return tool.OK(Output{UserID: in.UserID, Revoked: true, Reconciled: false})
}

func Reconcile(ctx tool.Context, req tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	users, err := simclient.Default().ListSlackUsers(ctx)
	if err != nil {
		return tool.ReconcileUnknown[Output](tool.NewFailure("SLACK_RECONCILE_FAILED", tool.FailureDependency, err.Error()))
	}
	for _, u := range users {
		if u.ID == req.Input.UserID {
			if u.SessionRevoked {
				return tool.Reconciled(tool.OK(Output{UserID: u.ID, Revoked: true, Reconciled: true}))
			}
			return tool.Absent[Output]()
		}
	}
	return tool.ReconcileUnknown[Output](tool.NewFailure("SLACK_USER_NOT_FOUND", tool.FailureNotFound, "user not found during reconcile"))
}
