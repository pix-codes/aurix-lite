package messaging

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	DeadLetterStream = "transfer.events.dlq"
	maxFailures      = 3
	counterTTL       = 24 * time.Hour
)

type FailureTracker struct {
	client       *redis.Client
	sourceStream string
}

func NewFailureTracker(redisURL, sourceStream string) (*FailureTracker, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("messaging: parse redis URL: %w", err)
	}
	return &FailureTracker{client: redis.NewClient(options), sourceStream: sourceStream}, nil
}

func (t *FailureTracker) Close() error {
	return t.client.Close()
}

func (t *FailureTracker) Fail(ctx context.Context, messageID string, fields map[string]any, reason string) (bool, error) {
	key := "dlq:attempts:" + messageID
	attempts, err := t.client.Incr(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("messaging: count failure: %w", err)
	}
	if attempts == 1 {
		if err := t.client.Expire(ctx, key, counterTTL).Err(); err != nil {
			return false, fmt.Errorf("messaging: expire failure counter: %w", err)
		}
	}
	if attempts < maxFailures {
		return false, nil
	}

	values := make(map[string]any, len(fields)+4)
	for name, value := range fields {
		values[name] = value
	}
	values["stream_id"] = messageID
	values["source_stream"] = t.sourceStream
	values["reason"] = reason
	values["failed_at"] = time.Now().UTC().Format(time.RFC3339Nano)
	if err := t.client.XAdd(ctx, &redis.XAddArgs{Stream: DeadLetterStream, Values: values}).Err(); err != nil {
		return false, fmt.Errorf("messaging: add dead letter: %w", err)
	}
	if err := t.client.Del(ctx, key).Err(); err != nil {
		return false, fmt.Errorf("messaging: clear failure counter: %w", err)
	}
	return true, nil
}
