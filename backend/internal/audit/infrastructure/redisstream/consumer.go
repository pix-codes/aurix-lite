package redisstream

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/parakram/aurixpay-lite/backend/internal/audit/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/infrastructure/events"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/messaging"
)

const (
	consumerGroup  = "audit-service"
	claimIdleAfter = time.Minute
	claimInterval  = 30 * time.Second
	readBlock      = 5 * time.Second
	batchSize      = 10
)

type Consumer struct {
	client    *redis.Client
	processor *application.Processor
	failures  *messaging.FailureTracker
	log       *slog.Logger
	consumer  string
}

func NewConsumer(redisURL string, processor *application.Processor, log *slog.Logger, consumer string) (*Consumer, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("audit: parse redis URL: %w", err)
	}
	if consumer == "" {
		consumer = "audit-1"
	}
	failures, err := messaging.NewFailureTracker(redisURL, events.TransferStream)
	if err != nil {
		return nil, err
	}
	return &Consumer{
		client:    redis.NewClient(options),
		processor: processor,
		failures:  failures,
		log:       log,
		consumer:  consumer,
	}, nil
}

func (c *Consumer) Close() error {
	_ = c.failures.Close()
	return c.client.Close()
}

func (c *Consumer) Run(ctx context.Context) error {
	if err := c.ensureGroup(ctx); err != nil {
		return err
	}
	claims := time.NewTicker(claimInterval)
	defer claims.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-claims.C:
			if err := c.reclaim(ctx); err != nil {
				c.log.Error("pending event reclaim failed", "error", err)
			}
		default:
		}

		result, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    consumerGroup,
			Consumer: c.consumer,
			Streams:  []string{events.TransferStream, ">"},
			Count:    batchSize,
			Block:    readBlock,
		}).Result()
		if errors.Is(err, redis.Nil) {
			continue
		}
		if err != nil {
			return fmt.Errorf("audit: read stream: %w", err)
		}
		for _, stream := range result {
			c.processMessages(ctx, stream.Messages)
		}
	}
}

func (c *Consumer) ensureGroup(ctx context.Context) error {
	err := c.client.XGroupCreateMkStream(ctx, events.TransferStream, consumerGroup, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return fmt.Errorf("audit: create consumer group: %w", err)
	}
	return nil
}

func (c *Consumer) reclaim(ctx context.Context) error {
	messages, _, err := c.client.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream:   events.TransferStream,
		Group:    consumerGroup,
		Consumer: c.consumer,
		MinIdle:  claimIdleAfter,
		Start:    "0-0",
		Count:    batchSize,
	}).Result()
	if err != nil {
		return fmt.Errorf("audit: xautoclaim: %w", err)
	}
	c.processMessages(ctx, messages)
	return nil
}

func (c *Consumer) processMessages(ctx context.Context, messages []redis.XMessage) {
	for _, message := range messages {
		event := application.Event{
			ID:      messageValue(message.Values["event_id"]),
			Type:    messageValue(message.Values["event_type"]),
			Payload: []byte(messageValue(message.Values["payload"])),
		}
		if err := c.processor.Process(ctx, event); err != nil {
			c.log.Error("audit event processing failed", "error", err, "event_id", event.ID, "stream_id", message.ID)
			dead, dlErr := c.failures.Fail(ctx, message.ID, message.Values, err.Error())
			if dlErr != nil {
				c.log.Error("dead letter failed", "error", dlErr, "stream_id", message.ID)
			} else if dead {
				c.ack(ctx, message.ID)
			}
			continue
		}
		c.ack(ctx, message.ID)
	}
}

func (c *Consumer) ack(ctx context.Context, messageID string) {
	if err := c.client.XAck(ctx, events.TransferStream, consumerGroup, messageID).Err(); err != nil {
		c.log.Error("audit event ack failed", "error", err, "stream_id", messageID)
	}
}

func messageValue(value any) string {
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
