package monitoring

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const (
	readHeaderTimeout = 2 * time.Second
	readTimeout       = 5 * time.Second
	writeTimeout      = 15 * time.Second
	idleTimeout       = 60 * time.Second
)

type Server struct {
	log    *slog.Logger
	server *http.Server
}

func New(addr string, appVersion string, pingers ...NamedPinger) (*Server, error) {
	log := slog.Default().With("component", "monitoring")

	if err := validatePingers(pingers); err != nil {
		return nil, fmt.Errorf("validate pingers: %w", err)
	}

	s := &Server{
		log: log,
	}

	mux := http.NewServeMux()
	registerHealthRoutes(mux, newHealthHandler(log, appVersion, pingers...))
	registerMetricsRoutes(mux)

	s.server = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	return s, nil
}

func (s *Server) Run() error {
	s.log.Info("Monitoring server starting", "addr", s.server.Addr)

	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("monitoring server: %w", err)
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("Shutting down monitoring server")

	if err := s.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown monitoring server: %w", err)
	}

	s.log.Info("Monitoring server shutdown completed")
	return nil
}

func validatePingers(pingers []NamedPinger) error {
	seen := make(map[string]struct{}, len(pingers))

	for i, p := range pingers {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return fmt.Errorf("pinger[%d]: empty name", i)
		}
		if p.Pinger == nil {
			return fmt.Errorf("pinger[%d] %q: nil pinger", i, name)
		}
		if _, ok := seen[name]; ok {
			return fmt.Errorf("pinger[%d] %q: duplicate name", i, name)
		}

		seen[name] = struct{}{}
	}

	return nil
}
