package idempotency

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	IdempotencyKeyHeader = "Idempotency-Key"
)

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)
}

type KeyGenerator interface {
	GenerateKey(r *http.Request) (string, error)
}

type keyConfig struct {
	Key string
}

func defaultKey() KeyGenerator {
	return &keyConfig{Key: IdempotencyKeyHeader}
}

func customKey(key string) KeyGenerator {
	return &keyConfig{Key: key}
}

func (k *keyConfig) GenerateKey(r *http.Request) (string, error) {
	key := r.Header.Get(k.Key)
	if key == "" {
		return "", ErrNoIdempotencyKey
	}
	return key, nil
}

type responseRecorder struct {
	gin.ResponseWriter
	statusCode int
	body       []byte
}

func NewResponseRecorder(w gin.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body = append(r.body, b...)
	return r.ResponseWriter.Write(b)
}

func ToHeader(header map[string]string) http.Header {
	h := make(http.Header)
	for k, v := range header {
		h.Set(k, v)
	}
	return h
}

type Config struct {
	Cache        Cache
	KeyGenerator KeyGenerator
	CacheTTL     time.Duration
	LockTTL      time.Duration
}

func defaultConfig() *Config {
	config := &Config{
		Cache:        NewMemoryCache(),
		KeyGenerator: defaultKey(),
		CacheTTL:     time.Minute,
		LockTTL:      time.Minute,
	}

	return config
}

func Default() gin.HandlerFunc {
	return func(c *gin.Context) {
		defaultConfig := defaultConfig()

		key, err := defaultConfig.KeyGenerator.GenerateKey(c.Request)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := c.Request.Context()

		cachedData, err := defaultConfig.Cache.Get(ctx, key)
		if err == nil {
			var cachedResp CacheResponse
			if err := json.Unmarshal(cachedData, &cachedResp); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			for k, v := range ToHeader(cachedResp.Header) {
				c.Writer.Header()[k] = v
			}

			c.Data(cachedResp.StatusCode, "application/json", cachedResp.Body)
			c.Abort()
			return
		}

		if err != ErrCacheKeyNotFound {
			c.Next()
			return
		}

		lockKey := key + ":lock"
		locked, err := defaultConfig.Cache.SetNX(ctx, lockKey, true, defaultConfig.LockTTL)
		if err != nil {
			c.Next()
			return
		}

		if !locked {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Request with this idempotency key is already in progress.",
			})
			return
		}

		originalWriter := c.Writer
		recorder := NewResponseRecorder(originalWriter)

		c.Writer = recorder
		c.Next()

		headers := make(map[string]string)
		for k, v := range recorder.Header() {
			if len(v) > 0 {
				headers[k] = v[0]
			}
		}

		responseToCache := CacheResponse{
			StatusCode: recorder.statusCode,
			Header:     headers,
			Body:       recorder.body,
		}

		if err := defaultConfig.Cache.Set(ctx, key, responseToCache, defaultConfig.CacheTTL); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
		}

		c.Writer = originalWriter
		for k, v := range ToHeader(headers) {
			c.Writer.Header()[k] = v
		}

		c.Writer.WriteHeader(recorder.statusCode)
		c.Writer.Write(recorder.body)
	}
}

type Options struct {
	ErrorHandler func(c *gin.Context, err error)
	CacheTTL     time.Duration
	LockTTL      time.Duration
}

func defaultErrHandler(c *gin.Context, err error) {
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"error": err.Error(),
	})
}

func New(store Cache, key string, opts *Options) gin.HandlerFunc {
	config := &Config{
		Cache:        store,
		KeyGenerator: customKey(key),
		CacheTTL:     0,
		LockTTL:      0,
	}

	return func(c *gin.Context) {
		if opts == nil {
			opts = &Options{}
		}
		if opts.CacheTTL == 0 {
			config.CacheTTL = time.Minute
		} else {
			config.CacheTTL = opts.CacheTTL
		}

		if opts.LockTTL == 0 {
			config.LockTTL = time.Minute
		} else {
			config.LockTTL = opts.LockTTL
		}

		if opts.ErrorHandler == nil {
			opts.ErrorHandler = defaultErrHandler
		}

		keyStr, err := config.KeyGenerator.GenerateKey(c.Request)
		if err != nil {
			opts.ErrorHandler(c, err)
			return
		}

		ctx := c.Request.Context()

		cachedData, err := config.Cache.Get(ctx, keyStr)
		var cachedResp CacheResponse
		if err == nil {
			if err := json.Unmarshal(cachedData, &cachedResp); err != nil {
				opts.ErrorHandler(c, err)
				return
			}

			for k, v := range ToHeader(cachedResp.Header) {
				c.Writer.Header()[k] = v
			}
			c.Data(cachedResp.StatusCode, "application/json", cachedResp.Body)
			c.Abort()
			return
		}

		if err == ErrCacheKeyNotFound {
			c.Next()
			return
		}

		// Acquire request lock
		lockKey := keyStr + ":lock"
		locked, err := config.Cache.SetNX(ctx, lockKey, true, config.LockTTL)
		if err != nil {
			c.Next()
			return
		}

		if !locked {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Request with this idempotency key is already in progress.",
			})
			return
		}

		originalWriter := c.Writer
		recorder := NewResponseRecorder(originalWriter)

		c.Writer = recorder
		c.Next()

		headers := make(map[string]string)
		for k, v := range recorder.Header() {
			if len(v) > 0 {
				headers[k] = v[0]
			}
		}

		responseToCache := CacheResponse{
			StatusCode: recorder.statusCode,
			Header:     headers,
			Body:       recorder.body,
		}

		if err := config.Cache.Set(ctx, key, responseToCache, config.CacheTTL); err != nil {
			opts.ErrorHandler(c, err)
			return
		}

		c.Writer = originalWriter
		for k, v := range ToHeader(headers) {
			c.Writer.Header()[k] = v
		}

		c.Writer.WriteHeader(recorder.statusCode)
		c.Writer.Write(recorder.body)
	}
}
