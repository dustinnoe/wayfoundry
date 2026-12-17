// Package github declares the shared consistency and reliability guarantees
// of the Simverse GitHub SaaS twin (https://github.simverse).
package github

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

// Target declares GitHub's consistency contract: strongly consistent primary
// reads and no native idempotency keys on destructive token/collaborator calls,
// so mutating tools verify uncertain outcomes via read-only reconciliation.
var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.NoIdempotencyKeys(),
)
