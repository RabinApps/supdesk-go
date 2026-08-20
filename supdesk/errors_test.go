package supdesk

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestCreateAPIErrorMessageFallback(t *testing.T) {
	err := createAPIError(404, "not_found", "", nil, nil)
	if err.Message != "SupDesk API request failed with status 404." {
		t.Errorf("Message = %q", err.Message)
	}
}

func TestCreateAPIErrorRequestID(t *testing.T) {
	h := http.Header{}
	h.Set("x-request-id", "req-123")
	err := createAPIError(500, "internal_error", "boom", h, nil)
	if err.RequestID != "req-123" {
		t.Errorf("RequestID = %q, want req-123", err.RequestID)
	}

	h = http.Header{}
	h.Set("x-supdesk-request-id", "req-456")
	err = createAPIError(500, "internal_error", "boom", h, nil)
	if err.RequestID != "req-456" {
		t.Errorf("RequestID = %q, want req-456", err.RequestID)
	}
}

func TestAPIErrorErrorString(t *testing.T) {
	withCode := createAPIError(429, "rate_limited", "slow down", nil, nil)
	if !strings.Contains(withCode.Error(), "rate_limited") {
		t.Errorf("Error() = %q, want it to mention the code", withCode.Error())
	}

	noCode := createAPIError(502, "", "proxy blew up", nil, nil)
	if !strings.Contains(noCode.Error(), "502") {
		t.Errorf("Error() = %q, want it to mention the status", noCode.Error())
	}
}

func TestAsAPIError(t *testing.T) {
	apiErr := createAPIError(403, "proxy_error", "no", nil, nil)
	if got, ok := AsAPIError(apiErr); !ok || got != apiErr {
		t.Errorf("AsAPIError = (%v, %v)", got, ok)
	}

	wrapped := fmt.Errorf("wrap: %w", apiErr)
	if got, ok := AsAPIError(wrapped); !ok || got != apiErr {
		t.Errorf("AsAPIError(wrapped) = (%v, %v)", got, ok)
	}

	if _, ok := AsAPIError(errors.New("plain")); ok {
		t.Error("AsAPIError(plain error) should be false")
	}
	if _, ok := AsAPIError(nil); ok {
		t.Error("AsAPIError(nil) should be false")
	}
}

func TestIsCode(t *testing.T) {
	if !IsCode(apiErr(429, CodeRateLimited), CodeRateLimited) {
		t.Error("IsCode should match rate_limited")
	}
	if IsCode(apiErr(429, CodeRateLimited), CodeLimitReached) {
		t.Error("IsCode should not conflate the two 429 codes")
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"connection", &ConnectionError{Err: errors.New("x")}, true},
		{"rate_limited", apiErr(429, CodeRateLimited), true},
		{"limit_reached not retryable", apiErr(429, CodeLimitReached), false},
		{"500", apiErr(500, CodeInternalError), true},
		{"408", apiErr(408, ""), true},
		{"400", apiErr(400, CodeInvalidRequest), false},
		{"plain error", errors.New("x"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRetryable(tt.err); got != tt.want {
				t.Errorf("IsRetryable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTransportErrors(t *testing.T) {
	cause := errors.New("dial tcp: connection refused")
	conn := &ConnectionError{Err: cause}
	if conn.Unwrap() != cause {
		t.Error("ConnectionError.Unwrap should return the cause")
	}
	if !errors.Is(conn, cause) {
		t.Error("errors.Is(ConnectionError) should reach the cause")
	}

	to := &TimeoutError{Err: cause}
	if to.Unwrap() != cause {
		t.Error("TimeoutError.Unwrap should return the cause")
	}
	if !strings.Contains(to.Error(), "timed out") {
		t.Errorf("TimeoutError.Error() = %q", to.Error())
	}
}

func TestRequestTooLargeError(t *testing.T) {
	err := &RequestTooLargeError{Size: 2 << 20, Limit: MaxRequestBody}
	want := fmt.Sprintf("supdesk: request body is %d bytes, which exceeds the %d byte API limit", 2<<20, MaxRequestBody)
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}

func TestSentinels(t *testing.T) {
	if errors.Is(fmt.Errorf("wrap: %w", ErrConfiguration), ErrConfiguration) == false {
		t.Error("ErrConfiguration should be errors.Is-matchable")
	}
	if errors.Is(fmt.Errorf("wrap: %w", ErrNoNextPage), ErrNoNextPage) == false {
		t.Error("ErrNoNextPage should be errors.Is-matchable")
	}
}
