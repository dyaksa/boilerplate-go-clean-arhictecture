package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Database interface {
}

type database struct {
	rdb redis.UniversalClient
}

type redisClient struct {
	rdb redis.UniversalClient
}

func (r *redisClient) Close() error {
	return r.rdb.Close()
}

func (r *redisClient) Ping(ctx context.Context) error {
	return r.rdb.Ping(ctx).Err()
}

func (r *redisClient) Database() Database {
	return &database{rdb: r.rdb}
}

func (r *redisClient) GetClient() redis.UniversalClient {
	return r.rdb
}

type Client interface {
	GetClient() redis.UniversalClient
	Database() Database
	Ping(ctx context.Context) error
	Close() error
}

type Opts func(*credentials) error

type PoolConfig struct {
	PoolSize     int
	MinIdleCons  int
	DialTimeout  int
	ReadTimeout  int
	WriteTimeout int
	PoolTimeout  int
}

type credentials struct {
	password     string
	username     string
	address      []string
	pool         PoolConfig
	isPoolConfig bool
}

func WithPoolConfig(poolConfig PoolConfig) Opts {
	return func(c *credentials) error {
		c.isPoolConfig = true
		c.pool = poolConfig
		return nil
	}
}

func newPoolConfig(options *redis.UniversalOptions, config PoolConfig) *redis.UniversalOptions {
	options.PoolSize = config.PoolSize
	options.MinIdleConns = config.MinIdleCons
	options.DialTimeout = time.Duration(config.DialTimeout) * time.Second
	options.ReadTimeout = time.Duration(config.ReadTimeout) * time.Second
	options.WriteTimeout = time.Duration(config.WriteTimeout) * time.Second
	options.PoolTimeout = time.Duration(config.PoolTimeout) * time.Second
	return options
}

func NewClient(username, password string, addresses []string, opts ...Opts) (Client, error) {
	cred := &credentials{
		password: password,
		username: username,
		address:  addresses,
	}

	for _, opt := range opts {
		if err := opt(cred); err != nil {
			return nil, err
		}
	}

	options := &redis.UniversalOptions{
		Addrs:    cred.address,
		Password: cred.password,
		Username: cred.username,
	}

	if cred.isPoolConfig {
		options = newPoolConfig(options, cred.pool)
	}

	rdb := redis.NewUniversalClient(options)

	return &redisClient{rdb: rdb}, nil
}
