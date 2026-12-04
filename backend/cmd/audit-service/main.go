package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v3"

	auditapp "github.com/parakram/aurixpay-lite/backend/internal/audit/application"
	auditpostgres "github.com/parakram/aurixpay-lite/backend/internal/audit/infrastructure/postgres"
	"github.com/parakram/aurixpay-lite/backend/internal/audit/infrastructure/redisstream"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/config"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/database"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/logger"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/search"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		fmt.Fprintln(os.Stderr, "logger:", err)
		os.Exit(1)
	}

	if err := database.MigrateAudit(cfg.AuditDatabaseURL); err != nil {
		fmt.Fprintln(os.Stderr, "migrate audit:", err)
		os.Exit(1)
	}
	db, err := database.New(context.Background(), cfg.AuditDatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "audit database:", err)
		os.Exit(1)
	}
	defer db.Close()

	indexer, err := search.New(cfg.OpenSearchURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "search:", err)
		os.Exit(1)
	}
	defer indexer.Close()
	if err := indexer.EnsureIndex(context.Background()); err != nil {
		log.Warn("search index unavailable at startup; indexing will retry", "error", err)
	}

	processor := auditapp.NewProcessor(auditpostgres.NewEventRepository(db), indexer)
	consumer, err := redisstream.NewConsumer(cfg.RedisURL, processor, log, os.Getenv("AUDIT_CONSUMER"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "stream consumer:", err)
		os.Exit(1)
	}
	defer consumer.Close()

	health := fiber.New()
	health.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "audit"})
	})
	go func() {
		if err := health.Listen(cfg.HTTPAddr, fiber.ListenConfig{
			CertFile:              cfg.TLSCertFile,
			CertKeyFile:           cfg.TLSKeyFile,
			DisableStartupMessage: true,
		}); err != nil {
			log.Error("audit health server stopped", "error", err)
			os.Exit(1)
		}
	}()

	log.Info("audit-service consuming", "addr", cfg.HTTPAddr)
	if err := consumer.Run(context.Background()); err != nil {
		log.Error("audit consumer stopped", "error", err)
		os.Exit(1)
	}
}
