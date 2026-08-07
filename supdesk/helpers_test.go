package supdesk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"
	"time"
)

// capturedRequest is a snapshot of a request received by the fixture server.
type capturedRequest struct {
	Method string
	Path   string
	Query  string
	Body   string
	Header http.Header
}

// fixtureRoute is one route the fixture server answers.
type fixtureRoute struct {
	method  string
	path    string
	status  int
	body    string
	handler func(w http.ResponseWriter, r *http.Request)
}

// apiFixture is an httptest server plus a Client pointed at it.
type apiFixture struct {
	t      *testing.T
	server *httptest.Server
	client *Client
	mu     sync.Mutex
	reqs   []capturedRequest
}

func newFixture(t *testing.T, routes ...fixtureRoute) *apiFixture {
	t.Helper()
	f := &apiFixture{t: t}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.reqs = append(f.reqs, capturedRequest{
			Method: r.Method,
			Path:   r.URL.EscapedPath(),
			Query:  r.URL.RawQuery,
			Body:   string(body),
			Header: r.Header.Clone(),
		})
		f.mu.Unlock()

		for _, rt := range routes {
			if rt.method == r.Method && rt.path == r.URL.EscapedPath() {
				if rt.handler != nil {
					rt.handler(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(rt.status)
				if rt.body != "" {
					_, _ = io.WriteString(w, rt.body)
				}
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(f.server.Close)

	c, err := New("sd_live_test", WithBaseURL(f.server.URL))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	f.client = c
	return f
}

func (f *apiFixture) lastRequest() capturedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reqs[len(f.reqs)-1]
}

func (f *apiFixture) requestCount(method, path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, r := range f.reqs {
		if r.Method == method && r.Path == path {
			n++
		}
	}
	return n
}

// assertLast asserts the most recent request's method, path, query and (when
// non-empty) JSON body.
func (f *apiFixture) assertLast(t *testing.T, method, path string, query url.Values, bodyJSON string) {
	t.Helper()
	got := f.lastRequest()
	if got.Method != method {
		t.Errorf("method = %q, want %q", got.Method, method)
	}
	if got.Path != path {
		t.Errorf("path = %q, want %q", got.Path, path)
	}
	wantQuery := ""
	if len(query) > 0 {
		wantQuery = query.Encode()
	}
	if got.Query != wantQuery {
		t.Errorf("query = %q, want %q", got.Query, wantQuery)
	}
	if bodyJSON != "" {
		var want any
		var gotBody any
		if err := json.Unmarshal([]byte(bodyJSON), &want); err != nil {
			t.Fatalf("bad want JSON %q: %v", bodyJSON, err)
		}
		if err := json.Unmarshal([]byte(got.Body), &gotBody); err != nil {
			t.Fatalf("bad got JSON %q: %v", got.Body, err)
		}
		if !reflect.DeepEqual(want, gotBody) {
			t.Errorf("body = %s, want %s", got.Body, bodyJSON)
		}
	} else if got.Body != "" {
		t.Errorf("unexpected request body %q", got.Body)
	}
}

// recordingSleep returns a sleep function that records the delays it was
// asked to wait instead of sleeping.
func recordingSleep() (func(ctx context.Context, d time.Duration) error, *[]time.Duration) {
	var delays []time.Duration
	return func(_ context.Context, d time.Duration) error {
		delays = append(delays, d)
		return nil
	}, &delays
}

// injectDeterministicRetry sets client.random so jitter always lands at the
// full computed delay (random() == 1 → jitter 1.0).
func injectDeterministicRetry(c *Client) {
	c.random = func() float64 { return 1 }
}
