// Package testdata embeds canonical WayFoundry JSON fixtures used by
// WayFoundry-UI's built-in --demo mode and automated tests.
package testdata

import "embed"

// IssueTriage holds a self-contained canonical 0.1.0-draft issue-triage run bundle.
//
//go:embed issue-triage/manifest.json issue-triage/events.json issue-triage/run-projection.json issue-triage/failure.json issue-triage/approvals.json issue-triage/operations.json issue-triage/tool-outcomes.json
var IssueTriage embed.FS
