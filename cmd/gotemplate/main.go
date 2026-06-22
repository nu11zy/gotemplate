package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"gotemplate/internal/app"
	"gotemplate/internal/config"
	"gotemplate/internal/logger"
)

func main() {
	// Parse config
	cfg, err := config.Load()
	if err != nil {
		var validationErr config.ValidationError
		if errors.As(err, &validationErr) {
			for _, msg := range validationErr.Messages {
				fmt.Fprintf(os.Stderr, "Invalid config: %s\n", msg)
			}
			os.Exit(1)
		}

		fmt.Fprintf(os.Stderr, "Failed to parse config: %v\n", err)
		os.Exit(1)
	}

	// Init logger
	_, err = logger.InitDefault(os.Stdout, logger.LoggerConfig{
		Debug:     cfg.Logger.Debug,
		AddSource: false,
		Type:      logger.LoggerType(cfg.Logger.Type),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	// Run application
	application, err := app.New(app.AppConfig{
		AppVersion:     config.AppVersion,
		MonitoringAddr: cfg.MonitoringSrv.Addr,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize application: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := application.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Runtime error: %v\n", err)
		os.Exit(1)
	}
}
