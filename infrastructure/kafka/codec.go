package kafka

import (
	"strconv"
	"time"
)

// Header keys used across producers/consumers for retry orchestration and tracing.
const (
	HeaderTraceID       = "trace_id"
	HeaderAttempt       = "attempt"
	HeaderNextRetryAt   = "next_retry_at"  // epoch millis (string)
	HeaderOriginalTopic = "original_topic" // original topic name (string)
	HeaderErrorReason   = "error_reason"   // DLQ reason (string)
)

// EnsureHeadersCopy returns a shallow copy of headers map (non-nil).
func EnsureHeadersCopy(h map[string]string) map[string]string {
	out := make(map[string]string, len(h)+2)
	for k, v := range h {
		out[k] = v
	}
	return out
}

// EpochMillis formats time to epoch milliseconds string.
func EpochMillis(t time.Time) string {
	return strconv.FormatInt(t.UnixNano()/int64(time.Millisecond), 10)
}

// ParseEpochMillis parses epoch milliseconds string to time.Time.
func ParseEpochMillis(s string) (time.Time, error) {
	ms, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(0, ms*int64(time.Millisecond)), nil
}

// GetAttempt reads attempt header as int (defaults to 0 if missing or invalid).
func GetAttempt(headers map[string]string) int {
	if headers == nil {
		return 0
	}
	if v, ok := headers[HeaderAttempt]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return 0
}

// SetAttempt sets attempt header from int.
func SetAttempt(headers map[string]string, attempt int) {
	if headers == nil {
		return
	}
	headers[HeaderAttempt] = strconv.Itoa(attempt)
}

// NextRetryTarget determines target time to retry based on headers[HeaderNextRetryAt].
// Returns (target, ok). ok=false when header is missing or invalid.
func NextRetryTarget(headers map[string]string) (time.Time, bool) {
	if headers == nil {
		return time.Time{}, false
	}
	val, ok := headers[HeaderNextRetryAt]
	if !ok || val == "" {
		return time.Time{}, false
	}
	t, err := ParseEpochMillis(val)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// RemainingSleep computes remaining duration to wait until next retry target.
// If there is no future target, returns (0, false) meaning no need to sleep.
func RemainingSleep(headers map[string]string, fallbackDelay time.Duration) (time.Duration, bool) {
	now := time.Now()
	if t, ok := NextRetryTarget(headers); ok {
		if t.After(now) {
			return t.Sub(now), true
		}
		return 0, false
	}
	// If header missing, caller may choose to sleep fallback delay (tier-based).
	if fallbackDelay > 0 {
		return fallbackDelay, true
	}
	return 0, false
}
