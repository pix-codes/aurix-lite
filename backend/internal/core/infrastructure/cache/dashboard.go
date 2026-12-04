package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
)

const dashboardTTL = time.Minute

type DashboardCache struct {
	client *redis.Client
	log    *slog.Logger
}

func NewDashboardCache(redisURL string, log *slog.Logger) (*DashboardCache, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("cache: parse redis URL: %w", err)
	}
	return &DashboardCache{client: redis.NewClient(options), log: log}, nil
}

func (c *DashboardCache) Get(ctx context.Context, userID int64) (application.Dashboard, bool) {
	data, err := c.client.Get(ctx, dashboardKey(userID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return application.Dashboard{}, false
	}
	if err != nil {
		c.log.Warn("dashboard cache read failed", "error", err, "user_id", userID)
		return application.Dashboard{}, false
	}
	var dashboard application.Dashboard
	if err := json.Unmarshal(data, &dashboard); err != nil {
		c.log.Warn("dashboard cache decode failed", "error", err, "user_id", userID)
		return application.Dashboard{}, false
	}
	return dashboard, true
}

func (c *DashboardCache) Set(ctx context.Context, userID int64, dashboard application.Dashboard) error {
	data, err := json.Marshal(dashboard)
	if err != nil {
		return fmt.Errorf("cache: encode dashboard: %w", err)
	}
	if err := c.client.Set(ctx, dashboardKey(userID), data, dashboardTTL).Err(); err != nil {
		c.log.Warn("dashboard cache write failed", "error", err, "user_id", userID)
		return err
	}
	return nil
}

func (c *DashboardCache) Invalidate(ctx context.Context, userIDs ...int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	keys := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		keys = append(keys, dashboardKey(userID))
	}
	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		c.log.Warn("dashboard cache invalidation failed", "error", err)
		return err
	}
	return nil
}

func (c *DashboardCache) Close() error {
	return c.client.Close()
}

func dashboardKey(userID int64) string {
	return fmt.Sprintf("dash:%d", userID)
}
