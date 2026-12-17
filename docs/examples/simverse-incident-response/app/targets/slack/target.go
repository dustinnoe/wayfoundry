// Package slack declares the shared consistency and reliability guarantees
// of the Simverse Slack SaaS twin (https://slack.simverse).
package slack

import (
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Target declares Slack's delivery profile: eventual consistency across
// channel timelines and no idempotency keys on chat.postMessage, so alert tools
// default to non-duplicating delivery or bounded reconciliation.
var Target = tool.DefineTarget(
	tool.EventualConsistency(15*time.Second, tool.MaxProbes(3)),
	tool.NoIdempotencyKeys(),
)
