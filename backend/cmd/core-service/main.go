package main

import (
	"fmt"
	"os"

	"github.com/gofiber/fiber/v3"

	corehttp "github.com/parakram/aurixpay-lite/backend/internal/core/delivery/http"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/config"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/database"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/logger"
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

	app := corehttp.NewRouter(log)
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
