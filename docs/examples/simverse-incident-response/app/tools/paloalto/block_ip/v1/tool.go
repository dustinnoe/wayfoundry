// Package blockip stages and commits a deny security-policy rule on the Simverse
// Palo Alto PAN-OS firewall (Write) with human preview and live running-config reconciliation.
package blockip

import (
	paloaltotarget "example.com/simverse-incident-response/app/targets/paloalto"
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("firewall:{device_id}/rule/{rule_name}"),
	tool.Preview(BuildPreview),
	tool.Target(
		paloaltotarget.Target,
		tool.VerifyWith(Reconcile),
	),
)

func BuildPreview(_ tool.PreviewContext, in Input) (PreviewData, error) {
	return PreviewData{
		Device:        in.DeviceID + " (fw01.net.simverse)",
		RuleName:      in.RuleName,
		Direction:     "trust -> untrust",
		DestinationIP: in.DestinationIP,
		Action:        "deny (stage candidate + commit running security-policy)",
		Reason:        in.Reason,
	}, nil
}

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	if err := simclient.Default().StageAndCommitBlockRule(ctx, in.RuleName, in.DestinationIP); err != nil {
		return tool.Unknown[Output](tool.NewFailure("PANOS_COMMIT_UNCERTAIN", tool.FailureDependency, err.Error()))
	}
	return tool.OK(Output{
		DeviceID:      in.DeviceID,
		RuleName:      in.RuleName,
		DestinationIP: in.DestinationIP,
		Committed:     true,
		Reconciled:    false,
	})
}

func Reconcile(ctx tool.Context, req tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	rules, err := simclient.Default().ListFirewallRules(ctx)
	if err != nil {
		return tool.ReconcileUnknown[Output](tool.NewFailure("PANOS_RECONCILE_FAILED", tool.FailureDependency, err.Error()))
	}
	for _, r := range rules {
		if r.Name == req.Input.RuleName && r.Action == "deny" {
			return tool.Reconciled(tool.OK(Output{
				DeviceID:      req.Input.DeviceID,
				RuleName:      r.Name,
				DestinationIP: r.Destination,
				Committed:     true,
				Reconciled:    true,
			}))
		}
	}
	return tool.Absent[Output]()
}
