package monitoring

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	readyzTimeout = 2 * time.Second
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type NamedPinger struct {
	Name   string
	Pinger Pinger
}

type healthHandler struct {
	log        *slog.Logger
	appVersion string
	pingers    []NamedPinger
	startedAt  time.Time
}

type healthzResponse struct {
	Uptime  int64  `json:"uptime"`
	Version string `json:"version"`
}

func newHealthHandler(log *slog.Logger, appVersion string, pingers ...NamedPinger) *healthHandler {
	return &healthHandler{
		log:        log,
		appVersion: appVersion,
		pingers:    pingers,
		startedAt:  time.Now(),
	}
}

func registerHealthRoutes(mux *http.ServeMux, h *healthHandler) {
	mux.HandleFunc("GET /healthz", h.handleHealthz)
	mux.HandleFunc("GET /readyz", h.handleReadyz)
}

func (h *healthHandler) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(healthzResponse{
		Uptime:  int64(time.Since(h.startedAt).Seconds()),
		Version: h.appVersion,
	})
}

func (h *healthHandler) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyzTimeout)
	defer cancel()

	// TODO: Change format to JSON if needed (ask DevOps team)
	for _, p := range h.pingers {
		if err := p.Pinger.Ping(ctx); err != nil {
			h.log.Warn("Readiness check failed", "dependency", p.Name, "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprintf(w, "not ready: %s: %v", p.Name, err)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready"))
}
