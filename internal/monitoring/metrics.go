package monitoring

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func registerMetricsRoutes(mux *http.ServeMux) {
	mux.Handle("GET /metrics", promhttp.Handler())
}
