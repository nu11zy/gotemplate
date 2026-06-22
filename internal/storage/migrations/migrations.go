package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/pressly/goose/v3"
)

type Options struct {
	Dialect   goose.Dialect
	FS        fs.FS
	TableName string
	Logger    *slog.Logger
}

func Up(ctx context.Context, db *sql.DB, opts Options) error {
	if db == nil {
		return fmt.Errorf("database is required")
	}
	if opts.FS == nil {
		return fmt.Errorf("migrations FS is required")
	}
	if opts.Dialect == "" {
		return fmt.Errorf("dialect is required")
	}

	log := opts.Logger
	if log == nil {
		log = slog.Default().With("component", "migrations")
	}

	providerOptions := []goose.ProviderOption{
		goose.WithSlog(log),
	}
	if opts.TableName != "" {
		providerOptions = append(providerOptions, goose.WithTableName(opts.TableName))
	}

	provider, err := goose.NewProvider(opts.Dialect, db, opts.FS, providerOptions...)
	if err != nil {
		return fmt.Errorf("create goose provider: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("run goose migrations: %w", err)
	}

	return nil
}
