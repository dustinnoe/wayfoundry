// Package readissue reads a Jira ticket from the Simverse Jira SaaS twin.
package readissue

import (
	"errors"
	"net/http"

	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Tool reads one Jira issue by key (read-only).
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("jira:issue/{issue_key}"),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	issue, err := simclient.Default().GetJiraIssue(ctx, in.IssueKey)
	if err != nil {
		var he *simclient.HTTPError
		if errors.As(err, &he) && he.StatusCode == http.StatusTooManyRequests {
			return tool.Fail[Output](tool.NewFailure("JIRA_RATE_LIMITED", tool.FailureRateLimited, err.Error(), tool.Retryable(true)))
		}
		return tool.Fail[Output](tool.NewFailure("JIRA_READ_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
	}
	labels := issue.Fields.Labels
	if labels == nil {
		labels = []string{}
	}
	return tool.OK(Output{
		Key:         issue.Key,
		Summary:     issue.Fields.Summary,
		Description: issue.Fields.Description,
		Priority:    issue.Fields.Priority.Name,
		Status:      issue.Fields.Status.Name,
		Labels:      labels,
	})
}
