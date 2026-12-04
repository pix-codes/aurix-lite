package cache

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
)

func TestRedisFailureDegrades(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cache, err := NewDashboardCache("redis://127.0.0.1:1/0", log)
	if err != nil {
		t.Fatalf("NewDashboardCache: %v", err)
	}
	defer cache.Close()

	if _, ok := cache.Get(context.Background(), 2); ok {
		t.Error("unreachable Redis should be a cache miss")
	}
	if err := cache.Set(context.Background(), 2, application.Dashboard{}); err == nil {
		t.Error("expected cache write error")
	}
	if err := cache.Invalidate(context.Background(), 2); err == nil {
		t.Error("expected invalidation error")
	}
}
