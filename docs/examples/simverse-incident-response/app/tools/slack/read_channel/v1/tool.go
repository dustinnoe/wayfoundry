// Package readchannel reads recent messages and workspace users from the Simverse Slack twin.
package readchannel

import (
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Tool reads channel history and member session states (read-only).
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("slack:channel/{channel}"),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	cli := simclient.Default()
	msgs, err := cli.ListSlackHistory(ctx, in.Channel)
	if err != nil {
		return tool.Fail[Output](tool.NewFailure("SLACK_HISTORY_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
	}
	users, err := cli.ListSlackUsers(ctx)
	if err != nil {
		return tool.Fail[Output](tool.NewFailure("SLACK_USERS_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
	}
	out := Output{
		Channel:  in.Channel,
		Messages: make([]string, 0, len(msgs)),
		Users:    make([]UserSummary, 0, len(users)),
	}
	for _, m := range msgs {
		out.Messages = append(out.Messages, m.Text)
	}
	for _, u := range users {
		out.Users = append(out.Users, UserSummary{
			ID:             u.ID,
			Name:           u.Name,
			SessionRevoked: u.SessionRevoked,
		})
	}
	return tool.OK(out)
}
