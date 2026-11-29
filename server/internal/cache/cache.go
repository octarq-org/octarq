package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/octarq-org/octarq/server/pkg/telemetry"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

type Cache interface {
	Get(ctx context.Context, key string, dst any) bool
	Set(ctx context.Context, key string, val any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	IsRedis() bool
}

func New(redisURL string) (Cache, error) {
	if redisURL == "" {
		return NewMemoryCache(10000), nil
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse the Redis URL: %w", err)
	}

	client := redis.NewClient(opts)
	if err := redisotel.InstrumentTracing(client); err != nil {
		slog.Warn("cache: redis tracing instrumentation failed", "err", err)
	}
	if err := redisotel.InstrumentMetrics(client); err != nil {
		slog.Warn("cache: redis metrics instrumentation failed", "err", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("connect to Redis at %s: %w", opts.Addr, err)
	}
	slog.Info("cache: connected to Redis", "addr", opts.Addr)

	return &RedisCache{client: client}, nil
}

type NoopCache struct{}

func (n *NoopCache) Get(ctx context.Context, key string, dst any) bool { return false }
func (n *NoopCache) Set(ctx context.Context, key string, val any, ttl time.Duration) error {
	return nil
}
func (n *NoopCache) Delete(ctx context.Context, key string) error { return nil }
func (n *NoopCache) IsRedis() bool                                { return false }

type RedisCache struct {
	client *redis.Client
}

func (rc *RedisCache) IsRedis() bool { return true }

func (rc *RedisCache) Get(ctx context.Context, key string, dst any) bool {
	val, err := rc.client.Get(ctx, key).Result()
	if err != nil {
		telemetry.Global().Metrics.RecordCacheMiss(ctx, "redis")
		if err != redis.Nil {
			slog.Warn("cache: redis get failed; falling back to the database", "key", key, "err", err)
		}
		return false
	}
	if err := json.Unmarshal([]byte(val), dst); err != nil {
		telemetry.Global().Metrics.RecordCacheMiss(ctx, "redis")
		slog.Warn("cache: redis value unmarshal failed", "key", key, "err", err)
		return false
	}
	telemetry.Global().Metrics.RecordCacheHit(ctx, "redis")
	return true
}

func (rc *RedisCache) Set(ctx context.Context, key string, val any, ttl time.Duration) error {
	data, err := json.Marshal(val)
	if err != nil {
		return err
	}
	err = rc.client.Set(ctx, key, data, ttl).Err()
	if err != nil {
		slog.Warn("cache: redis set failed", "key", key, "err", err)
	}
	return err
}

func (rc *RedisCache) Delete(ctx context.Context, key string) error {
	err := rc.client.Del(ctx, key).Err()
	if err != nil {
		slog.Warn("cache: redis delete failed", "key", key, "err", err)
	}
	return err
}
