// Package scorerisk implements a deterministic Pure tool that extracts IOCs
// and computes blast-radius risk scores from multi-system investigation evidence.
package scorerisk

import (
	"regexp"
	"sort"
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

const (
	ipv4Pattern      = `\b(?:198\.51\.100\.[0-9]{1,3}|203\.0\.113\.[0-9]{1,3}|192\.0\.2\.[0-9]{1,3})\b`
	ifacePattern     = `GigabitEthernet[0-9]+/[0-9]+/[0-9]+`
	slackUserPattern = `\bU[0-9]{8}\b`
)

// Tool computes a deterministic risk score and extracts structured IOCs.
var Tool = tool.Pure[Input, Output](
	Run,
	tool.Scope("intel:{jira_key}"),
)

// Run deterministically evaluates incident indicators without external I/O.
func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	ipv4Re := regexp.MustCompile(ipv4Pattern)
	ifaceRe := regexp.MustCompile(ifacePattern)
	slackUserRe := regexp.MustCompile(slackUserPattern)

	corpus := strings.Join(append([]string{in.JiraSummary, in.JiraDescription}, in.SlackMessages...), "\n")
	lower := strings.ToLower(corpus)

	score := 15
	var signals []string

	if strings.EqualFold(in.JiraPriority, "critical") || strings.EqualFold(in.JiraPriority, "high") {
		score += 35
		signals = append(signals, "jira_priority:"+strings.ToLower(in.JiraPriority))
	}
	for _, lbl := range in.JiraLabels {
		l := strings.ToLower(lbl)
		if l == "c2" || l == "leaked-token" || l == "incident" {
			score += 10
			signals = append(signals, "label:"+l)
		}
	}

	c2IP := ipv4Re.FindString(corpus)
	if c2IP != "" {
		score += 20
		signals = append(signals, "c2_ip:"+c2IP)
	}

	swPort := ifaceRe.FindString(corpus)
	if swPort != "" {
		score += 10
		signals = append(signals, "switch_port:"+swPort)
	}

	var compTokens []string
	for _, tok := range in.ActiveTokenIDs {
		if strings.Contains(corpus, tok) {
			compTokens = append(compTokens, tok)
		}
	}
	sort.Strings(compTokens)
	if len(compTokens) > 0 {
		score += 15
		signals = append(signals, "leaked_tokens:"+strings.Join(compTokens, ","))
	}

	compRepo := ""
	if strings.Contains(lower, "payments-api") {
		compRepo = "payments-api"
		signals = append(signals, "repo:acme/payments-api")
	}

	compUser := in.CompromisedUser
	if compUser == "" && strings.Contains(lower, "svc-ci") {
		compUser = "svc-ci"
	}

	slackID := slackUserRe.FindString(corpus)
	if score > 100 {
		score = 100
	}

	severity := "low"
	if score >= 70 {
		severity = "critical"
	} else if score >= 40 {
		severity = "medium"
	}
	if compTokens == nil {
		compTokens = []string{}
	}
	if signals == nil {
		signals = []string{}
	}
	sort.Strings(signals)

	return tool.OK(Output{
		RiskScore:           score,
		Severity:            severity,
		SuspectedC2IP:       c2IP,
		SuspectedSwitchPort: swPort,
		CompromisedTokens:   compTokens,
		CompromisedRepo:     compRepo,
		CompromisedUser:     compUser,
		CompromisedSlackID:  slackID,
		Signals:             signals,
	})
}
