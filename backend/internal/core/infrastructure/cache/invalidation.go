package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/parakram/aurixpay-lite/backend/internal/core/infrastructure/events"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/messaging"
)

const (
	invalidationGroup  = "cache-invalidation"
	invalidationIdle   = time.Minute
	invalidationPeriod = 30 * time.Second
)

type invalidationPayload struct {
	SourceUserID      int64 `json:"source_user_id"`
	DestinationUserID int64 `json:"destination_user_id"`
}

type InvalidationConsumer struct {
	client   *redis.Client
	cache    *DashboardCache
	failures *messaging.FailureTracker
	log      *slog.Logger
	consumer string
}

func NewInvalidationConsumer(redisURL string, cache *DashboardCache, log *slog.Logger) (*InvalidationConsumer, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("cache: parse redis URL: %w", err)
	}
	failures, err := messaging.NewFailureTracker(redisURL, events.TransferStream)
	if err != nil {
		return nil, err
	}
	return &InvalidationConsumer{
		client:   redis.NewClient(options),
		cache:    cache,
		failures: failures,
		log:      log,
		consumer: "core-1",
	}, nil
}

func (c *InvalidationConsumer) Close() error {
	_ = c.failures.Close()
	return c.client.Close()
}

func (c *InvalidationConsumer) Run(ctx context.Context) error {
	err := c.client.XGroupCreateMkStream(ctx, events.TransferStream, invalidationGroup, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return fmt.Errorf("cache: create invalidation group: %w", err)
	}
	claims := time.NewTicker(invalidationPeriod)
	defer claims.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-claims.C:
			if err := c.reclaim(ctx); err != nil {
				c.log.Error("cache invalidation reclaim failed", "error", err)
			}
		default:
		}

		result, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    invalidationGroup,
			Consumer: c.consumer,
			Streams:  []string{events.TransferStream, ">"},
			Count:    10,
			Block:    5 * time.Second,
		}).Result()
		if errors.Is(err, redis.Nil) {
			continue
		}
		if err != nil {
			return fmt.Errorf("cache: read stream: %w", err)
		}
		for _, stream := range result {
			c.processMessages(ctx, stream.Messages)
		}
	}
}

func (c *InvalidationConsumer) reclaim(ctx context.Context) error {
	messages, _, err := c.client.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream:   events.TransferStream,
		Group:    invalidationGroup,
		Consumer: c.consumer,
		MinIdle:  invalidationIdle,
		Start:    "0-0",
		Count:    10,
	}).Result()
	if err != nil {
		return fmt.Errorf("cache: xautoclaim: %w", err)
	}
	c.processMessages(ctx, messages)
	return nil
}

func (c *InvalidationConsumer) processMessages(ctx context.Context, messages []redis.XMessage) {
	for _, message := range messages {
		sourceID, destinationID, err := invalidationUsers(message)
		if err != nil {
			c.log.Error("cache invalidation decode failed", "error", err, "stream_id", message.ID)
			c.fail(ctx, message, err)
			continue
		}
		if sourceID > 0 && destinationID > 0 {
			if err := c.cache.Invalidate(ctx, sourceID, destinationID); err != nil {
				c.log.Error("cache invalidation failed", "error", err, "stream_id", message.ID)
				c.fail(ctx, message, err)
				continue
			}
		}
		c.ack(ctx, message.ID)
	}
}

func (c *InvalidationConsumer) fail(ctx context.Context, message redis.XMessage, cause error) {
	dead, err := c.failures.Fail(ctx, message.ID, message.Values, cause.Error())
	if err != nil {
		c.log.Error("dead letter failed", "error", err, "stream_id", message.ID)
	} else if dead {
		c.ack(ctx, message.ID)
	}
}

func (c *InvalidationConsumer) ack(ctx context.Context, messageID string) {
	if err := c.client.XAck(ctx, events.TransferStream, invalidationGroup, messageID).Err(); err != nil {
		c.log.Error("cache invalidation ack failed", "error", err, "stream_id", messageID)
	}
}

func invalidationUsers(message redis.XMessage) (int64, int64, error) {
	var payload invalidationPayload
	if err := json.Unmarshal([]byte(fieldValue(message.Values["payload"])), &payload); err != nil {
		return 0, 0, err
	}
	return payload.SourceUserID, payload.DestinationUserID, nil
}

func fieldValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	case nil:
		return ""
	default:
		return fmt.Sprint(typed)
	}
}
