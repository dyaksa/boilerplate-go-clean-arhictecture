package kafka

import (
	"strconv"
	"time"
)

const (
	HeaderTraceID       = "trace_id"
	HeaderAttempt       = "attempt"
	HeaderNextRetryAt   = "next_retry_at"
	HeaderOriginalTopic = "original_topic"
	HeaderErrorReason   = "error_reason"
)

// EnsureHeaderCopy returns a shalllow copy of headers map (non nil).
// untuk memastikan header copy tidak berisi nil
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

func SetAttempt(headers map[string]string, attempt int) {
	if headers == nil {
		return
	}
	headers[HeaderAttempt] = strconv.Itoa(attempt)
}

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

func RemainingSleep(headers map[string]string, fallbackDelay time.Duration) (time.Duration, bool) {
	now := time.Now()
	if nextRetryAt, ok := NextRetryTarget(headers); ok {
		if nextRetryAt.After(now) {
			return nextRetryAt.Sub(now), true
		}

		return 0, false
	}

	if fallbackDelay > 0 {
		return fallbackDelay, true
	}

	return 0, false
}
