package containnetwork

import (
	"strings"

	ciscoread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/cisco/read_interfaces/v1"
	ciscoshut "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/cisco/shutdown_port/v1"
	panosblock "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/paloalto/block_ip/v1"
	panosread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/paloalto/read_policy/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func InitNetworkContainment(_ flow.NodeContext, in Input) (State, error) {
	return State{Input: in}, nil
}

func PrepareNetwork(_ flow.NodeContext, st State) (State, error) { return st, nil }

func BlockC2Egress(ctx flow.NodeContext, st State) (State, error) {
	if st.C2IP == "" || st.RuleName == "" {
		return st, nil
	}
	res := tool.Call(ctx, panosblock.V1, panosblock.Input{
		DeviceID:      st.FirewallID,
		RuleName:      st.RuleName,
		DestinationIP: st.C2IP,
		Reason:        "Block active C2 egress for incident " + st.IncidentID,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.FirewallCommitted = true
	return st, nil
}

func IsolateWorkstation(ctx flow.NodeContext, st State) (State, error) {
	if st.SwitchPort == "" {
		return st, nil
	}
	res := tool.Call(ctx, ciscoshut.V1, ciscoshut.Input{
		DeviceID:  st.SwitchID,
		Interface: st.SwitchPort,
		Reason:    "Isolate compromised workstation for incident " + st.IncidentID,
	})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.PortShutDown = true
	return st, nil
}

func JoinNetworkActions(_ flow.NodeContext, br flow.Branches[State]) (State, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		if i == 0 {
			st.FirewallCommitted = bs.FirewallCommitted
		} else {
			st.PortShutDown = bs.PortShutDown
		}
	}
	return st, nil
}

func VerifyDevices(ctx flow.NodeContext, st State) (State, error) {
	st.VerifyAttempts++

	fwRes := tool.Call(ctx, panosread.V1, panosread.Input{DeviceID: st.FirewallID})
	if fwRes.Status() != tool.StatusOK {
		return st, fwRes.Err()
	}
	fwOut, _ := fwRes.Output()
	st.FirewallVerified = st.RuleName == ""
	for _, r := range fwOut.Rules {
		if r.Name == st.RuleName && r.Action == "deny" {
			st.FirewallVerified = true
			break
		}
	}

	swRes := tool.Call(ctx, ciscoread.V1, ciscoread.Input{DeviceID: st.SwitchID})
	if swRes.Status() != tool.StatusOK {
		return st, swRes.Err()
	}
	swOut, _ := swRes.Output()
	st.SwitchVerified = st.SwitchPort == ""
	for _, iface := range swOut.Interfaces {
		if strings.EqualFold(iface.Name, st.SwitchPort) && !iface.AdminUp {
			st.SwitchVerified = true
			break
		}
	}
	return st, nil
}

func RouteVerification(_ flow.NodeContext, st State) (flow.Route, error) {
	if st.FirewallVerified && st.SwitchVerified {
		return flow.Route("converged"), nil
	}
	return flow.Route("retry"), nil
}

func FinishNetworkContainment(_ flow.NodeContext, st State) (Output, error) {
	return Output{
		FirewallRule:     st.RuleName,
		SwitchPort:       st.SwitchPort,
		FirewallVerified: st.FirewallVerified,
		SwitchVerified:   st.SwitchVerified,
		VerifyAttempts:   st.VerifyAttempts,
	}, nil
}
