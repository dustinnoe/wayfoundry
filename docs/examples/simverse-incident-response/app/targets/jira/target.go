// Package jira declares the shared consistency and reliability guarantees
// of the Simverse Jira SaaS twin (https://jira.simverse).
package jira

import (
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Target declares Jira's reliability profile: strongly consistent issue reads
// and idempotency-key support (24h retention) for safe retry under 429/5xx faults.
var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.SupportsIdempotencyKeys(tool.Retention(24*time.Hour)),
)
