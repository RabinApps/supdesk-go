package supdesk

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestNewRequiresAPIKey(t *testing.T) {
	_, err := New("")
	if !errors.Is(err, ErrConfiguration) {
		t.Fatalf("err = %v, want ErrConfiguration", err)
	}
}

func TestNewDefaults(t *testing.T) {
	c, err := New("sd_live_test")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.baseURL != DefaultBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, DefaultBaseURL)
	}
	if c.timeout != DefaultTimeout {
		t.Errorf("timeout = %v, want %v", c.timeout, DefaultTimeout)
	}
	if c.maxRetries != DefaultMaxRetries {
		t.Errorf("maxRetries = %d, want %d", c.maxRetries, DefaultMaxRetries)
	}
	if c.retryUnsafeMethods {
		t.Error("retryUnsafeMethods = true, want false")
	}
	if c.userAgent != "supdesk-go/"+Version {
		t.Errorf("userAgent = %q, want supdesk-go/%s", c.userAgent, Version)
	}
	if c.httpClient == nil {
		t.Error("httpClient is nil")
	}
	for name, res := range map[string]any{
		"Submissions":       c.Submissions,
		"Feedback":          c.Feedback,
		"Changelog":         c.Changelog,
		"Messages":          c.Messages,
		"Waitlist":          c.Waitlist,
		"Beta":              c.Beta,
		"Articles":          c.Articles,
		"ArticleCategories": c.ArticleCategories,
	} {
		if res == nil {
			t.Errorf("%s resource is nil", name)
		}
	}
}

func TestNewAppliesOptions(t *testing.T) {
	hc := &http.Client{Timeout: time.Second}
	h := http.Header{"X-Env": {"prod"}}
	c, err := New("sd_live_test",
		WithBaseURL("https://example.com"),
		WithHTTPClient(hc),
		WithTimeout(30*time.Second),
		WithMaxRetries(5),
		WithRetryUnsafeMethods(),
		WithDefaultHeaders(h),
		WithUserAgent("my-app/1.0"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.baseURL != "https://example.com" {
		t.Errorf("baseURL = %q", c.baseURL)
	}
	if c.httpClient != hc {
		t.Error("httpClient not injected")
	}
	if c.timeout != 30*time.Second {
		t.Errorf("timeout = %v", c.timeout)
	}
	if c.maxRetries != 5 {
		t.Errorf("maxRetries = %d", c.maxRetries)
	}
	if !c.retryUnsafeMethods {
		t.Error("retryUnsafeMethods = false")
	}
	if got := c.defaultHeaders.Get("X-Env"); got != "prod" {
		t.Errorf("X-Env = %q", got)
	}
	if c.userAgent != "my-app/1.0" {
		t.Errorf("userAgent = %q", c.userAgent)
	}
}

func TestNewIgnoresNilOptions(t *testing.T) {
	var opt Option = nil
	if _, err := New("sd_live_test", opt, WithMaxRetries(1)); err != nil {
		t.Fatalf("New: %v", err)
	}
}

func TestCallOptions(t *testing.T) {
	c, err := New("sd_live_test")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	co := c.callOptions(
		WithRequestTimeout(5*time.Second),
		WithRequestHeaders(http.Header{"X-Id": {"a"}}),
		WithRequestHeaders(http.Header{"X-Id": {"b"}}),
		nil,
	)
	if co.Timeout != 5*time.Second {
		t.Errorf("Timeout = %v", co.Timeout)
	}
	if got := co.Headers.Values("X-Id"); len(got) != 2 {
		t.Errorf("X-Id values = %v, want 2", got)
	}
}

func TestWithDefaultHeadersClones(t *testing.T) {
	src := http.Header{"X-Env": {"prod"}}
	c, err := New("sd_live_test", WithDefaultHeaders(src))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	src.Set("X-Env", "mutated")
	if got := c.defaultHeaders.Get("X-Env"); got != "prod" {
		t.Errorf("X-Env = %q, want prod (clone)", got)
	}
}

func TestResourceCreateWithCallOptions(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodPost, path: "/submissions", status: 200, body: data(submissionJSON),
	})
	ctx := context.Background()
	_, err := f.client.Submissions.Create(ctx, SubmissionsCreateParams{
		Type: SubmissionTypeBug, Title: "T", Email: "u@e.com",
	}, WithRequestHeaders(http.Header{"Idempotency-Key": {"abc"}}))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	req := f.lastRequest()
	if got := req.Header.Get("Idempotency-Key"); got != "abc" {
		t.Errorf("Idempotency-Key = %q, want abc", got)
	}
}
