// Package shutdownport administratively shuts down a compromised access port on
// the Simverse Cisco IOS switch over SSH (Write) with preview and live SSH reconciliation.
package shutdownport

import (
	"strings"

	ciscotarget "example.com/simverse-incident-response/app/targets/cisco"
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("switch:{device_id}/interface/{interface}"),
	tool.Preview(BuildPreview),
	tool.Target(
		ciscotarget.Target,
		tool.VerifyWith(Reconcile),
	),
)

func BuildPreview(_ tool.PreviewContext, in Input) (PreviewData, error) {
	return PreviewData{
		Device:    in.DeviceID + " (sw01.net.simverse)",
		Interface: in.Interface,
		Command:   "configure terminal; interface " + in.Interface + "; shutdown; end; write memory",
		Reason:    in.Reason,
	}, nil
}

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	if err := simclient.Default().ShutdownSwitchInterface(ctx, in.Interface); err != nil {
		return tool.Unknown[Output](tool.NewFailure("CISCO_SSH_SHUTDOWN_UNCERTAIN", tool.FailureDependency, err.Error()))
	}
	return tool.OK(Output{
		DeviceID:   in.DeviceID,
		Interface:  in.Interface,
		AdminDown:  true,
		Reconciled: false,
	})
}

func Reconcile(ctx tool.Context, req tool.ReconcileRequest[Input]) tool.ReconcileResult[Output] {
	ifaces, err := simclient.Default().ListSwitchInterfaces(ctx)
	if err != nil {
		return tool.ReconcileUnknown[Output](tool.NewFailure("CISCO_RECONCILE_FAILED", tool.FailureDependency, err.Error()))
	}
	for _, it := range ifaces {
		if strings.EqualFold(it.Name, req.Input.Interface) {
			if !it.AdminUp {
				return tool.Reconciled(tool.OK(Output{
					DeviceID:   req.Input.DeviceID,
					Interface:  it.Name,
					AdminDown:  true,
					Reconciled: true,
				}))
			}
			return tool.Absent[Output]()
		}
	}
	return tool.ReconcileUnknown[Output](tool.NewFailure("CISCO_INTERFACE_NOT_FOUND", tool.FailureNotFound, "interface not found during reconcile"))
}
