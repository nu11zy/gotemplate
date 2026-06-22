package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gotemplate/internal/monitoring"

	"golang.org/x/sync/errgroup"
)

const shutdownTimeout = 25 * time.Second

type App struct {
	monitoringServer *monitoring.Server
}

type AppConfig struct {
	AppVersion     string
	MonitoringAddr string
}

func New(cfg AppConfig) (*App, error) {
	// Initialize monitoring
	monitoringServer, err := monitoring.New(cfg.MonitoringAddr, cfg.AppVersion)
	if err != nil {
		return nil, fmt.Errorf("initialize monitoring server: %w", err)
	}

	return &App{
		monitoringServer: monitoringServer,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	// Run components
	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error { return a.monitoringServer.Run() })

	<-gctx.Done()

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var appErr error
	if err := a.shutdown(shutdownCtx); err != nil {
		appErr = errors.Join(appErr, fmt.Errorf("shutdown application: %w", err))
	}
	if err := g.Wait(); err != nil {
		appErr = errors.Join(appErr, fmt.Errorf("run application: %w", err))
	}

	return appErr
}

func (a *App) shutdown(ctx context.Context) error {
	var shutdownErr error

	if err := a.monitoringServer.Shutdown(ctx); err != nil {
		shutdownErr = errors.Join(shutdownErr, fmt.Errorf("shutdown monitoring server: %w", err))
	}

	return shutdownErr
}
