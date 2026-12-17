// Package postalert posts a containment summary to Slack (Communicate) using
// NeverAutoRetry() to prevent duplicate incident broadcasts when delivery is uncertain.
package postalert

import (
	slacktarget "example.com/simverse-incident-response/app/targets/slack"
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Communicate[Input, Output](
	Run,
	tool.Scope("slack:channel/{channel}"),
	tool.Preview(BuildPreview),
	tool.Target(
		slacktarget.Target,
		tool.Unverifiable(),
	),
)

func BuildPreview(_ tool.PreviewContext, in Input) (PreviewData, error) {
	return PreviewData{
		Channel: "#" + in.Channel,
		Message: in.Message,
	}, nil
}

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	ts, err := simclient.Default().PostSlackMessage(ctx, in.Channel, in.Message)
	if err != nil {
		return tool.Unknown[Output](tool.NewFailure("SLACK_POST_UNCERTAIN", tool.FailureDependency, err.Error()))
	}
	return tool.OK(Output{
		Channel: in.Channel,
		TS:      ts,
		Posted:  true,
	})
}
