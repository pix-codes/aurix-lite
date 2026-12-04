package main

import (
	"context"
	"fmt"
	"os"

	"github.com/parakram/aurixpay-lite/backend/internal/core/infrastructure/postgres"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/config"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/database"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/search"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	db, err := database.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database:", err)
		os.Exit(1)
	}
	defer db.Close()

	client, err := search.New(cfg.OpenSearchURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "search:", err)
		os.Exit(1)
	}
	defer client.Close()
	if err := client.EnsureIndex(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "search index:", err)
		os.Exit(1)
	}

	transfers, err := postgres.NewTransactionRepository(db).All(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "read transfers:", err)
		os.Exit(1)
	}
	for _, transfer := range transfers {
		if err := client.IndexTransfer(context.Background(), transfer); err != nil {
			fmt.Fprintln(os.Stderr, "index transfer:", err)
			os.Exit(1)
		}
	}
	fmt.Println("reindexed", len(transfers), "transfers")
}
