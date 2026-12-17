// Package reportandclose reads the verified Evidence Dossier artifact, updates
// Jira with idempotency protection, broadcasts a containment summary to Slack,
// and commits a final Compliance Audit Report artifact.
package reportandclose

import (
	jiraupdate "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/jira/update_issue/v1"
	slackpost "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/slack/post_alert/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.Task[Input, State, Output](
	flow.Init(InitReporting),
	flow.Uses(jiraupdate.V1, slackpost.V1),
	flow.Chain(
		LoadDossier,
		UpdateJiraTicket,
		NotifySecOps,
		CommitAuditReport,
		flow.Finish(FinishReport),
	),
)
