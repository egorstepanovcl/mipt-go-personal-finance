package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type Versions interface {
	Version(context.Context, string) (int64, error)
}

type Cache struct {
	client   *redis.Client
	versions Versions
	metrics  *Metrics
	timeout  time.Duration
}

func New(ctx context.Context, opts *redis.Options, timeout time.Duration, versions Versions, metrics *Metrics) *Cache {
	opts.DialTimeout = timeout
	opts.ReadTimeout = timeout
	opts.WriteTimeout = timeout
	opts.PoolTimeout = timeout
	opts.ContextTimeoutEnabled = true
	opts.MaxRetries = -1
	c := &Cache{redis.NewClient(opts), versions, metrics, timeout}
	probe, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := c.client.Ping(probe).Err(); err != nil {
		log.Printf("Redis unavailable, using PostgreSQL: %v", err)
	} else {
		log.Print("Ledger connected to Redis")
	}
	return c
}

func (c *Cache) Close() {
	if c != nil {
		c.client.Close()
	}
}

func (c *Cache) failure(name, operation string, err error) {
	c.metrics.failures.WithLabelValues(name, operation).Inc()
	log.Printf("cache %s %s failed: %v", name, operation, err)
}

func (c *Cache) InvalidationError(name string, err error) { c.failure(name, "invalidate", err) }

func (c *Cache) DeleteBudget(ctx context.Context, old int64) {
	op, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if err := c.client.Del(op, budgetKey(old)).Err(); err != nil {
		c.InvalidationError("budgets", err)
	}
}

func load[T any](
	ctx context.Context, c *Cache, name string,
	keyFor func(int64) string, ttl time.Duration,
	valid func(T) bool, source func() (T, error),
) (T, error) {
	if c == nil {
		return source()
	}
	version, err := c.versions.Version(ctx, name)
	if err != nil {
		c.failure(name, "read", err)
		return source()
	}
	// Записываем под той же версией, даже если во время расчёта прошла новая операция.
	key := keyFor(version)
	op, cancel := context.WithTimeout(ctx, c.timeout)
	data, err := c.client.Get(op, key).Bytes()
	cancel()
	switch {
	case err == nil:
		var v T
		if json.Unmarshal(data, &v) == nil && valid(v) {
			c.metrics.requests.WithLabelValues(name, "hit").Inc()
			log.Printf("cache hit %s", key)
			return v, nil
		}
		c.failure(name, "read", errors.New("invalid cached JSON"))
	case errors.Is(err, redis.Nil):
		c.metrics.requests.WithLabelValues(name, "miss").Inc()
		log.Printf("cache miss %s", key)
	default:
		c.failure(name, "read", err)
		return source()
	}
	v, err := source()
	if err != nil || ctx.Err() != nil {
		return v, err
	}
	data, err = json.Marshal(v)
	if err == nil {
		op, cancel := context.WithTimeout(ctx, c.timeout)
		err = c.client.Set(op, key, data, ttl).Err()
		cancel()
	}
	if err != nil {
		c.failure(name, "write", err)
	}
	return v, nil
}

func budgetKey(v int64) string { return fmt.Sprintf("budgets:all:v%d", v) }
