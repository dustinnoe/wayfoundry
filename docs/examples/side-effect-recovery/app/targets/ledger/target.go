// Package ledger declares the shared consistency and reliability guarantees
// of the PayCo Settlement Ledger platform.
package ledger

import (
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Target declares PayCo Ledger's default external-system capabilities:
// strongly consistent primary lookups and 24-hour idempotency keys.
// Individual tools inherit these capabilities and may override specific
// fields when an endpoint behaves differently.
var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.SupportsIdempotencyKeys(tool.Retention(24*time.Hour)),
)
