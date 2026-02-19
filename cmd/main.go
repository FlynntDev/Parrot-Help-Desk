package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/app"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/config"
	"github.com/FlynntDev/Parrot-Help-Desk/pkg/logger"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger.InitWithConfig(logger.Config{
		Level:  cfg.Logger.Level,
		Format: cfg.Logger.Format,
		Output: cfg.Logger.Output,
	})
	defer func() {
		if closeErr := logger.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "failed to close logger: %v\n", closeErr)
		}
	}()

	application, err := app.New(cfg)
	if err != nil {
		logger.Error("failed to build application", err)
		os.Exit(1)
	}

	runErrCh := make(chan error, 1)

	go func() {
		runErrCh <- application.Run()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case runErr := <-runErrCh:
		if runErr != nil && !errors.Is(runErr, http.ErrServerClosed) {
			logger.Error("server exited with error", runErr)
			os.Exit(1)
		}
		return
	case sig := <-quit:
		logger.Info("shutdown signal received", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := application.Stop(ctx); err != nil {
		logger.Error("graceful shutdown failed", err)
	}

	select {
	case runErr := <-runErrCh:
		if runErr != nil && !errors.Is(runErr, http.ErrServerClosed) {
			logger.Error("server stop returned error", runErr)
		}
	case <-ctx.Done():
		logger.Warn("server did not stop before timeout", "timeout_seconds", 5)
	}

	logger.Info("server shutdown complete")
}
