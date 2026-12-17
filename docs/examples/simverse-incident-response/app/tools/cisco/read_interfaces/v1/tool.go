// Package readinterfaces queries live interface admin/oper states on the
// Simverse Cisco IOS switch twin over SSH.
package readinterfaces

import (
	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Tool reads live switch interface statuses (read-only).
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("switch:{device_id}/interfaces"),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
	ifaces, err := simclient.Default().ListSwitchInterfaces(ctx)
	if err != nil {
		return tool.Fail[Output](tool.NewFailure("CISCO_SSH_READ_FAILED", tool.FailureDependency, err.Error(), tool.Retryable(true)))
	}
	out := Output{
		DeviceID:   in.DeviceID,
		Interfaces: make([]InterfaceSummary, 0, len(ifaces)),
	}
	for _, it := range ifaces {
		out.Interfaces = append(out.Interfaces, InterfaceSummary{
			Name:      it.Name,
			IPAddress: it.IPAddress,
			AdminUp:   it.AdminUp,
			Status:    it.Status,
		})
	}
	return tool.OK(out)
}
