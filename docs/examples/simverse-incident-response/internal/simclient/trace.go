package simclient

import (
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	simTraceMu     sync.Mutex
	simTraceSinkMu sync.RWMutex
	simTraceSink   func(TraceEntry)
)

// TraceEntry describes a single wire-level HTTP, PAN-OS XML, or Cisco IOS SSH
// exchange emitted by simclient during WayFoundry tool execution.
type TraceEntry struct {
	Timestamp      string            `json:"timestamp"`
	Kind           string            `json:"kind"` // "http" | "ssh"
	Twin           string            `json:"twin,omitempty"`
	Method         string            `json:"method,omitempty"`
	URL            string            `json:"url,omitempty"`
	Host           string            `json:"host,omitempty"`
	RequestHeaders map[string]string `json:"request_headers,omitempty"`
	RequestBody    string            `json:"request_body,omitempty"`
	StatusCode     int               `json:"status_code,omitempty"`
	ResponseBody   string            `json:"response_body,omitempty"`
	Command        string            `json:"command,omitempty"`
	Output         string            `json:"output,omitempty"`
	DurationMS     int64             `json:"duration_ms"`
	Error          string            `json:"error,omitempty"`
}

// SetTraceSink registers an optional in-process listener for real-time wire traces.
// Pass nil to clear the listener.
func SetTraceSink(fn func(TraceEntry)) {
	simTraceSinkMu.Lock()
	defer simTraceSinkMu.Unlock()
	simTraceSink = fn
}

func traceFilePath() string {
	return strings.TrimSpace(os.Getenv("WAYFOUNDRY_TRACE_FILE"))
}

func (c *Client) emitTrace(entry TraceEntry) {
	if c != nil && c.silentTrace {
		return
	}
	path := traceFilePath()
	simTraceSinkMu.RLock()
	sink := simTraceSink
	simTraceSinkMu.RUnlock()
	if path == "" && sink == nil {
		return
	}
	entry.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	if sink != nil {
		sink(entry)
	}
	if path != "" {
		b, err := json.Marshal(entry)
		if err != nil {
			return
		}
		b = append(b, '\n')
		simTraceMu.Lock()
		defer simTraceMu.Unlock()
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return
		}
		defer f.Close()
		_, _ = f.Write(b)
	}
}

func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()
	if q.Has("key") {
		q.Set("key", "***")
		u.RawQuery = q.Encode()
	}
	// Decode readable XML/path query for trace display while keeping key masked.
	if decoded, err := url.QueryUnescape(u.RawQuery); err == nil && decoded != "" {
		return u.Scheme + "://" + u.Host + u.Path + "?" + decoded
	}
	return u.String()
}

func inferTwin(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "http"
	}
	h := strings.ToLower(u.Hostname())
	switch {
	case strings.Contains(h, "github"):
		return "github"
	case strings.Contains(h, "jira"):
		return "jira"
	case strings.Contains(h, "slack"):
		return "slack"
	case strings.Contains(h, "fw01") || strings.Contains(h, "10.10.0.1"):
		return "fw01"
	case strings.Contains(u.Path, "/_admin"):
		return "simverse-admin"
	default:
		return h
	}
}
