// Package cisco declares the shared consistency and reliability guarantees
// of the Simverse Cisco IOS Switch twin (sw01.net.simverse:22).
package cisco

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

// Target declares Cisco IOS SSH CLI's reliability profile: strongly consistent
// live interface status reads without idempotency keys, verified via read-only
// reconciliation when SSH connections drop mid-command.
var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.NoIdempotencyKeys(),
)
