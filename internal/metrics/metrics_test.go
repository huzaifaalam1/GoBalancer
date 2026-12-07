/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/metrics/metrics_test.go
 *
 * Description: Tests metrics behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package metrics

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"gobalance/internal/backend"
)

// createTestBackend creates a backend with predefined statistics.
/*
 * createTestBackend: Create a backend fixture for the current test.
 * Preconditions: Test handle and fixture values are supplied.
 * Postconditions: Returns initialized fixture or fails the test.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     name (IN) - backend identity.
 *     address (IN) - backend URL text.
 *     healthy (IN) - desired availability state.
 *     total (IN) - assigned request count.
 *     active (IN) - active request count.
 *     failed (IN) - failed request count.
 * Returns: Pointer to the constructed backend fixture.
 */
func createTestBackend(
	t *testing.T,
	name string,
	address string,
	healthy bool,
	total uint64,
	active int64,
	failed uint64,
) *backend.Backend {
	t.Helper()

	// parsedURL: parsed backend destination URL; err: error returned by the operation.
	parsedURL, err := url.Parse(address)

	if err != nil {
		t.Fatalf("Failed to parse URL: %v", err)
	}

	// b: backend under consideration.
	b := &backend.Backend{
		Name:   name,
		URL:    parsedURL,
		Weight: 1,
	}

	b.Healthy.Store(healthy)
	b.TotalRequests.Store(total)
	b.ActiveRequests.Store(active)
	b.FailedRequests.Store(failed)

	return b
}

// TestMetricsAggregation verifies the combined backend statistics.
/*
 * TestMetricsAggregation: Verify aggregate counters and healthy/unhealthy totals match backend fixtures.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestMetricsAggregation(t *testing.T) {
	// b1: first backend fixture.
	b1 := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 400, 5, 0,
	)

	// b2: second backend fixture.
	b2 := createTestBackend(
		t, "backend-2", "http://localhost:8082",
		false, 200, 0, 3,
	)

	// b3: third backend fixture.
	b3 := createTestBackend(
		t, "backend-3", "http://localhost:8083",
		true, 100, 2, 0,
	)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b1, b2, b3})
	// m: metrics handler used by the test.
	m := NewMetrics(pool, "round-robin")

	// stats: observed or accumulated backend statistics.
	stats := m.collect()

	if stats.TotalBackends != 3 {
		t.Errorf("Expected 3 backends, got %d", stats.TotalBackends)
	}

	if stats.HealthyBackends != 2 {
		t.Errorf("Expected 2 healthy backends, got %d",
			stats.HealthyBackends)
	}

	if stats.UnhealthyBackends != 1 {
		t.Errorf("Expected 1 unhealthy backend, got %d",
			stats.UnhealthyBackends)
	}

	if stats.TotalRequests != 700 {
		t.Errorf("Expected 700 requests, got %d", stats.TotalRequests)
	}

	if stats.ActiveRequests != 7 {
		t.Errorf("Expected 7 active requests, got %d",
			stats.ActiveRequests)
	}

	if stats.FailedRequests != 3 {
		t.Errorf("Expected 3 failed requests, got %d",
			stats.FailedRequests)
	}

	if stats.Algorithm != "round-robin" {
		t.Errorf("Unexpected algorithm: %s", stats.Algorithm)
	}

	if len(stats.Backends) != 3 {
		t.Error("Expected three individual backend snapshots")
	}
}

// TestMetricsHTTPResponse verifies the HTTP and JSON response.
/*
 * TestMetricsHTTPResponse: Verify the HTTP handler returns the expected JSON metrics response.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestMetricsHTTPResponse(t *testing.T) {
	// b: backend under consideration.
	b := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 50, 2, 1,
	)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// m: metrics handler used by the test.
	m := NewMetrics(pool, "round-robin")

	// req: HTTP request.
	req := httptest.NewRequest(
		http.MethodGet,
		"/admin/stats",
		nil,
	)

	// recorder: HTTP response recorder.
	recorder := httptest.NewRecorder()

	m.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected HTTP 200, got %d", recorder.Code)
	}

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Error("Expected application/json content type")
	}

	if recorder.Header().Get("Cache-Control") != "no-store" {
		t.Error("Expected no-store cache control")
	}

	// stats: observed or accumulated backend statistics.
	var stats StatsResponse

	// err: error returned by the operation.
	if err := json.Unmarshal(recorder.Body.Bytes(), &stats); err != nil {
		t.Fatalf("Invalid JSON response: %v", err)
	}

	if stats.TotalRequests != 50 {
		t.Errorf("Expected 50 requests, got %d", stats.TotalRequests)
	}

	if stats.HealthyBackends != 1 {
		t.Errorf("Expected 1 healthy backend, got %d",
			stats.HealthyBackends)
	}
}

// TestMetricsMethodNotAllowed verifies unsupported HTTP methods.
/*
 * TestMetricsMethodNotAllowed: Verify a non-GET request is rejected.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestMetricsMethodNotAllowed(t *testing.T) {
	// pool: shared backend pool.
	pool := backend.NewPool(nil)
	// m: metrics handler used by the test.
	m := NewMetrics(pool, "round-robin")

	// req: HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/stats",
		nil,
	)

	// recorder: HTTP response recorder.
	recorder := httptest.NewRecorder()

	m.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected HTTP 405, got %d", recorder.Code)
	}

	if recorder.Header().Get("Allow") != http.MethodGet {
		t.Error("Expected Allow header to contain GET")
	}
}

// TestMetricsEmptyPool verifies behavior when no backends exist.
/*
 * TestMetricsEmptyPool: Verify an empty pool produces zero backend and request counts.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestMetricsEmptyPool(t *testing.T) {
	// pool: shared backend pool.
	pool := backend.NewPool(nil)
	// m: metrics handler used by the test.
	m := NewMetrics(pool, "round-robin")

	// stats: observed or accumulated backend statistics.
	stats := m.collect()

	if stats.TotalBackends != 0 ||
		stats.HealthyBackends != 0 ||
		stats.UnhealthyBackends != 0 ||
		stats.TotalRequests != 0 ||
		stats.ActiveRequests != 0 ||
		stats.FailedRequests != 0 {
		t.Error("Expected all counts to be zero")
	}
}

// TestMetricsLiveUpdates verifies that metrics are not stale.
/*
 * TestMetricsLiveUpdates: Verify updated counters are reflected in later metrics responses.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestMetricsLiveUpdates(t *testing.T) {
	// b: backend under consideration.
	b := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 10, 0, 0,
	)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// m: metrics handler used by the test.
	m := NewMetrics(pool, "round-robin")

	// initialStats: baseline metrics before the operation.
	initialStats := m.collect()

	if initialStats.TotalRequests != 10 {
		t.Fatal("Expected initial request count of 10")
	}

	b.TotalRequests.Add(5)
	pool.SetHealth(b, false)

	// updatedStats: metrics after the tested operation.
	updatedStats := m.collect()

	if updatedStats.TotalRequests != 15 {
		t.Errorf("Expected updated request count of 15, got %d",
			updatedStats.TotalRequests)
	}

	if updatedStats.HealthyBackends != 0 {
		t.Error("Expected backend to be unhealthy")
	}
}

// TestMetricsConcurrentAccess checks metrics collection while counters change.
/*
 * TestMetricsConcurrentAccess: Exercise concurrent metrics access to shared state.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestMetricsConcurrentAccess(t *testing.T) {
	// b: backend under consideration.
	b := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 0, 0, 0,
	)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// m: metrics handler used by the test.
	m := NewMetrics(pool, "round-robin")

	// wg: wait group tracking concurrent workers.
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)

		/*
		 * Metrics worker: exercise the shared monitoring state concurrently.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Worker completion is signaled.
		 * Parameters: None.
		 * Returns: None.
		 */
		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				b.TotalRequests.Add(1)
				m.collect()
			}
		}()
	}

	wg.Wait()

	// stats: observed or accumulated backend statistics.
	stats := m.collect()

	if stats.TotalRequests != 1000 {
		t.Errorf("Expected 1000 requests, got %d",
			stats.TotalRequests)
	}
}
