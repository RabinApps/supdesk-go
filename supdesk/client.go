package supdesk

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// CallOptions carries per-request overrides for any resource method.
type CallOptions struct {
	// Timeout overrides the client-level timeout for this request. Zero uses
	// the client default.
	Timeout time.Duration
	// Headers adds headers for this request only.
	Headers http.Header
}

// CallOption configures a single request.
type CallOption func(*CallOptions)

// WithRequestTimeout overrides the client-level timeout for one request.
func WithRequestTimeout(d time.Duration) CallOption {
	return func(o *CallOptions) { o.Timeout = d }
}

// WithRequestHeaders adds headers for one request only.
func WithRequestHeaders(h http.Header) CallOption {
	return func(o *CallOptions) {
		if o.Headers == nil {
			o.Headers = http.Header{}
		}
		for k, vv := range h {
			for _, v := range vv {
				o.Headers.Add(k, v)
			}
		}
	}
}

// WithIdempotencyKey sends an Idempotency-Key with one POST request (1-255
// printable ASCII characters, no spaces).
//
// For 24 hours a repeat with the same key returns the original response instead
// of writing again, so the client also retries the call on network errors and
// 5xx responses. Other methods ignore it.
func WithIdempotencyKey(key string) CallOption {
	return setRequestHeader(idempotencyKeyHeader, key)
}

// WithIfMatch makes Messages.Update apply only if the thread has not changed.
// Pass the UpdatedAt you last read; if it is stale nothing is written and the
// call returns an *APIError with CodePreconditionFailed.
func WithIfMatch(updatedAt string) CallOption {
	return setRequestHeader("If-Match", updatedAt)
}

const idempotencyKeyHeader = "Idempotency-Key"

func setRequestHeader(name, value string) CallOption {
	return func(o *CallOptions) {
		if o.Headers == nil {
			o.Headers = http.Header{}
		}
		o.Headers.Set(name, value)
	}
}

// Client is the SupDesk API client.
//
// A SupDesk API key grants project-wide access; keep it on a machine you
// control — a backend, an API route, a Worker, a cron job. Never ship it to a
// browser.
//
// The Client is safe for concurrent use once constructed.
type Client struct {
	apiKey             string
	baseURL            string
	httpClient         *http.Client
	timeout            time.Duration
	maxRetries         int
	retryUnsafeMethods bool
	defaultHeaders     http.Header
	userAgent          string

	// Test seams — overridden by white-box tests for deterministic retries.
	sleep  func(ctx context.Context, d time.Duration) error
	random func() float64

	Submissions       *SubmissionsResource
	Feedback          *FeedbackResource
	Changelog         *ChangelogResource
	Messages          *MessagesResource
	Waitlist          *WaitlistResource
	Beta              *BetaResource
	Articles          *ArticlesResource
	ArticleCategories *ArticleCategoriesResource
	Customers         *CustomersResource
	Events            *EventsResource
}

type options struct {
	baseURL            string
	httpClient         *http.Client
	timeout            time.Duration
	maxRetries         int
	retryUnsafeMethods bool
	defaultHeaders     http.Header
	userAgent          string
}

// Option configures the client at construction time.
type Option func(*options)

// WithBaseURL overrides the default https://api.supdesk.app/v1.
func WithBaseURL(u string) Option {
	return func(o *options) { o.baseURL = u }
}

// WithHTTPClient injects a custom *http.Client — the seam for tests and for
// custom transports or proxies.
func WithHTTPClient(c *http.Client) Option {
	return func(o *options) { o.httpClient = c }
}

// WithTimeout sets the per-request timeout. Zero disables it.
func WithTimeout(d time.Duration) Option {
	return func(o *options) { o.timeout = d }
}

// WithMaxRetries sets the number of retries after the first attempt (default
// 2, so 3 attempts total).
func WithMaxRetries(n int) Option {
	return func(o *options) { o.maxRetries = n }
}

// WithRetryUnsafeMethods opts in to replaying POST requests on network errors
// and 5xx responses.
//
// Off by default: creating a submission or feedback item consumes monthly quota,
// so a replayed POST can duplicate an end user's ticket. Prefer
// WithIdempotencyKey, which makes a single POST safe to replay. A 429 rate_limited is always retried regardless, because the
// server states it did not process the request.
func WithRetryUnsafeMethods() Option {
	return func(o *options) { o.retryUnsafeMethods = true }
}

// WithDefaultHeaders sets headers applied to every request. The authorization
// header cannot be overridden.
func WithDefaultHeaders(h http.Header) Option {
	return func(o *options) {
		o.defaultHeaders = h.Clone()
	}
}

// WithUserAgent overrides the default `supdesk-go/<version>` user agent.
func WithUserAgent(ua string) Option {
	return func(o *options) { o.userAgent = ua }
}

// New constructs a SupDesk API client.
//
//	client, err := supdesk.New("sd_live_…")
//	if err != nil { … }
//
//	for sub, err := range page.All(ctx) { … }
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("%w: a SupDesk API key is required (create one under Workspace Settings → API Keys)", ErrConfiguration)
	}

	o := options{
		baseURL:        DefaultBaseURL,
		timeout:        DefaultTimeout,
		maxRetries:     DefaultMaxRetries,
		defaultHeaders: http.Header{},
		userAgent:      "supdesk-go/" + Version,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	if o.httpClient == nil {
		o.httpClient = &http.Client{}
	}

	c := &Client{
		apiKey:             apiKey,
		baseURL:            o.baseURL,
		httpClient:         o.httpClient,
		timeout:            o.timeout,
		maxRetries:         o.maxRetries,
		retryUnsafeMethods: o.retryUnsafeMethods,
		defaultHeaders:     o.defaultHeaders,
		userAgent:          o.userAgent,
		sleep:              defaultSleep,
		random:             func() float64 { return rand.Float64() },
	}

	c.Submissions = &SubmissionsResource{client: c}
	c.Feedback = &FeedbackResource{client: c}
	c.Changelog = &ChangelogResource{client: c}
	c.Messages = &MessagesResource{client: c}
	c.Waitlist = &WaitlistResource{client: c}
	c.Beta = &BetaResource{
		Programs: &BetaProgramsResource{client: c},
		Testers:  &BetaTestersResource{client: c},
	}
	c.Articles = &ArticlesResource{client: c}
	c.ArticleCategories = &ArticleCategoriesResource{client: c}
	c.Customers = &CustomersResource{client: c}
	c.Events = &EventsResource{client: c}

	return c, nil
}

func (c *Client) callOptions(opts ...CallOption) CallOptions {
	var co CallOptions
	for _, o := range opts {
		if o != nil {
			o(&co)
		}
	}
	return co
}

// defaultSleep sleeps for d, aborting early if ctx is done.
func defaultSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
