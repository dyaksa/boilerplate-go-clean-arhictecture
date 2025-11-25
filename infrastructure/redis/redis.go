package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Database interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) (string, error)
	Get(ctx context.Context, key string) (string, error)
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	Delete(ctx context.Context, keys ...string) error
}

type database struct {
	client redis.UniversalClient
}

func (d *database) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) (string, error) {
	return d.client.Set(ctx, key, value, expiration).Result()
}

func (d *database) Get(ctx context.Context, key string) (string, error) {
	return d.client.Get(ctx, key).Result()
}

func (d *database) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return d.client.SetNX(ctx, key, value, expiration).Result()
}

func (d *database) Delete(ctx context.Context, keys ...string) error {
	return d.client.Del(ctx, keys...).Err()
}

type Config struct {
	Addrs    []string
	Username string
	Password string
	DB       int
}

type Client interface {
	Database() Database
	GetClient() redis.UniversalClient
	PingContext(ctx context.Context) error
	Close() error
}

type redisClient struct {
	rdb redis.UniversalClient
}

func (r *redisClient) Database() Database {
	return &database{client: r.rdb}
}

func (r *redisClient) GetClient() redis.UniversalClient {
	return r.rdb
}

func (r *redisClient) Close() error {
	return r.rdb.Close()
}

func (r *redisClient) PingContext(ctx context.Context) error {
	return r.rdb.Ping(ctx).Err()
}

func NewClient(cfg *Config) (Client, error) {
	rdb := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:    cfg.Addrs,
		Username: cfg.Username,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	return &redisClient{rdb: rdb}, nil
}
