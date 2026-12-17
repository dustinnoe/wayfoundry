// Package readpolicy reads live running security-policy rules from the Simverse
// Palo Alto PAN-OS firewall twin over the XML API.
package readpolicy

import (
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Tool reads running firewall security policies (read-only).
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("firewall:{device_id}/policy"),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	rules, err := simclient.Default().ListFirewallRules(ctx)
	if err != nil {
		return tool.Fail[Output](tool.NewFailure("PANOS_READ_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
	}
	out := Output{
		DeviceID: in.DeviceID,
		Rules:    make([]RuleSummary, 0, len(rules)),
	}
	for _, r := range rules {
		out.Rules = append(out.Rules, RuleSummary{
			Name:        r.Name,
			Source:      r.Source,
			Destination: r.Destination,
			Action:      r.Action,
		})
	}
	return tool.OK(out)
}
