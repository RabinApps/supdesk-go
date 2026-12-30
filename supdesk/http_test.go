package supdesk

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestClientDoUnwrapsData(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions/s1", status: 200,
		body: `{"data":{"id":"s1","type":"bug","title":"T","body":"B","status":"open","created_at":"2026-01-01T00:00:00Z"}}`,
	})

	sub, err := f.client.Submissions.Get(context.Background(), "s1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if sub == nil || sub.ID != "s1" || sub.Title != "T" {
		t.Errorf("sub = %+v", sub)
	}
	f.assertLast(t, http.MethodGet, "/submissions/s1", nil, "")
}

func TestClientHeaders(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/articles/search", status: 200,
		body: `{"data":[]}`,
	})
	f.client.defaultHeaders = http.Header{"X-Trace": {"t1"}}

	_, err := f.client.Articles.Search(context.Background(), ArticleSearchParams{Q: "hello"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	got := f.lastRequest()
	if got.Header.Get("authorization") != "Bearer sd_live_test" {
		t.Errorf("authorization = %q", got.Header.Get("authorization"))
	}
	if got.Header.Get("accept") != "application/json" {
		t.Errorf("accept = %q", got.Header.Get("accept"))
	}
	if got.Header.Get("user-agent") != "supdesk-go/"+Version {
		t.Errorf("user-agent = %q", got.Header.Get("user-agent"))
	}
	if got.Header.Get("X-Trace") != "t1" {
		t.Errorf("default header missing: %q", got.Header.Get("X-Trace"))
	}
}

func TestClientQuerySerialization(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions", status: 200,
		body: `{"data":[],"pagination":{"limit":25,"offset":0,"has_more":false}}`,
	})

	status := PostStatusOpen
	_, err := f.client.Submissions.List(context.Background(), SubmissionsListParams{Status: &status})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	wantQuery := url.Values{"status": {"open"}}
	f.assertLast(t, http.MethodGet, "/submissions", wantQuery, "")
}

func TestClientBodyAndContentType(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodPost, path: "/submissions", status: 200,
		body: `{"data":{"id":"s1","type":"bug","title":"T","body":"B","status":"open","created_at":"2026-01-01T00:00:00Z"}}`,
	})

	_, err := f.client.Submissions.Create(context.Background(), SubmissionsCreateParams{
		Type: SubmissionTypeBug, Title: "T", Email: "u@example.com", Body: "B",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	wantBody := `{"type":"bug","title":"T","email":"u@example.com","body":"B"}`
	f.assertLast(t, http.MethodPost, "/submissions", nil, wantBody)

	got := f.lastRequest()
	if got.Header.Get("content-type") != "application/json" {
		t.Errorf("content-type = %q", got.Header.Get("content-type"))
	}
}

func TestClientEmptyResponse(t *testing.T) {
	f := newFixture(t, fixtureRoute{method: http.MethodDelete, path: "/changelog/c1", status: 204})
	if err := f.client.Changelog.Delete(context.Background(), "c1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/changelog/c1", nil, "")
}

func TestClientEmptySuccessBody(t *testing.T) {
	// A 200 with an empty body is treated as no content, not a parse error.
	f := newFixture(t, fixtureRoute{method: http.MethodGet, path: "/changelog/c1", status: 200})
	_, err := f.client.Changelog.Get(context.Background(), "c1", ChangelogGetParams{})
	if err != nil {
		t.Fatalf("Get with empty body: %v", err)
	}
}

func TestClientAPIErrorEnvelope(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions/s1", status: 429,
		body: `{"error":{"code":"rate_limited","message":"slow down"}}`,
	})
	f.client.maxRetries = 0

	_, err := f.client.Submissions.Get(context.Background(), "s1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T, want *APIError", err)
	}
	if apiErr.Status != 429 || apiErr.Code != CodeRateLimited || apiErr.Message != "slow down" {
		t.Errorf("apiErr = %+v", apiErr)
	}
}

func TestClientNonJSONErrorBody(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/articles/a1", status: 502,
		body: "<html>Bad Gateway</html>",
	})
	f.client.maxRetries = 0

	_, err := f.client.Articles.Get(context.Background(), "a1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T, want *APIError", err)
	}
	if apiErr.Status != 502 || apiErr.Code != "" {
		t.Errorf("apiErr = %+v", apiErr)
	}
	if !strings.Contains(string(apiErr.Body), "Bad Gateway") {
		t.Errorf("Body = %q", apiErr.Body)
	}
	if !strings.Contains(apiErr.Message, "502") {
		t.Errorf("Message = %q, want status fallback", apiErr.Message)
	}
}

func TestClientOKButNonJSONBody(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/articles/a1", status: 200,
		body: "not json at all",
	})

	_, err := f.client.Articles.Get(context.Background(), "a1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T, want *APIError", err)
	}
	if apiErr.Status != 200 || apiErr.Code != CodeInternalError {
		t.Errorf("apiErr = %+v", apiErr)
	}
}

func TestClientRequestIDHeader(t *testing.T) {
	f := newFixture(t)
	f.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-request-id", "req-42")
		w.WriteHeader(400)
		_, _ = fmt.Fprint(w, `{"error":{"code":"invalid_request","message":"nope"}}`)
	})
	f.client.maxRetries = 0

	_, err := f.client.Submissions.Get(context.Background(), "s1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T", err)
	}
	if apiErr.RequestID != "req-42" {
		t.Errorf("RequestID = %q", apiErr.RequestID)
	}
}

func TestClientTimeout(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions", status: 200,
		body: `{"data":[],"pagination":{"has_more":false}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
		},
	})
	f.client.timeout = 20 * time.Millisecond

	_, err := f.client.Submissions.List(context.Background(), SubmissionsListParams{})
	var timeoutErr *TimeoutError
	if !errors.As(err, &timeoutErr) {
		t.Fatalf("err = %T, want *TimeoutError (%v)", err, err)
	}
}

func TestClientPerCallTimeoutOverride(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions", status: 200,
		body: `{"data":[],"pagination":{"has_more":false}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
		},
	})
	f.client.timeout = 10 * time.Second

	_, err := f.client.Submissions.List(context.Background(), SubmissionsListParams{}, WithRequestTimeout(20*time.Millisecond))
	var timeoutErr *TimeoutError
	if !errors.As(err, &timeoutErr) {
		t.Fatalf("err = %T, want *TimeoutError", err)
	}
}

func TestClientCallerContextCancellationPassesThrough(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions", status: 200,
		body: `{"data":[],"pagination":{"has_more":false}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := f.client.Submissions.List(ctx, SubmissionsListParams{})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}

	// A caller deadline is also passed through untouched, not wrapped.
	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = f.client.Submissions.List(ctx, SubmissionsListParams{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	var timeoutErr *TimeoutError
	if errors.As(err, &timeoutErr) {
		t.Error("caller deadline must not be wrapped in TimeoutError")
	}
}

func TestClientConnectionError(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	baseURL := s.URL
	s.Close()

	c, err := New("sd_live_test", WithBaseURL(baseURL), WithMaxRetries(0))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = c.Submissions.List(context.Background(), SubmissionsListParams{})
	var connErr *ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("err = %T, want *ConnectionError (%v)", err, err)
	}
}

func TestClientRequestTooLarge(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodPost, path: "/submissions", status: 200,
		body: `{"data":{"id":"s1","type":"bug","title":"T","body":"B","status":"open","created_at":"2026-01-01T00:00:00Z"}}`,
	})

	huge := strings.Repeat("x", MaxRequestBody+1024)
	_, err := f.client.Submissions.Create(context.Background(), SubmissionsCreateParams{
		Type: SubmissionTypeBug, Title: "T", Email: "u@e.com", Body: huge,
	})
	var tooLarge *RequestTooLargeError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("err = %T, want *RequestTooLargeError", err)
	}
	if f.requestCount(http.MethodPost, "/submissions") != 0 {
		t.Error("oversized body must never hit the wire")
	}
}

func TestClientRetriesRateLimitedThenSucceeds(t *testing.T) {
	var attempts int
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/articles", status: 200,
		body: `{"data":[],"pagination":{"limit":25,"offset":0,"has_more":false}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			attempts++
			if attempts == 1 {
				w.WriteHeader(429)
				_, _ = fmt.Fprint(w, `{"error":{"code":"rate_limited","message":"slow"}}`)
				return
			}
			_, _ = fmt.Fprint(w, `{"data":[],"pagination":{"limit":25,"offset":0,"has_more":false}}`)
		},
	})
	injectDeterministicRetry(f.client)
	f.client.sleep, _ = recordingSleep()

	_, err := f.client.Articles.List(context.Background(), ArticleListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if attempts != 2 {
		t.Errorf("attempts = %d, want 2", attempts)
	}
}

func TestClientDoesNotRetryLimitReached(t *testing.T) {
	var attempts int
	f := newFixture(t, fixtureRoute{
		method: http.MethodPost, path: "/feedback", status: 200,
		body: `{"data":{"id":"f1","type":"feedback","title":"T","body":"B","status":"open","created_at":"x"}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			attempts++
			w.WriteHeader(429)
			_, _ = fmt.Fprint(w, `{"error":{"code":"limit_reached","message":"quota gone"}}`)
		},
	})

	_, err := f.client.Feedback.Create(context.Background(), FeedbackCreateParams{Title: "T", Email: "u@e.com"})
	if attempts != 1 {
		t.Errorf("attempts = %d, want 1 (limit_reached must not retry)", attempts)
	}
	if !IsCode(err, CodeLimitReached) {
		t.Errorf("err = %v, want limit_reached", err)
	}
}

func TestClientPostNotRetriedOn5xxByDefault(t *testing.T) {
	var attempts int
	f := newFixture(t, fixtureRoute{
		method: http.MethodPost, path: "/feedback", status: 200,
		body: `{"data":{"id":"f1","type":"feedback","title":"T","body":"B","status":"open","created_at":"x"}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			attempts++
			w.WriteHeader(500)
			_, _ = fmt.Fprint(w, `{"error":{"code":"internal_error","message":"boom"}}`)
		},
	})

	_, err := f.client.Feedback.Create(context.Background(), FeedbackCreateParams{Title: "T", Email: "u@e.com"})
	if attempts != 1 {
		t.Errorf("attempts = %d, want 1 (POST must not retry on 5xx)", attempts)
	}
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestClientPostRetriedWhenOptedIn(t *testing.T) {
	var attempts int
	f := newFixture(t, fixtureRoute{
		method: http.MethodPost, path: "/feedback", status: 200,
		body: `{"data":{"id":"f1","type":"feedback","title":"T","body":"B","status":"open","created_at":"x"}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			attempts++
			if attempts == 1 {
				w.WriteHeader(500)
				_, _ = fmt.Fprint(w, `{"error":{"code":"internal_error","message":"boom"}}`)
				return
			}
			_, _ = fmt.Fprint(w, `{"data":{"id":"f1","type":"feedback","title":"T","body":"B","status":"open","created_at":"x"}}`)
		},
	})
	f.client.retryUnsafeMethods = true
	injectDeterministicRetry(f.client)
	f.client.sleep, _ = recordingSleep()

	_, err := f.client.Feedback.Create(context.Background(), FeedbackCreateParams{Title: "T", Email: "u@e.com"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if attempts != 2 {
		t.Errorf("attempts = %d, want 2", attempts)
	}
}

func TestClientBackoffRecordsRetryAfter(t *testing.T) {
	var attempts int
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/changelog", status: 200,
		body: `{"data":[],"pagination":{"limit":25,"offset":0,"has_more":false}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			attempts++
			w.Header().Set("retry-after", "2")
			w.WriteHeader(429)
			_, _ = fmt.Fprint(w, `{"error":{"code":"rate_limited","message":"slow"}}`)
		},
	})
	injectDeterministicRetry(f.client)
	f.client.maxRetries = 1
	var delays *[]time.Duration
	f.client.sleep, delays = recordingSleep()

	_, err := f.client.Changelog.List(context.Background(), ChangelogListParams{})
	if err == nil {
		t.Fatal("expected an error after retries exhausted")
	}
	if len(*delays) != 1 {
		t.Fatalf("delays = %v, want one backoff", *delays)
	}
	if (*delays)[0] != 2*time.Second {
		t.Errorf("delay = %v, want retry-after honored (2s)", (*delays)[0])
	}
}

func TestClientRetryBackoffUsesJitteredExponential(t *testing.T) {
	var attempts int
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/changelog", status: 200,
		body: `{"data":[],"pagination":{"limit":25,"offset":0,"has_more":false}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			attempts++
			w.WriteHeader(500)
			_, _ = fmt.Fprint(w, `{"error":{"code":"internal_error","message":"boom"}}`)
		},
	})
	injectDeterministicRetry(f.client) // jitter 1.0 → 500ms, 1000ms
	var delays *[]time.Duration
	f.client.sleep, delays = recordingSleep()
	f.client.maxRetries = 2

	_, err := f.client.Changelog.List(context.Background(), ChangelogListParams{})
	if err == nil {
		t.Fatal("expected an error after retries exhausted")
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3", attempts)
	}
	want := []time.Duration{500 * time.Millisecond, time.Second}
	if len(*delays) != len(want) {
		t.Fatalf("delays = %v, want %v", *delays, want)
	}
	for i := range want {
		if (*delays)[i] != want[i] {
			t.Errorf("delay[%d] = %v, want %v", i, (*delays)[i], want[i])
		}
	}
}

func TestClientRawDo(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/undocumented", status: 200,
		body: `{"foo":1,"bar":"x"}`,
	})

	var out struct {
		Foo int    `json:"foo"`
		Bar string `json:"bar"`
	}
	if err := f.client.Do(context.Background(), http.MethodGet, "/undocumented", nil, nil, &out); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if out.Foo != 1 || out.Bar != "x" {
		t.Errorf("out = %+v", out)
	}
}

func TestListPageAutoPagination(t *testing.T) {
	var pageCalls int
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/changelog", status: 200,
		body: `{"data":[],"pagination":{"limit":25,"offset":0,"has_more":false}}`,
		handler: func(w http.ResponseWriter, r *http.Request) {
			pageCalls++
			if r.URL.Query().Get("offset") == "" {
				_, _ = fmt.Fprint(w, `{"data":[{"id":"a","title":"A"}],"pagination":{"limit":25,"offset":0,"has_more":true}}`)
				return
			}
			_, _ = fmt.Fprint(w, `{"data":[{"id":"b","title":"B"}],"pagination":{"limit":25,"offset":1,"has_more":false}}`)
		},
	})

	page, err := f.client.Changelog.List(context.Background(), ChangelogListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	items, err := page.ToSlice(context.Background())
	if err != nil {
		t.Fatalf("ToSlice: %v", err)
	}
	if len(items) != 2 || items[0].ID != "a" || items[1].ID != "b" {
		t.Errorf("items = %+v", items)
	}
	if pageCalls != 2 {
		t.Errorf("pageCalls = %d, want 2", pageCalls)
	}
	// The pager carries the returned limit forward along with the new offset.
	if f.lastRequest().Query != "limit=25&offset=1" {
		t.Errorf("second page query = %q, want limit=25&offset=1", f.lastRequest().Query)
	}
}

func TestJoinURL(t *testing.T) {
	tests := []struct{ base, path, want string }{
		{"https://api.supdesk.app/v1", "/submissions", "https://api.supdesk.app/v1/submissions"},
		{"https://api.supdesk.app/v1/", "/submissions", "https://api.supdesk.app/v1/submissions"},
		{"https://api.supdesk.app/v1/", "submissions", "https://api.supdesk.app/v1/submissions"},
	}
	for _, tt := range tests {
		if got := joinURL(tt.base, tt.path); got != tt.want {
			t.Errorf("joinURL(%q, %q) = %q, want %q", tt.base, tt.path, got, tt.want)
		}
	}
}

func TestEncodePathSegment(t *testing.T) {
	if got := encodePathSegment("a/b?c"); got != "a%2Fb%3Fc" {
		t.Errorf("encodePathSegment = %q", got)
	}
	if got := encodePathSegment("hello world"); got != "hello%20world" {
		t.Errorf("encodePathSegment = %q", got)
	}
	if got := encodePathSegment("plain"); got != "plain" {
		t.Errorf("encodePathSegment = %q", got)
	}
}

func TestExtractErrorEnvelope(t *testing.T) {
	code, message := extractErrorEnvelope([]byte(`{"error":{"code":"proxy_error","message":"nope"}}`))
	if code != "proxy_error" || message != "nope" {
		t.Errorf("extract = (%q, %q)", code, message)
	}

	code, message = extractErrorEnvelope([]byte("not json"))
	if code != "" || message != "" {
		t.Errorf("extract(non-json) = (%q, %q)", code, message)
	}

	code, message = extractErrorEnvelope([]byte(`{"error":{"code":"missing"}}`))
	if code != "missing" || message != "" {
		t.Errorf("extract(no message) = (%q, %q)", code, message)
	}
}

func TestClientPerCallHeaders(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions/s1", status: 200,
		body: `{"data":{"id":"s1","type":"bug","title":"T","body":"B","status":"open","created_at":"x"}}`,
	})

	_, err := f.client.Submissions.Get(context.Background(), "s1",
		WithRequestHeaders(http.Header{"X-Call": {"yes"}}))
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := f.lastRequest().Header.Get("X-Call"); got != "yes" {
		t.Errorf("per-call header missing: %q", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClientRetryResendsTheBody(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		attempts := 0
		f := newFixture(t, fixtureRoute{method: http.MethodPost, path: "/messages",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				attempts++
				if attempts == 1 {
					w.WriteHeader(status)
					return
				}
				_, _ = w.Write([]byte(`{"data":{"id":"t1"}}`))
			}})
		f.client.sleep, _ = recordingSleep()

		if _, err := f.client.Messages.Create(context.Background(), ThreadCreateParams{Email: "a@b.c"},
			WithIdempotencyKey("job-1")); err != nil {
			t.Fatalf("status %d: Create: %v", status, err)
		}
		if len(f.reqs) != 2 {
			t.Fatalf("status %d: got %d requests, want 2", status, len(f.reqs))
		}
		for i, req := range f.reqs {
			if req.Body != `{"email":"a@b.c"}` {
				t.Errorf("status %d: attempt %d body = %q", status, i, req.Body)
			}
			if got := req.Header.Get("Idempotency-Key"); got != "job-1" {
				t.Errorf("status %d: attempt %d key = %q", status, i, got)
			}
		}
	}
}

func TestClientRetriesConnectionErrors(t *testing.T) {
	tests := []struct {
		name   string
		method string
		opts   []CallOption
		want   int
	}{
		{"GET", http.MethodGet, nil, 3},
		{"POST", http.MethodPost, nil, 1},
		{"POST with a key", http.MethodPost, []CallOption{WithIdempotencyKey("k")}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			c, err := New("k", WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				attempts++
				return nil, errors.New("connection reset")
			})}))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			c.sleep, _ = recordingSleep()

			err = c.Do(context.Background(), tt.method, "/x", nil, nil, nil, tt.opts...)
			var connErr *ConnectionError
			if !errors.As(err, &connErr) {
				t.Errorf("err = %v, want *ConnectionError", err)
			}
			if attempts != tt.want {
				t.Errorf("attempts = %d, want %d", attempts, tt.want)
			}
		})
	}
}

func TestWithIfMatch(t *testing.T) {
	f := newFixture(t, fixtureRoute{method: http.MethodPatch, path: "/messages/t1", status: 412,
		body: `{"error":{"code":"precondition_failed","message":"changed"}}`})

	const updatedAt = "2026-03-01T10:00:00.123456+00:00"
	_, err := f.client.Messages.Update(context.Background(), "t1", ThreadUpdateParams{}, WithIfMatch(updatedAt))
	if !IsCode(err, CodePreconditionFailed) {
		t.Errorf("err = %v, want CodePreconditionFailed", err)
	}
	if got := f.lastRequest().Header.Get("If-Match"); got != updatedAt {
		t.Errorf("If-Match = %q", got)
	}
}

func TestErrorDetails(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodPost, path: "/ok", status: 400,
			body: `{"error":{"code":"invalid_request","message":"x","details":[{"field":"note","message":"required"}]}}`},
		fixtureRoute{method: http.MethodPost, path: "/malformed", status: 400,
			body: `{"error":{"code":"invalid_request","message":"x","details":"nope"}}`},
	)

	apiErr, ok := AsAPIError(f.client.Do(context.Background(), http.MethodPost, "/ok", nil, nil, nil))
	if !ok || len(apiErr.Details) != 1 || apiErr.Details[0] != (ErrorDetail{Field: "note", Message: "required"}) {
		t.Errorf("apiErr = %+v", apiErr)
	}
	apiErr, ok = AsAPIError(f.client.Do(context.Background(), http.MethodPost, "/malformed", nil, nil, nil))
	if !ok || apiErr.Code != CodeInvalidRequest || apiErr.Details != nil {
		t.Errorf("malformed details: apiErr = %+v", apiErr)
	}
}
