// Package updateissue adds an audit comment and transitions a Jira incident ticket
// using jira.Target's idempotency-key policy for safe retries under transient 429/5xx faults.
package updateissue

import (
	"errors"
	"net/http"

	jiratarget "example.com/simverse-incident-response/app/targets/jira"
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("jira:issue/{issue_key}"),
	tool.Target(
		jiratarget.Target,
		tool.IdempotencyKey(func(in Input) string {
			return "jira-update-" + in.IssueKey + "-" + in.IncidentID + "-" + in.TransitionName
		}),
	),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	idemKey, _ := ctx.IdempotencyKey()
	cli := simclient.Default()
	if in.Comment != "" {
		if err := cli.AddJiraComment(ctx, in.IssueKey, in.Comment, idemKey); err != nil {
			return mapJiraErr(err)
		}
	}
	if in.TransitionName != "" {
		if err := cli.TransitionJiraIssue(ctx, in.IssueKey, in.TransitionName, idemKey); err != nil {
			return mapJiraErr(err)
		}
	}
	issue, err := cli.GetJiraIssue(ctx, in.IssueKey)
	if err != nil {
		return mapJiraErr(err)
	}
	return tool.OK(Output{
		IssueKey:   in.IssueKey,
		NewStatus:  issue.Fields.Status.Name,
		Commented:  in.Comment != "",
		Transition: in.TransitionName,
	})
}

func mapJiraErr(err error) tool.Outcome[Output] {
	var he *simclient.HTTPError
	if errors.As(err, &he) {
		if he.StatusCode == http.StatusTooManyRequests {
			return tool.Fail[Output](tool.NewFailure("JIRA_RATE_LIMITED", tool.FailureRateLimited, err.Error(), tool.Retryable(true)))
		}
		if he.StatusCode >= 500 {
			return tool.Fail[Output](tool.NewFailure("JIRA_TRANSIENT_ERROR", tool.FailureDependency, err.Error(), tool.Retryable(true)))
		}
	}
	return tool.Fail[Output](tool.NewFailure("JIRA_UPDATE_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
}
