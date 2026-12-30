package supdesk

import (
	"errors"
	"net/http"
)

const (
	// DefaultMaxRetries is the number of retries after the first attempt
	// (so 2 means 3 attempts total).
	DefaultMaxRetries = 2
)

// HTTP methods safe to replay without risking a duplicate write.
var safeMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodHead:    true,
	http.MethodDelete:  true,
	http.MethodPatch:   true,
	http.MethodPut:     true,
	http.MethodOptions: true,
}

// shouldRetry decides whether a failed attempt is worth repeating.
//
// Two rules carry most of the weight:
//
//  1. A 429 limit_reached is never retried. It means the monthly submission
//     quota is gone, which no amount of backoff will fix.
//  2. A failed POST is not replayed on a network error or 5xx unless the
//     caller opts in or the request carries an idempotency key. Both
//     POST /submissions and POST /feedback are metered against that monthly
//     quota — a request that failed after the server accepted it would be
//     double-charged and would file the end user's ticket twice. A 429
//     rate_limited is different: the server is explicitly saying it did not
//     process the request, so replaying it is safe for any method.
func shouldRetry(err error, method string, attempt, maxRetries int, retryUnsafeMethods bool) bool {
	if attempt >= maxRetries {
		return false
	}

	methodIsSafe := safeMethods[method] || retryUnsafeMethods
	if method == "" {
		methodIsSafe = true
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if apiErr.Code == CodeLimitReached {
			return false
		}
		if apiErr.Status == http.StatusTooManyRequests {
			return true
		}
		if apiErr.Status == http.StatusRequestTimeout {
			return methodIsSafe
		}
		if apiErr.Status >= 500 {
			return methodIsSafe
		}
		return false
	}

	var connErr *ConnectionError
	if errors.As(err, &connErr) {
		return methodIsSafe
	}

	// Timeouts are surfaced, not retried.
	return false
}
