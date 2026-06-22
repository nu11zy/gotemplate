package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
)

type LoggerType string

const (
	LoggerTypeText LoggerType = "text"
	LoggerTypeJSON LoggerType = "json"
)

type LoggerConfig struct {
	Debug     bool
	AddSource bool
	Type      LoggerType
}

func NewLogger(w io.Writer, cfg LoggerConfig) (*slog.Logger, error) {
	var level slog.Level
	if cfg.Debug {
		level = slog.LevelDebug
	}

	var handler slog.Handler

	switch cfg.Type {
	case LoggerTypeJSON:
		handler = slog.NewJSONHandler(w, &slog.HandlerOptions{
			Level:     level,
			AddSource: cfg.AddSource,
		})
	case LoggerTypeText:
		noColor := true

		if f, ok := w.(*os.File); ok {
			noColor = !isatty.IsTerminal(f.Fd())
		}

		handler = tint.NewHandler(w, &tint.Options{
			Level:      level,
			TimeFormat: time.TimeOnly,
			AddSource:  cfg.AddSource,
			NoColor:    noColor,
			ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
				if attr.Key == slog.SourceKey {
					return tint.Attr(7, attr)
				}
				if attr.Value.Kind() == slog.KindAny {
					if _, ok := attr.Value.Any().(error); ok {
						return tint.Attr(1, attr)
					}
				}
				return attr
			},
		})
	default:
		return nil, fmt.Errorf("unknown logger type: %#q", cfg.Type)
	}

	return slog.New(handler), nil
}

func InitDefault(w io.Writer, cfg LoggerConfig) (*slog.Logger, error) {
	logger, err := NewLogger(w, cfg)
	if err != nil {
		return nil, err
	}

	slog.SetDefault(logger)

	return logger, nil
}
