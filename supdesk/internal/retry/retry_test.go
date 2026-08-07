package retry

import (
	"testing"
	"time"
)

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		header string
		want   time.Duration
		wantOK bool
	}{
		{"empty", "", 0, false},
		{"whitespace", "   ", 0, false},
		{"seconds", "120", 120 * time.Second, true},
		{"fractional seconds", "0.5", 500 * time.Millisecond, true},
		{"negative seconds clamped to zero", "-3", 0, true},
		{"HTTP date in future", "Thu, 01 Jan 2026 00:03:00 GMT", 3 * time.Minute, true},
		{"HTTP date in past clamped to zero", "Thu, 01 Jan 2015 00:00:00 GMT", 0, true},
		{"garbage", "soon", 0, false},
		{"scientific notation", "1e3", time.Second * 1000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseRetryAfter(tt.header, now)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("ParseRetryAfter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBackoffDelay(t *testing.T) {
	const ms = time.Millisecond

	tests := []struct {
		name          string
		attempt       int
		retryAfter    time.Duration
		hasRetryAfter bool
		random        float64
		want          time.Duration
	}{
		{"attempt 0 jitter 0.75", 0, 0, false, 0.5, 375 * ms},
		{"attempt 1 jitter 0.75", 1, 0, false, 0.5, 750 * ms},
		{"attempt 2 jitter 0.75", 2, 0, false, 0.5, 1500 * ms},
		{"attempt 0 jitter 1.0", 0, 0, false, 1, 500 * ms},
		{"attempt 4 jitter 1.0", 4, 0, false, 1, 8000 * ms},
		{"attempt 10 clamped", 10, 0, false, 1, 8000 * ms},
		{"attempt 0 jitter 0.5", 0, 0, false, 0, 250 * ms},
		{"retry after wins", 3, 3 * time.Second, true, 1, 3 * time.Second},
		{"retry after clamped to max", 3, 20 * time.Second, true, 1, 8000 * ms},
		{"zero retry after", 3, 0, true, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			random := func() float64 { return tt.random }
			got := BackoffDelay(tt.attempt, tt.retryAfter, tt.hasRetryAfter, random)
			if got != tt.want {
				t.Errorf("BackoffDelay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBackoffDelayNilRandom(t *testing.T) {
	d := BackoffDelay(2, 0, false, nil)
	if d < 250*time.Millisecond || d > 8*time.Second {
		t.Errorf("BackoffDelay(nil random) = %v out of range", d)
	}
}
