// Package simclient provides lightweight HTTP, PAN-OS XML API, Cisco IOS SSH,
// and /_admin control-plane clients for interacting with a live Simverse lab.
package simclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Config holds endpoints and credentials for a Simverse lab environment.
type Config struct {
	GitHubBaseURL   string
	JiraBaseURL     string
	SlackBaseURL    string
	PaloAltoBaseURL string
	PaloAltoAPIKey  string
	CiscoSSHAddr    string
	CiscoSSHUser    string
	CiscoSSHPass    string
	AdminBaseURL    string
	CACertPath      string
}

// DefaultConfig returns defaults for a standard Simverse lab onboarded via
// Split-DNS (*.simverse) + WireGuard (10.10.0.0/16), overridable via env vars.
func DefaultConfig() Config {
	return Config{
		GitHubBaseURL:   envOr("SIMVERSE_GITHUB_URL", "https://github.simverse"),
		JiraBaseURL:     envOr("SIMVERSE_JIRA_URL", "https://jira.simverse"),
		SlackBaseURL:    envOr("SIMVERSE_SLACK_URL", "https://slack.simverse"),
		PaloAltoBaseURL: envOr("SIMVERSE_PALOALTO_URL", "https://fw01.net.simverse"),
		PaloAltoAPIKey:  envOr("SIMVERSE_PANOS_API_KEY", "SIMVERSE_PANOS_API_KEY"),
		CiscoSSHAddr:    envOr("SIMVERSE_CISCO_SSH_ADDR", "10.10.0.2:22"),
		CiscoSSHUser:    envOr("SIMVERSE_CISCO_SSH_USER", "admin"),
		CiscoSSHPass:    envOr("SIMVERSE_CISCO_SSH_PASS", "simverse"),
		AdminBaseURL:    envOr("SIMVERSE_ADMIN_URL", "http://127.0.0.1:9090"),
		CACertPath:      os.Getenv("SIMVERSE_CA_CERT"),
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return strings.TrimRight(v, "/")
	}
	return fallback
}

// Client talks to all five Simverse twins and the /_admin control plane.
type Client struct {
	cfg         Config
	http        *http.Client
	silentTrace bool
}

// Silent returns a shallow copy of Client that suppresses wire trace callbacks
// (useful for UI background state polling so only workflow tool calls appear in traces).
func (c *Client) Silent() *Client {
	cp := *c
	cp.silentTrace = true
	return &cp
}

// Default returns a Client configured from DefaultConfig().
func Default() *Client {
	return New(DefaultConfig())
}

// New constructs a Client with optional custom CA certificate loading.
func New(cfg Config) *Client {
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if cfg.CACertPath != "" {
		if pemBytes, err := os.ReadFile(cfg.CACertPath); err == nil {
			pool, _ := x509.SystemCertPool()
			if pool == nil {
				pool = x509.NewCertPool()
			}
			pool.AppendCertsFromPEM(pemBytes)
			tlsCfg.RootCAs = pool
		}
	}
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: tlsCfg,
			},
		},
	}
}

// HTTPError represents a non-2xx response from a Simverse twin (including injected faults).
type HTTPError struct {
	StatusCode int
	Body       string
	IsFault    bool
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, strings.TrimSpace(e.Body))
}

// DeadlineContext is satisfied by both standard context.Context and WayFoundry tool.Context.
type DeadlineContext interface {
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
}

type stdCtxAdapter struct {
	DeadlineContext
}

func (stdCtxAdapter) Value(any) any { return nil }

func stdCtx(ctx DeadlineContext) context.Context {
	if ctx == nil {
		return context.Background()
	}
	if sc, ok := ctx.(context.Context); ok {
		return sc
	}
	return stdCtxAdapter{ctx}
}

func (c *Client) doJSON(ctx DeadlineContext, method, fullURL string, reqBody any, headers map[string]string, dst any) error {
	start := time.Now()
	var r io.Reader
	var reqBodyStr string
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		reqBodyStr = string(b)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(stdCtx(ctx), method, fullURL, r)
	if err != nil {
		return err
	}
	traceHeaders := map[string]string{}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
		traceHeaders["Content-Type"] = "application/json"
	}
	for k, v := range headers {
		req.Header.Set(k, v)
		traceHeaders[k] = v
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.emitTrace(TraceEntry{
			Kind:           "http",
			Twin:           inferTwin(fullURL),
			Method:         method,
			URL:            redactURL(fullURL),
			RequestHeaders: traceHeaders,
			RequestBody:    reqBodyStr,
			DurationMS:     time.Since(start).Milliseconds(),
			Error:          err.Error(),
		})
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return err
	}
	c.emitTrace(TraceEntry{
		Kind:           "http",
		Twin:           inferTwin(fullURL),
		Method:         method,
		URL:            redactURL(fullURL),
		RequestHeaders: traceHeaders,
		RequestBody:    reqBodyStr,
		StatusCode:     resp.StatusCode,
		ResponseBody:   strings.TrimSpace(string(body)),
		DurationMS:     time.Since(start).Milliseconds(),
	})
	if resp.StatusCode >= 400 {
		return &HTTPError{
			StatusCode: resp.StatusCode,
			Body:       string(body),
			IsFault:    resp.Header.Get("X-Simverse-Fault") != "",
		}
	}
	if dst != nil && len(bytes.TrimSpace(body)) > 0 {
		return json.Unmarshal(body, dst)
	}
	return nil
}

// -----------------------------------------------------------------------------
// GitHub Twin
// -----------------------------------------------------------------------------

type GitHubRepo struct {
	Owner         string   `json:"owner"`
	Name          string   `json:"name"`
	FullName      string   `json:"full_name"`
	Private       bool     `json:"private"`
	Collaborators []string `json:"collaborators"`
}

type GitHubToken struct {
	ID      string   `json:"id"`
	Owner   string   `json:"owner"`
	Scopes  []string `json:"scopes"`
	Revoked bool     `json:"revoked"`
}

func (c *Client) ListGitHubRepos(ctx DeadlineContext) ([]GitHubRepo, error) {
	var out []GitHubRepo
	err := c.doJSON(ctx, http.MethodGet, c.cfg.GitHubBaseURL+"/user/repos", nil, nil, &out)
	return out, err
}

func (c *Client) ListGitHubTokens(ctx DeadlineContext) ([]GitHubToken, error) {
	var out []GitHubToken
	err := c.doJSON(ctx, http.MethodGet, c.cfg.GitHubBaseURL+"/user/tokens", nil, nil, &out)
	return out, err
}

func (c *Client) GetGitHubToken(ctx DeadlineContext, tokenID string) (GitHubToken, error) {
	var out GitHubToken
	err := c.doJSON(ctx, http.MethodGet, c.cfg.GitHubBaseURL+"/user/tokens/"+url.PathEscape(tokenID), nil, nil, &out)
	return out, err
}

func (c *Client) RevokeGitHubToken(ctx DeadlineContext, tokenID string) error {
	return c.doJSON(ctx, http.MethodPost, c.cfg.GitHubBaseURL+"/applications/tokens/revoke", map[string]string{"id": tokenID}, nil, nil)
}

func (c *Client) RemoveGitHubCollaborator(ctx DeadlineContext, owner, repo, username string) error {
	u := fmt.Sprintf("%s/repos/%s/%s/collaborators/%s",
		c.cfg.GitHubBaseURL, url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(username))
	return c.doJSON(ctx, http.MethodDelete, u, nil, nil, nil)
}

func (c *Client) ListGitHubCollaborators(ctx DeadlineContext, owner, repo string) ([]string, error) {
	repos, err := c.ListGitHubRepos(ctx)
	if err != nil {
		return nil, err
	}
	target := owner + "/" + repo
	for _, r := range repos {
		if r.FullName == target || (r.Owner == owner && r.Name == repo) {
			return r.Collaborators, nil
		}
	}
	return nil, errors.New("repository not found: " + target)
}

// -----------------------------------------------------------------------------
// Jira Twin
// -----------------------------------------------------------------------------

type JiraIssue struct {
	Key    string `json:"key"`
	Fields struct {
		Summary     string   `json:"summary"`
		Description string   `json:"description"`
		Labels      []string `json:"labels"`
		Priority    struct {
			Name string `json:"name"`
		} `json:"priority"`
		Status struct {
			Name string `json:"name"`
		} `json:"status"`
		IssueType struct {
			Name string `json:"name"`
		} `json:"issuetype"`
		Comments []struct {
			ID   string `json:"id"`
			Body string `json:"body"`
		} `json:"comments"`
	} `json:"fields"`
}

func (c *Client) GetJiraIssue(ctx DeadlineContext, key string) (JiraIssue, error) {
	var out JiraIssue
	err := c.doJSON(ctx, http.MethodGet, c.cfg.JiraBaseURL+"/rest/api/3/issue/"+url.PathEscape(key), nil, nil, &out)
	return out, err
}

func (c *Client) AddJiraComment(ctx DeadlineContext, key, body, idemKey string) error {
	headers := map[string]string{}
	if idemKey != "" {
		headers["Idempotency-Key"] = idemKey
	}
	return c.doJSON(ctx, http.MethodPost,
		c.cfg.JiraBaseURL+"/rest/api/3/issue/"+url.PathEscape(key)+"/comment",
		map[string]string{"body": body}, headers, nil)
}

func (c *Client) TransitionJiraIssue(ctx DeadlineContext, key, transitionName, idemKey string) error {
	headers := map[string]string{}
	if idemKey != "" {
		headers["Idempotency-Key"] = idemKey
	}
	payload := map[string]any{"transition": map[string]string{"name": transitionName}}
	return c.doJSON(ctx, http.MethodPost,
		c.cfg.JiraBaseURL+"/rest/api/3/issue/"+url.PathEscape(key)+"/transitions",
		payload, headers, nil)
}

// -----------------------------------------------------------------------------
// Slack Twin
// -----------------------------------------------------------------------------

type SlackMessage struct {
	TS      string `json:"ts"`
	Channel string `json:"channel"`
	User    string `json:"user"`
	Text    string `json:"text"`
}

type SlackUser struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	RealName       string `json:"real_name"`
	Email          string `json:"email"`
	SessionRevoked bool   `json:"session_revoked"`
}

func (c *Client) ListSlackHistory(ctx DeadlineContext, channel string) ([]SlackMessage, error) {
	var resp struct {
		OK       bool           `json:"ok"`
		Error    string         `json:"error"`
		Messages []SlackMessage `json:"messages"`
	}
	u := c.cfg.SlackBaseURL + "/api/conversations.history?channel=" + url.QueryEscape(channel)
	if err := c.doJSON(ctx, http.MethodGet, u, nil, nil, &resp); err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("slack conversations.history failed: %s", resp.Error)
	}
	return resp.Messages, nil
}

func (c *Client) ListSlackUsers(ctx DeadlineContext) ([]SlackUser, error) {
	var resp struct {
		OK      bool        `json:"ok"`
		Error   string      `json:"error"`
		Members []SlackUser `json:"members"`
	}
	if err := c.doJSON(ctx, http.MethodGet, c.cfg.SlackBaseURL+"/api/users.list", nil, nil, &resp); err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("slack users.list failed: %s", resp.Error)
	}
	return resp.Members, nil
}

func (c *Client) RevokeSlackUser(ctx DeadlineContext, userID string) error {
	var resp struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := c.doJSON(ctx, http.MethodPost, c.cfg.SlackBaseURL+"/api/admin.users.revoke", map[string]string{"user_id": userID}, nil, &resp); err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("slack admin.users.revoke failed: %s", resp.Error)
	}
	return nil
}

func (c *Client) PostSlackMessage(ctx DeadlineContext, channel, text string) (string, error) {
	var resp struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
		TS    string `json:"ts"`
	}
	if err := c.doJSON(ctx, http.MethodPost, c.cfg.SlackBaseURL+"/api/chat.postMessage", map[string]string{"channel": channel, "text": text}, nil, &resp); err != nil {
		return "", err
	}
	if !resp.OK {
		return "", fmt.Errorf("slack chat.postMessage failed: %s", resp.Error)
	}
	return resp.TS, nil
}

// -----------------------------------------------------------------------------
// Palo Alto PAN-OS Firewall Twin (XML API)
// -----------------------------------------------------------------------------

type FirewallRule struct {
	Name        string `json:"name"`
	From        string `json:"from"`
	To          string `json:"to"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Action      string `json:"action"`
}

type panosPolicyResponse struct {
	Status string `xml:"status,attr"`
	Result struct {
		Rules struct {
			Entries []struct {
				Name        string   `xml:"name,attr"`
				From        []string `xml:"from>member"`
				To          []string `xml:"to>member"`
				Source      []string `xml:"source>member"`
				Destination []string `xml:"destination>member"`
				Action      string   `xml:"action"`
			} `xml:"entry"`
		} `xml:"rules"`
	} `xml:"result"`
}

func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func (c *Client) ListFirewallRules(ctx DeadlineContext) ([]FirewallRule, error) {
	start := time.Now()
	q := url.Values{}
	q.Set("type", "op")
	q.Set("cmd", "<show><running><security-policy/></running></show>")
	q.Set("key", c.cfg.PaloAltoAPIKey)
	fullURL := c.cfg.PaloAltoBaseURL + "/api/?" + q.Encode()
	req, err := http.NewRequestWithContext(stdCtx(ctx), http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.emitTrace(TraceEntry{
			Kind:       "http",
			Twin:       "fw01",
			Method:     http.MethodGet,
			URL:        redactURL(fullURL),
			DurationMS: time.Since(start).Milliseconds(),
			Error:      err.Error(),
		})
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, err
	}
	c.emitTrace(TraceEntry{
		Kind:         "http",
		Twin:         "fw01",
		Method:       http.MethodGet,
		URL:          redactURL(fullURL),
		StatusCode:   resp.StatusCode,
		ResponseBody: strings.TrimSpace(string(body)),
		DurationMS:   time.Since(start).Milliseconds(),
	})
	if resp.StatusCode >= 400 {
		return nil, &HTTPError{StatusCode: resp.StatusCode, Body: string(body), IsFault: resp.Header.Get("X-Simverse-Fault") != ""}
	}
	var parsed panosPolicyResponse
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("parse PAN-OS XML: %w", err)
	}
	out := make([]FirewallRule, 0, len(parsed.Result.Rules.Entries))
	for _, e := range parsed.Result.Rules.Entries {
		out = append(out, FirewallRule{
			Name:        e.Name,
			From:        firstOrEmpty(e.From),
			To:          firstOrEmpty(e.To),
			Source:      firstOrEmpty(e.Source),
			Destination: firstOrEmpty(e.Destination),
			Action:      e.Action,
		})
	}
	return out, nil
}

func (c *Client) StageAndCommitBlockRule(ctx DeadlineContext, ruleName, destinationIP string) error {
	elem := fmt.Sprintf(
		`<entry name=%q><from><member>trust</member></from><to><member>untrust</member></to><source><member>any</member></source><destination><member>%s</member></destination><action>deny</action></entry>`,
		ruleName, destinationIP,
	)
	qSet := url.Values{}
	qSet.Set("type", "config")
	qSet.Set("action", "set")
	qSet.Set("key", c.cfg.PaloAltoAPIKey)
	qSet.Set("element", elem)
	if err := c.doPANOSPost(ctx, c.cfg.PaloAltoBaseURL+"/api/?"+qSet.Encode()); err != nil {
		return err
	}
	qCommit := url.Values{}
	qCommit.Set("type", "commit")
	qCommit.Set("key", c.cfg.PaloAltoAPIKey)
	return c.doPANOSPost(ctx, c.cfg.PaloAltoBaseURL+"/api/?"+qCommit.Encode())
}

func (c *Client) doPANOSPost(ctx DeadlineContext, fullURL string) error {
	start := time.Now()
	req, err := http.NewRequestWithContext(stdCtx(ctx), http.MethodPost, fullURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.emitTrace(TraceEntry{
			Kind:       "http",
			Twin:       "fw01",
			Method:     http.MethodPost,
			URL:        redactURL(fullURL),
			DurationMS: time.Since(start).Milliseconds(),
			Error:      err.Error(),
		})
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return err
	}
	c.emitTrace(TraceEntry{
		Kind:         "http",
		Twin:         "fw01",
		Method:       http.MethodPost,
		URL:          redactURL(fullURL),
		StatusCode:   resp.StatusCode,
		ResponseBody: strings.TrimSpace(string(body)),
		DurationMS:   time.Since(start).Milliseconds(),
	})
	if resp.StatusCode >= 400 {
		return &HTTPError{StatusCode: resp.StatusCode, Body: string(body), IsFault: resp.Header.Get("X-Simverse-Fault") != ""}
	}
	if !strings.Contains(string(body), `status="success"`) {
		return fmt.Errorf("PAN-OS returned non-success response: %s", strings.TrimSpace(string(body)))
	}
	return nil
}

// -----------------------------------------------------------------------------
// Cisco IOS Switch Twin (SSH CLI)
// -----------------------------------------------------------------------------

type SwitchInterface struct {
	Name        string `json:"name"`
	IPAddress   string `json:"ip_address"`
	AdminUp     bool   `json:"admin_up"`
	Status      string `json:"status"`
	Protocol    string `json:"protocol"`
	Description string `json:"description,omitempty"`
}

func (c *Client) RunCiscoSSH(ctx DeadlineContext, command string) (string, error) {
	start := time.Now()
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(stdCtx(ctx), "tcp", c.cfg.CiscoSSHAddr)
	if err != nil {
		c.emitTrace(TraceEntry{
			Kind:       "ssh",
			Twin:       "sw01",
			Host:       c.cfg.CiscoSSHUser + "@" + c.cfg.CiscoSSHAddr,
			Command:    command,
			DurationMS: time.Since(start).Milliseconds(),
			Error:      err.Error(),
		})
		return "", err
	}
	sshCfg := &ssh.ClientConfig{
		User:            c.cfg.CiscoSSHUser,
		Auth:            []ssh.AuthMethod{ssh.Password(c.cfg.CiscoSSHPass)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	cConn, chans, reqs, err := ssh.NewClientConn(conn, c.cfg.CiscoSSHAddr, sshCfg)
	if err != nil {
		_ = conn.Close()
		c.emitTrace(TraceEntry{
			Kind:       "ssh",
			Twin:       "sw01",
			Host:       c.cfg.CiscoSSHUser + "@" + c.cfg.CiscoSSHAddr,
			Command:    command,
			DurationMS: time.Since(start).Milliseconds(),
			Error:      err.Error(),
		})
		return "", err
	}
	client := ssh.NewClient(cConn, chans, reqs)
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer sess.Close()
	out, err := sess.CombinedOutput(command)
	entry := TraceEntry{
		Kind:       "ssh",
		Twin:       "sw01",
		Host:       c.cfg.CiscoSSHUser + "@" + c.cfg.CiscoSSHAddr,
		Command:    command,
		Output:     strings.TrimSpace(string(out)),
		DurationMS: time.Since(start).Milliseconds(),
	}
	if err != nil {
		entry.Error = err.Error()
	}
	c.emitTrace(entry)
	return string(out), err
}

func (c *Client) ListSwitchInterfaces(ctx DeadlineContext) ([]SwitchInterface, error) {
	raw, err := c.RunCiscoSSH(ctx, "show ip interface brief")
	if err != nil {
		return nil, err
	}
	var out []SwitchInterface
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "Interface") || strings.HasPrefix(line, "---") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		name := fields[0]
		ip := fields[1]
		lower := strings.ToLower(line)
		adminUp := !strings.Contains(lower, "administratively down")
		status := "up"
		proto := "up"
		if !adminUp {
			status = "administratively down"
			proto = "down"
		} else if len(fields) >= 6 {
			status = fields[len(fields)-2]
			proto = fields[len(fields)-1]
		}
		out = append(out, SwitchInterface{
			Name:      name,
			IPAddress: ip,
			AdminUp:   adminUp,
			Status:    status,
			Protocol:  proto,
		})
	}
	return out, nil
}

func (c *Client) ShutdownSwitchInterface(ctx DeadlineContext, ifaceName string) error {
	cmd := fmt.Sprintf("configure terminal; interface %s; shutdown; end; write memory", ifaceName)
	_, err := c.RunCiscoSSH(ctx, cmd)
	return err
}

// -----------------------------------------------------------------------------
// Simverse /_admin Control Plane (for tests & repeatable demos)
// -----------------------------------------------------------------------------

type AdminHealth struct {
	Status           string `json:"status"`
	TLD              string `json:"tld"`
	Dialect          string `json:"dialect"`
	SaaSTwinCount    int    `json:"saas_twin_count"`
	DeviceTwinCount  int    `json:"device_twin_count"`
	WireGuardEnabled bool   `json:"wireguard_enabled"`
}

type FaultRule struct {
	Twin        string  `json:"twin"`
	PathPrefix  string  `json:"path_prefix,omitempty"`
	LatencyMS   int     `json:"latency_ms,omitempty"`
	JitterMS    int     `json:"jitter_ms,omitempty"`
	HTTPStatus  int     `json:"http_status,omitempty"`
	HTTPBody    string  `json:"http_body,omitempty"`
	DropPacket  bool    `json:"drop_packet,omitempty"`
	Probability float64 `json:"probability,omitempty"`
}

type AuditResponse struct {
	Count   int `json:"count"`
	Entries []struct {
		ID         string `json:"id"`
		Protocol   string `json:"protocol"`
		Twin       string `json:"twin"`
		Method     string `json:"method"`
		Host       string `json:"host"`
		Path       string `json:"path"`
		StatusCode int    `json:"status_code"`
		DurationMS int64  `json:"duration_ms"`
	} `json:"entries"`
}

func (c *Client) AdminHealth(ctx DeadlineContext) (AdminHealth, error) {
	var out AdminHealth
	err := c.doJSON(ctx, http.MethodGet, c.cfg.AdminBaseURL+"/_admin/health", nil, nil, &out)
	return out, err
}

type SnapshotInfo struct {
	Name        string `json:"name"`
	RecordCount int    `json:"record_count"`
	CreatedAt   string `json:"created_at"`
}

func (c *Client) AdminListSnapshots(ctx DeadlineContext) ([]SnapshotInfo, error) {
	var raw json.RawMessage
	if err := c.doJSON(ctx, http.MethodGet, c.cfg.AdminBaseURL+"/_admin/snapshot", nil, nil, &raw); err != nil {
		return nil, err
	}
	var wrapped struct {
		Snapshots []SnapshotInfo `json:"snapshots"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Snapshots != nil {
		return wrapped.Snapshots, nil
	}
	var direct []SnapshotInfo
	if err := json.Unmarshal(raw, &direct); err == nil {
		return direct, nil
	}
	return []SnapshotInfo{}, nil
}

func (c *Client) AdminSnapshot(ctx DeadlineContext, name string) error {
	return c.doJSON(ctx, http.MethodPost, c.cfg.AdminBaseURL+"/_admin/snapshot", map[string]string{"name": name}, nil, nil)
}

func (c *Client) AdminRollback(ctx DeadlineContext, name string) error {
	return c.doJSON(ctx, http.MethodPost, c.cfg.AdminBaseURL+"/_admin/rollback", map[string]string{"name": name}, nil, nil)
}

func (c *Client) AdminAddFault(ctx DeadlineContext, rule FaultRule) error {
	return c.doJSON(ctx, http.MethodPost, c.cfg.AdminBaseURL+"/_admin/faults", rule, nil, nil)
}

func (c *Client) AdminClearFaults(ctx DeadlineContext) error {
	return c.doJSON(ctx, http.MethodDelete, c.cfg.AdminBaseURL+"/_admin/faults", nil, nil, nil)
}

func (c *Client) AdminDeleteFault(ctx DeadlineContext, twin string) error {
	u := c.cfg.AdminBaseURL + "/_admin/faults?twin=" + url.QueryEscape(strings.TrimSpace(twin))
	return c.doJSON(ctx, http.MethodDelete, u, nil, nil, nil)
}

func (c *Client) AdminListFaults(ctx DeadlineContext) ([]FaultRule, error) {
	var raw json.RawMessage
	if err := c.doJSON(ctx, http.MethodGet, c.cfg.AdminBaseURL+"/_admin/faults", nil, nil, &raw); err != nil {
		return nil, err
	}
	var direct []FaultRule
	if err := json.Unmarshal(raw, &direct); err == nil {
		return direct, nil
	}
	var wrapped struct {
		Faults []FaultRule `json:"faults"`
		Rules  []FaultRule `json:"rules"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil {
		if len(wrapped.Faults) > 0 {
			return wrapped.Faults, nil
		}
		return wrapped.Rules, nil
	}
	return []FaultRule{}, nil
}

func (c *Client) AdminClearAudit(ctx DeadlineContext) error {
	return c.doJSON(ctx, http.MethodDelete, c.cfg.AdminBaseURL+"/_admin/audit", nil, nil, nil)
}

func (c *Client) AdminQueryAudit(ctx DeadlineContext, params url.Values) (AuditResponse, error) {
	u := c.cfg.AdminBaseURL + "/_admin/audit"
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	var out AuditResponse
	err := c.doJSON(ctx, http.MethodGet, u, nil, nil, &out)
	return out, err
}
