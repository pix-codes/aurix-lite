package events

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const TransferStream = "transfer.events"

type Stream interface {
	Publish(ctx context.Context, event Event) error
}

type RedisStream struct {
	client *redis.Client
}

func NewRedisStream(redisURL string) (*RedisStream, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("events: parse redis URL: %w", err)
	}
	return &RedisStream{client: redis.NewClient(options)}, nil
}

func (s *RedisStream) Publish(ctx context.Context, event Event) error {
	_, err := s.client.XAdd(ctx, &redis.XAddArgs{
		Stream: TransferStream,
		Values: map[string]any{
			"event_id":    event.ID,
			"event_type":  event.Type,
			"payload":     event.Payload,
			"occurred_at": event.OccurredAt.UTC().Format(time.RFC3339Nano),
		},
	}).Result()
	if err != nil {
		return fmt.Errorf("events: publish to redis stream: %w", err)
	}
	return nil
}

func (s *RedisStream) Close() error {
	return s.client.Close()
}
