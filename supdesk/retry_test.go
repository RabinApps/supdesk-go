package supdesk

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func apiErr(status int, code ErrorCode) error {
	return createAPIError(status, string(code), "", nil, nil)
}

func TestShouldRetry(t *testing.T) {
	connErr := &ConnectionError{Err: errors.New("refused")}
	timeoutErr := &TimeoutError{Err: errors.New("deadline")}

	tests := []struct {
		name               string
		err                error
		method             string
		attempt            int
		maxRetries         int
		retryUnsafeMethods bool
		want               bool
	}{
		// Attempt budget.
		{"attempt equals max", connErr, http.MethodGet, 2, 2, false, false},
		{"attempt below max", connErr, http.MethodGet, 1, 2, false, true},

		// Quota vs throttle — both HTTP 429, dispatch on code.
		{"limit_reached never retried", apiErr(429, CodeLimitReached), http.MethodGet, 0, 2, false, false},
		{"rate_limited retried for any method", apiErr(429, CodeRateLimited), http.MethodPost, 0, 2, false, true},
		{"rate_limited retried for GET", apiErr(429, CodeRateLimited), http.MethodGet, 0, 2, false, true},

		// Status dispatch.
		{"500 safe method", apiErr(500, CodeInternalError), http.MethodGet, 0, 2, false, true},
		{"500 POST not retried by default", apiErr(500, CodeInternalError), http.MethodPost, 0, 2, false, false},
		{"500 POST retried when opted in", apiErr(500, CodeInternalError), http.MethodPost, 0, 2, true, true},
		{"408 safe method", apiErr(408, ""), http.MethodGet, 0, 2, false, true},
		{"408 POST not retried by default", apiErr(408, ""), http.MethodPost, 0, 2, false, false},
		{"400 never retried", apiErr(400, CodeInvalidRequest), http.MethodGet, 0, 2, false, false},
		{"404 never retried", apiErr(404, CodeNotFound), http.MethodGet, 0, 2, false, false},
		{"401 never retried", apiErr(401, CodeUnauthorized), http.MethodGet, 0, 2, false, false},

		// Network errors.
		{"connection error safe method", connErr, http.MethodGet, 0, 2, false, true},
		{"connection error POST not retried by default", connErr, http.MethodPost, 0, 2, false, false},
		{"connection error POST retried when opted in", connErr, http.MethodPost, 0, 2, true, true},

		// Timeouts are surfaced, never retried.
		{"timeout never retried", timeoutErr, http.MethodGet, 0, 2, false, false},

		// Anything else.
		{"unknown error never retried", errors.New("boom"), http.MethodGet, 0, 2, false, false},
		{"nil error never retried", nil, http.MethodGet, 0, 2, false, false},
		{"empty method treated as safe", connErr, "", 0, 2, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shouldRetry(tt.err, tt.method, tt.attempt, tt.maxRetries, tt.retryUnsafeMethods)
			if got != tt.want {
				t.Errorf("shouldRetry() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultSleep(t *testing.T) {
	start := time.Now()
	if err := defaultSleep(context.Background(), 10*time.Millisecond); err != nil {
		t.Fatalf("defaultSleep: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 10*time.Millisecond {
		t.Errorf("slept only %v", elapsed)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := defaultSleep(ctx, time.Minute); !errors.Is(err, context.Canceled) {
		t.Errorf("defaultSleep with canceled ctx = %v, want context.Canceled", err)
	}

	if err := defaultSleep(context.Background(), 0); err != nil {
		t.Errorf("defaultSleep(0) = %v, want nil", err)
	}
}
