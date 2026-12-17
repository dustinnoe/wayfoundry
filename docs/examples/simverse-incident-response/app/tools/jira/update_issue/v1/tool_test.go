package updateissue

import (
	"testing"

	"example.com/simverse-incident-response/internal/simclient"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func TestMapJira429Retryable(t *testing.T) {
	out := mapJiraErr(&simclient.HTTPError{StatusCode: 429, Body: "rate limited", IsFault: true})
	if out.Status() != tool.StatusFailed || out.Err() == nil {
		t.Fatalf("expected failed outcome for HTTP 429, got status=%s err=%v", out.Status(), out.Err())
	}
}
