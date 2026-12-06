package metrics

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"gobalance/internal/backend"
)

// Metrics provides monitoring statistics for the load balancer.
type Metrics struct {
	pool      *backend.Pool
	algorithm string
	startedAt time.Time
}

// StatsResponse represents the JSON returned by the metrics API.
type StatsResponse struct {
	Algorithm         string                 `json:"algorithm"`
	UptimeSeconds     int64                  `json:"uptime_seconds"`
	TotalBackends     int                    `json:"total_backends"`
	HealthyBackends   int                    `json:"healthy_backends"`
	UnhealthyBackends int                    `json:"unhealthy_backends"`
	TotalRequests     uint64                 `json:"total_requests"`
	ActiveRequests    int64                  `json:"active_requests"`
	FailedRequests    uint64                 `json:"failed_requests"`
	Timestamp         time.Time              `json:"timestamp"`
	Backends          []backend.BackendStats `json:"backends"`
}

// NewMetrics creates a metrics handler.
func NewMetrics(
	pool *backend.Pool,
	algorithm string,
) *Metrics {
	return &Metrics{
		pool:      pool,
		algorithm: algorithm,
		startedAt: time.Now(),
	}
}

// collect retrieves and aggregates backend statistics.
func (m *Metrics) collect() StatsResponse {
	backends := m.pool.Snapshot()

	stats := StatsResponse{
		Algorithm:     m.algorithm,
		UptimeSeconds: int64(time.Since(m.startedAt).Seconds()),
		TotalBackends: len(backends),
		Timestamp:     time.Now().UTC(),
		Backends:      backends,
	}

	for _, b := range backends {
		if b.Healthy {
			stats.HealthyBackends++
		} else {
			stats.UnhealthyBackends++
		}

		stats.TotalRequests += b.TotalRequests
		stats.ActiveRequests += b.ActiveRequests
		stats.FailedRequests += b.FailedRequests
	}

	return stats
}

// ServeHTTP returns the current statistics as JSON.
func (m *Metrics) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Only GET requests are supported.
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	// Retrieve the latest statistics.
	stats := m.collect()

	// Prevent browsers from caching outdated metrics.
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	w.WriteHeader(http.StatusOK)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(stats); err != nil {
		log.Printf("[METRICS] Failed to encode statistics: %v", err)
	}
}
