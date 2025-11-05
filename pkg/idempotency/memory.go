package idempotency

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type MemoryCache struct {
	cache map[string][]byte
}

func NewMemoryCache() Cache {
	return &MemoryCache{
		cache: make(map[string][]byte),
	}
}

func (m *MemoryCache) Get(ctx context.Context, key string) ([]byte, error) {
	val, ok := m.cache[key]
	if !ok {
		return nil, ErrCacheKeyNotFound
	}
	return val, nil
}

func (m *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	jsonVal, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed marshal value for cache %w", err)
	}
	m.cache[key] = jsonVal
	return nil
}

func (m *MemoryCache) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	_, ok := m.cache[key]
	if ok {
		return false, nil
	}

	jsonVal, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed marshal value for cache %w", err)
	}
	m.cache[key] = jsonVal
	return true, nil

}
