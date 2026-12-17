// Package paloalto declares the shared consistency and reliability guarantees
// of the Simverse Palo Alto PAN-OS Firewall twin (https://fw01.net.simverse).
package paloalto

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

// Target declares PAN-OS XML API's reliability profile: strongly consistent
// running security-policy reads after commit, without native idempotency keys,
// requiring read-only reconciliation after mid-commit crashes or drops.
var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.NoIdempotencyKeys(),
)
