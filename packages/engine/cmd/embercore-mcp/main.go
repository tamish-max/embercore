package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/joho/godotenv"

	"github.com/embercore-labs/embercore/packages/engine/agents/apollo"
	"github.com/embercore-labs/embercore/packages/engine/agents/athena"
	"github.com/embercore-labs/embercore/packages/engine/agents/hephaestus"
	"github.com/embercore-labs/embercore/packages/engine/agents/hermes"
	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	embercoreMCP "github.com/embercore-labs/embercore/packages/engine/mcp"
)

func main() {
	_ = godotenv.Load()

	p, err := provider.NewFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "embercore-mcp: failed to init provider: %v\n", err)
		os.Exit(1)
	}

	dbPath := os.Getenv("EMBERCORE_DB_PATH")
	if dbPath == "" {
		dbPath = "embercore.db"
	}

	h, err := hestia.New(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "embercore-mcp: failed to init hestia: %v\n", err)
		os.Exit(1)
	}

	srv, err := embercoreMCP.New(
		embercoreMCP.WithAthena(athena.New(p, h)),
		embercoreMCP.WithHermes(hermes.New(p, h, slog.Default())),
		embercoreMCP.WithApollo(apollo.New(apollo.WithProvider(p), apollo.WithHestia(h))),
		embercoreMCP.WithHephaestus(hephaestus.New(hephaestus.WithProvider(p), hephaestus.WithHestia(h))),
		embercoreMCP.WithHestia(h),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "embercore-mcp: failed to create server: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := srv.Serve(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "embercore-mcp: %v\n", err)
		os.Exit(1)
	}
}
