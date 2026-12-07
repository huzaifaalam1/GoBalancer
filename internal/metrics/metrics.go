/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/metrics/metrics.go
 *
 * Description: Aggregates atomic backend snapshots into a JSON HTTP monitoring response.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: Snapshots are individually atomic rather than globally simultaneous; rejected unassigned requests are not included.
 */

package metrics

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"gobalance/internal/backend"
)

// Metrics provides monitoring statistics for the load balancer.
/*
 * Metrics: Owns the shared pool, algorithm label and start time for monitoring.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: metrics. Dependencies (file): encoding/json, log, net/http, time, gobalance/internal/backend.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewMetrics.
 * Methods: collect, ServeHTTP.
 */
type Metrics struct {
	pool      *backend.Pool // shared backend pool.
	algorithm string        // routing algorithm name.
	startedAt time.Time     // monitoring start time.
}

// StatsResponse represents the JSON returned by the metrics API.
/*
 * StatsResponse: Carries aggregate and per-backend JSON metrics.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: metrics. Dependencies (file): encoding/json, log, net/http, time, gobalance/internal/backend.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: none.
 */
type StatsResponse struct {
	Algorithm         string                 `json:"algorithm"`          // configured routing algorithm.
	UptimeSeconds     int64                  `json:"uptime_seconds"`     // elapsed monitoring uptime in seconds.
	TotalBackends     int                    `json:"total_backends"`     // number of configured backends.
	HealthyBackends   int                    `json:"healthy_backends"`   // number of healthy backends.
	UnhealthyBackends int                    `json:"unhealthy_backends"` // number of unhealthy backends.
	TotalRequests     uint64                 `json:"total_requests"`     // cumulative assigned request count.
	ActiveRequests    int64                  `json:"active_requests"`    // current in-flight request count.
	FailedRequests    uint64                 `json:"failed_requests"`    // cumulative recorded forwarding errors.
	Timestamp         time.Time              `json:"timestamp"`          // UTC observation time.
	Backends          []backend.BackendStats `json:"backends"`           // per-backend entries or statistics.
}

// NewMetrics creates a metrics handler.
/*
 * NewMetrics: Create a metrics handler and record its start time.
 * Preconditions: Pool is initialized.
 * Postconditions: Handler shares the supplied pool.
 * Parameters:
 *     pool (IN) - shared backend pool.
 *     algorithm (IN) - configured routing algorithm name.
 * Returns: Pointer to the initialized Metrics handler.
 */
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
/*
 * collect: Aggregate backend snapshots and compute monitoring uptime.
 * Preconditions: Metrics handler is initialized.
 * Postconditions: Returns current aggregate and per-backend statistics.
 * Parameters:
 *     m (IN) - receiver providing method state.
 * Returns: StatsResponse containing uptime, health counts, request totals and individual backend snapshots.
 */
func (m *Metrics) collect() StatsResponse {
	// backends: backend slice.
	backends := m.pool.Snapshot()

	// stats: observed or accumulated backend statistics.
	stats := StatsResponse{
		Algorithm:     m.algorithm,
		UptimeSeconds: int64(time.Since(m.startedAt).Seconds()),
		TotalBackends: len(backends),
		Timestamp:     time.Now().UTC(),
		Backends:      backends,
	}

	// b: backend under consideration.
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
/*
 * ServeHTTP: Return current metrics as JSON for GET requests; reject other methods.
 * Preconditions: Receiver, request and response writer are initialized.
 * Postconditions: Writes a non-cacheable JSON response or HTTP 405.
 * Parameters:
 *     m (IN/OUT) - receiver providing method state.
 *     w (OUT) - HTTP response writer receiving headers and body.
 *     r (IN) - incoming HTTP request.
 * Returns: None.
 */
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
	// stats: observed or accumulated backend statistics.
	stats := m.collect()

	// Prevent browsers from caching outdated metrics.
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	w.WriteHeader(http.StatusOK)

	// encoder: JSON response encoder.
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	// err: error returned by the operation.
	if err := encoder.Encode(stats); err != nil {
		log.Printf("[METRICS] Failed to encode statistics: %v", err)
	}
}
