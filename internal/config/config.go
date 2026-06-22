package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

var AppVersion = "0.0.0"

type Config struct {
	Logger        Logger
	MonitoringSrv MonitoringServer
	// PostgreSQL    PostgreSQL
}

type Logger struct {
	Type  string `env:"LOGGER_TYPE" envDefault:"text" validate:"oneof=text json"`
	Debug bool   `env:"LOGGER_DEBUG" envDefault:"false"`
}

type MonitoringServer struct {
	Addr string `env:"MONITORING_ADDR" envDefault:":9090" validate:"required,hostname_port"`
}

// type PostgreSQL struct {
// 	Addrs          []string `env:"PG_ADDRS" validate:"required,min=1,dive,hostname_port"`
// 	Username       string   `env:"PG_USER" validate:"required"`
// 	Password       string   `env:"PG_PASSWORD" validate:"required"`
// 	Database       string   `env:"PG_DB" validate:"required"`
// 	Migrate        bool     `env:"PG_MIGRATE" envDefault:"true"`
// 	MigrationTable string   `env:"PG_MIGRATION_TABLE" envDefault:"schema_migrations" validate:"required"`
// }

func Load() (Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}

	if err := validateConfig(cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
