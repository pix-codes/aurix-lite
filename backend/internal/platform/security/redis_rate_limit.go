package security

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	loginMaxAttempts = 5
	loginRateWindow  = time.Minute
)

type RedisLoginLimiter struct {
	client *redis.Client
}

func NewRedisLoginLimiter(redisURL string) (*RedisLoginLimiter, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("security: parse redis URL: %w", err)
	}
	return &RedisLoginLimiter{client: redis.NewClient(options)}, nil
}

func (l *RedisLoginLimiter) Allow(ctx context.Context, ip string) (bool, error) {
	key := "ratelimit:login:" + ip
	attempts, err := l.client.Incr(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("security: increment login attempts: %w", err)
	}
	if attempts == 1 {
		if err := l.client.Expire(ctx, key, loginRateWindow).Err(); err != nil {
			return false, fmt.Errorf("security: expire login attempts: %w", err)
		}
	}
	return attempts <= loginMaxAttempts, nil
}

func (l *RedisLoginLimiter) Close() error {
	return l.client.Close()
}
