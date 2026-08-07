// Package retry implements the backoff math behind the SDK's retry loop. The
// retry *policy* (which methods are replayed, how quota errors are exempted)
// lives in the parent package, where it can see the public error types.
package retry

import (
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// BaseRetryDelay is the delay for the first retry attempt.
	BaseRetryDelay = 500 * time.Millisecond
	// MaxRetryDelay clamps every computed delay.
	MaxRetryDelay = 8 * time.Second
)

// ParseRetryAfter parses a Retry-After header, which may be either a delay in
// seconds or an HTTP-date. SupDesk does not document sending one, but
// honouring it costs nothing and behaves correctly behind a proxy or CDN that
// does. Returns (0, false) for anything unparseable or nonsensical.
func ParseRetryAfter(header string, now time.Time) (time.Duration, bool) {
	trimmed := strings.TrimSpace(header)
	if trimmed == "" {
		return 0, false
	}

	if secs, err := strconv.ParseFloat(trimmed, 64); err == nil {
		if secs < 0 {
			return 0, true
		}
		return time.Duration(secs * float64(time.Second)), true
	}

	if t, err := http.ParseTime(trimmed); err == nil {
		d := t.Sub(now)
		if d < 0 {
			return 0, true
		}
		return d, true
	}

	return 0, false
}

// BackoffDelay computes exponential backoff with full jitter, clamped to
// MaxRetryDelay. Jitter spreads retries out so a fleet of workers
// rate-limited at the same instant does not stampede the API in lockstep when
// the window opens. A server-supplied Retry-After wins over the computed
// delay. random is injected so tests can be deterministic.
func BackoffDelay(attempt int, retryAfter time.Duration, hasRetryAfter bool, random func() float64) time.Duration {
	if random == nil {
		random = func() float64 { return rand.Float64() }
	}

	if hasRetryAfter {
		if retryAfter > MaxRetryDelay {
			return MaxRetryDelay
		}
		return retryAfter
	}

	expoMS := float64(BaseRetryDelay/time.Millisecond) * math.Pow(2, float64(attempt))
	ms := expoMS
	if ms > float64(MaxRetryDelay/time.Millisecond) {
		ms = float64(MaxRetryDelay / time.Millisecond)
	}

	jitter := 0.5 + random()/2
	return time.Duration(math.Round(ms*jitter)) * time.Millisecond
}
