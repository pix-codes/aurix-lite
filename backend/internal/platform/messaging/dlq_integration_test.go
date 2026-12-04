//go:build integration

package messaging

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestIntegrationDeadLetterAfterThreeFailures(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}
	tracker, err := NewFailureTracker(url, "transfer.events")
	if err != nil {
		t.Fatalf("NewFailureTracker: %v", err)
	}
	defer tracker.Close()

	options, err := redis.ParseURL(url)
	if err != nil {
		t.Fatalf("ParseURL: %v", err)
	}
	client := redis.NewClient(options)
	defer client.Close()
	ctx := context.Background()
	before, err := client.XLen(ctx, DeadLetterStream).Result()
	if err != nil {
		t.Fatalf("initial XLEN: %v", err)
	}

	messageID := fmt.Sprintf("test-%d", time.Now().UnixNano())
	fields := map[string]any{"event_id": "event-1", "event_type": "bad.event.v1", "payload": `{}`}
	for attempt := 1; attempt <= 3; attempt++ {
		dead, err := tracker.Fail(ctx, messageID, fields, "forced failure")
		if err != nil {
			t.Fatalf("Fail %d: %v", attempt, err)
		}
		if dead != (attempt == 3) {
			t.Errorf("attempt %d dead-lettered = %v", attempt, dead)
		}
	}
	after, err := client.XLen(ctx, DeadLetterStream).Result()
	if err != nil {
		t.Fatalf("final XLEN: %v", err)
	}
	if after != before+1 {
		t.Errorf("dead letter stream grew by %d, want 1", after-before)
	}
}
