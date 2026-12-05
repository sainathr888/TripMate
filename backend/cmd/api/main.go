package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/open-feature/go-sdk/openfeature"

	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/flags"
	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/httpapi"
	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/postgres"
	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/uuidgen"
	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
)

const shutdownGrace = 10 * time.Second

type config struct {
	databaseURL   string
	httpAddr      string
	flagOverrides string
}

func main() {
	os.Exit(serve())
}

func serve() int {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, logger, os.Getenv); err != nil {
		logger.Error("api stopped", "error", err)
		return 1
	}
	return 0
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		databaseURL:   getenv("TRIPMATE_DATABASE_URL"),
		httpAddr:      getenv("TRIPMATE_HTTP_ADDR"),
		flagOverrides: getenv("TRIPMATE_FLAGS"),
	}
	if cfg.databaseURL == "" {
		return config{}, errors.New("TRIPMATE_DATABASE_URL is required (see .env.example)")
	}
	if cfg.httpAddr == "" {
		cfg.httpAddr = ":8080"
	}
	return cfg, nil
}

func run(ctx context.Context, logger *slog.Logger, getenv func(string) string) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	provider, err := flags.NewOverrideProvider(cfg.flagOverrides)
	if err != nil {
		return err
	}
	if err := openfeature.SetProviderAndWait(provider); err != nil {
		return fmt.Errorf("start feature flags: %w", err)
	}
	trips := app.NewTrips(postgres.NewTrips(pool), uuidgen.NewTripID, flags.Source(openfeature.NewDefaultClient()))
	handler, err := httpapi.NewHandler(trips)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: cfg.httpAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	logger.Info("api listening", "addr", cfg.httpAddr)
	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownGrace)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
