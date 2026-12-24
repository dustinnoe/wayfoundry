package providerhttp

import (
	"net/http"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
)

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	if d := ParseRetryAfter("5", now); d != 5*time.Second {
		t.Fatalf("expected 5s, got %v", d)
	}
	if d := ParseRetryAfter("  120 ", now); d != 120*time.Second {
		t.Fatalf("expected 120s, got %v", d)
	}
	if d := ParseRetryAfter("0", now); d != 0 {
		t.Fatalf("expected 0 for 0s, got %v", d)
	}
	if d := ParseRetryAfter("-10", now); d != 0 {
		t.Fatalf("expected 0 for negative, got %v", d)
	}
	if d := ParseRetryAfter("9999999999", now); d != MaxParsedRetryAfter {
		t.Fatalf("expected capped %v, got %v", MaxParsedRetryAfter, d)
	}

	futureDate := now.Add(45 * time.Second).Format(http.TimeFormat)
	if d := ParseRetryAfter(futureDate, now); d != 45*time.Second {
		t.Fatalf("expected 45s from HTTP-date, got %v", d)
	}
	pastDate := now.Add(-10 * time.Second).Format(http.TimeFormat)
	if d := ParseRetryAfter(pastDate, now); d != 0 {
		t.Fatalf("expected 0 from past HTTP-date, got %v", d)
	}
	if d := ParseRetryAfter("not-a-date", now); d != 0 {
		t.Fatalf("expected 0 for invalid header, got %v", d)
	}
}

func TestParseRetryAfterHeaders(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	h1 := http.Header{}
	h1.Set("Retry-After", "3")
	h1.Set("retry-after-ms", "9000")
	if d := ParseRetryAfterHeaders(h1, now); d != 3*time.Second {
		t.Fatalf("expected Retry-After to take precedence (3s), got %v", d)
	}

	h2 := http.Header{}
	h2.Set("retry-after-ms", "1500")
	if d := ParseRetryAfterHeaders(h2, now); d != 1500*time.Millisecond {
		t.Fatalf("expected 1500ms from retry-after-ms fallback, got %v", d)
	}
}

func TestMapHTTPStatusErrorWithHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("Retry-After", "7")

	perr429 := MapHTTPStatusErrorWithHeaders("openai", http.StatusTooManyRequests, h, "slow down", "req-1", "")
	if perr429.Kind != model.ErrRateLimited || !perr429.Retryable || perr429.RetryAfter != 7*time.Second {
		t.Fatalf("unexpected 429 error: %+v", perr429)
	}

	perr503 := MapHTTPStatusErrorWithHeaders("openai", http.StatusServiceUnavailable, h, "unavailable", "req-2", "")
	if perr503.Kind != model.ErrUnavailable || !perr503.Retryable || perr503.RetryAfter != 7*time.Second {
		t.Fatalf("unexpected 503 error: %+v", perr503)
	}

	perr401 := MapHTTPStatusErrorWithHeaders("openai", http.StatusUnauthorized, h, "bad key", "req-3", "")
	if perr401.Kind != model.ErrRefused || perr401.Retryable || perr401.RetryAfter != 0 {
		t.Fatalf("expected non-retryable 401 with zero RetryAfter, got %+v", perr401)
	}
}
