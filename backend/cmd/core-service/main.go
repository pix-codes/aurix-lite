package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	corehttp "github.com/parakram/aurixpay-lite/backend/internal/core/delivery/http"
	"github.com/parakram/aurixpay-lite/backend/internal/core/infrastructure/cache"
	"github.com/parakram/aurixpay-lite/backend/internal/core/infrastructure/events"
	"github.com/parakram/aurixpay-lite/backend/internal/core/infrastructure/postgres"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/config"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/database"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/logger"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/search"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/security"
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

	if err := database.Migrate(cfg.DatabaseURL); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
	db, err := database.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database:", err)
		os.Exit(1)
	}
	defer db.Close()

	tokens, err := security.NewJWTManager(cfg.JWTSecret, 15*time.Minute)
	if err != nil {
		fmt.Fprintln(os.Stderr, "security:", err)
		os.Exit(1)
	}
	limiter, err := security.NewRedisLoginLimiter(cfg.RedisURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "rate limit:", err)
		os.Exit(1)
	}
	defer limiter.Close()

	dashboardCache, err := cache.NewDashboardCache(cfg.RedisURL, log)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dashboard cache:", err)
		os.Exit(1)
	}
	defer dashboardCache.Close()
	searchClient, err := search.New(cfg.OpenSearchURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "search:", err)
		os.Exit(1)
	}
	defer searchClient.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := events.NewRedisStream(cfg.RedisURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "event stream:", err)
		os.Exit(1)
	}
	defer stream.Close()
	go events.NewPublisher(events.NewPostgresStore(db), stream, log).Run(ctx)

	invalidation, err := cache.NewInvalidationConsumer(cfg.RedisURL, dashboardCache, log)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cache invalidation:", err)
		os.Exit(1)
	}
	defer invalidation.Close()
	go func() {
		if err := invalidation.Run(ctx); err != nil {
			log.Error("cache invalidation consumer stopped", "error", err)
		}
	}()

	accountRepository := postgres.NewAccountRepository(db)
	transferRepository := postgres.NewTransferRepository(db)
	login := application.NewLoginUseCase(postgres.NewUserRepository(db), tokens)
	app := corehttp.NewRouter(log)
	corehttp.RegisterAuthRoutes(app, log, corehttp.AuthDeps{
		Login:      login,
		Tokens:     tokens,
		AllowLogin: limiter.Allow,
	})
	corehttp.RegisterAccountRoutes(app, corehttp.AccountDeps{
		Tokens:    tokens,
		Dashboard: application.NewDashboardUseCase(accountRepository, dashboardCache),
		Beneficiaries: application.NewBeneficiaryUseCase(
			postgres.NewBeneficiaryRepository(db), accountRepository,
		),
	})
	corehttp.RegisterTransferRoutes(app, corehttp.TransferDeps{
		Tokens:    tokens,
		Transfers: application.NewTransferUseCase(transferRepository, dashboardCache),
	})
	corehttp.RegisterTransactionRoutes(app, corehttp.TransactionDeps{
		Tokens:  tokens,
		History: application.NewHistoryUseCase(postgres.NewTransactionRepository(db), accountRepository, searchClient),
		Reviews: application.NewReviewUseCase(transferRepository),
	})

	log.Info("core-service listening", "addr", cfg.HTTPAddr, "cert", cfg.TLSCertFile)
	if err := app.Listen(cfg.HTTPAddr, fiber.ListenConfig{
		CertFile:              cfg.TLSCertFile,
		CertKeyFile:           cfg.TLSKeyFile,
		DisableStartupMessage: true,
	}); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
