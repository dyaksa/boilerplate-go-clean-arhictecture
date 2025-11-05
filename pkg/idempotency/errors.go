package idempotency

import "errors"

var (
	ErrNoIdempotencyKey = errors.New("idempotency key is missing")
	ErrCacheKeyNotFound = errors.New("cache key not found")
)
