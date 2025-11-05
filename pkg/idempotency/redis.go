package idempotency

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client redis.UniversalClient
}

func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	val, err := r.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, err
	}

	return val, nil
}

func (r *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	jsonVal, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed marshal value for cache %w", err)
	}

	return r.client.Set(ctx, key, jsonVal, ttl).Err()
}

func (r *RedisCache) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	jsonVal, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed marshal value for cache %w", err)
	}

	return r.client.SetNX(ctx, key, jsonVal, ttl).Result()
}

func NewRedisCashe(client redis.UniversalClient) Cache {
	return &RedisCache{
		client: client,
	}
}
