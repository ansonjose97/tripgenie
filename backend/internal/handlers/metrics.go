package handlers

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type Metrics struct {
	RequestCount    atomic.Int64
	RequestLatency  atomic.Int64 // total latency in microseconds
	ActiveRequests  atomic.Int64
	ErrorCount      atomic.Int64
	SearchCount     atomic.Int64
	StartTime       time.Time
}

var GlobalMetrics = &Metrics{
	StartTime: time.Now(),
}

type MetricsHandler struct {
	metrics *Metrics
}

func NewMetricsHandler(metrics *Metrics) *MetricsHandler {
	return &MetricsHandler{metrics: metrics}
}

func (h *MetricsHandler) Handle(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(h.metrics.StartTime).Seconds()
	reqCount := h.metrics.RequestCount.Load()
	avgLatency := float64(0)
	if reqCount > 0 {
		avgLatency = float64(h.metrics.RequestLatency.Load()) / float64(reqCount) / 1000.0 // ms
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "# HELP tripgenie_requests_total Total number of HTTP requests.\n")
	fmt.Fprintf(w, "# TYPE tripgenie_requests_total counter\n")
	fmt.Fprintf(w, "tripgenie_requests_total %d\n\n", reqCount)

	fmt.Fprintf(w, "# HELP tripgenie_errors_total Total number of HTTP errors.\n")
	fmt.Fprintf(w, "# TYPE tripgenie_errors_total counter\n")
	fmt.Fprintf(w, "tripgenie_errors_total %d\n\n", h.metrics.ErrorCount.Load())

	fmt.Fprintf(w, "# HELP tripgenie_searches_total Total number of search requests.\n")
	fmt.Fprintf(w, "# TYPE tripgenie_searches_total counter\n")
	fmt.Fprintf(w, "tripgenie_searches_total %d\n\n", h.metrics.SearchCount.Load())

	fmt.Fprintf(w, "# HELP tripgenie_active_requests Current active requests.\n")
	fmt.Fprintf(w, "# TYPE tripgenie_active_requests gauge\n")
	fmt.Fprintf(w, "tripgenie_active_requests %d\n\n", h.metrics.ActiveRequests.Load())

	fmt.Fprintf(w, "# HELP tripgenie_avg_latency_ms Average request latency in milliseconds.\n")
	fmt.Fprintf(w, "# TYPE tripgenie_avg_latency_ms gauge\n")
	fmt.Fprintf(w, "tripgenie_avg_latency_ms %.2f\n\n", avgLatency)

	fmt.Fprintf(w, "# HELP tripgenie_uptime_seconds Time since server start.\n")
	fmt.Fprintf(w, "# TYPE tripgenie_uptime_seconds gauge\n")
	fmt.Fprintf(w, "tripgenie_uptime_seconds %.2f\n", uptime)
}
