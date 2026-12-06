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

	parsedURL, err := url.Parse(address)

	if err != nil {
		t.Fatalf("Failed to parse URL: %v", err)
	}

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
func TestMetricsAggregation(t *testing.T) {
	b1 := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 400, 5, 0,
	)

	b2 := createTestBackend(
		t, "backend-2", "http://localhost:8082",
		false, 200, 0, 3,
	)

	b3 := createTestBackend(
		t, "backend-3", "http://localhost:8083",
		true, 100, 2, 0,
	)

	pool := backend.NewPool([]*backend.Backend{b1, b2, b3})
	m := NewMetrics(pool, "round-robin")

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
func TestMetricsHTTPResponse(t *testing.T) {
	b := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 50, 2, 1,
	)

	pool := backend.NewPool([]*backend.Backend{b})
	m := NewMetrics(pool, "round-robin")

	req := httptest.NewRequest(
		http.MethodGet,
		"/admin/stats",
		nil,
	)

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

	var stats StatsResponse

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
func TestMetricsMethodNotAllowed(t *testing.T) {
	pool := backend.NewPool(nil)
	m := NewMetrics(pool, "round-robin")

	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/stats",
		nil,
	)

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
func TestMetricsEmptyPool(t *testing.T) {
	pool := backend.NewPool(nil)
	m := NewMetrics(pool, "round-robin")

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
func TestMetricsLiveUpdates(t *testing.T) {
	b := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 10, 0, 0,
	)

	pool := backend.NewPool([]*backend.Backend{b})
	m := NewMetrics(pool, "round-robin")

	initialStats := m.collect()

	if initialStats.TotalRequests != 10 {
		t.Fatal("Expected initial request count of 10")
	}

	b.TotalRequests.Add(5)
	pool.SetHealth(b, false)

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
func TestMetricsConcurrentAccess(t *testing.T) {
	b := createTestBackend(
		t, "backend-1", "http://localhost:8081",
		true, 0, 0, 0,
	)

	pool := backend.NewPool([]*backend.Backend{b})
	m := NewMetrics(pool, "round-robin")

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				b.TotalRequests.Add(1)
				m.collect()
			}
		}()
	}

	wg.Wait()

	stats := m.collect()

	if stats.TotalRequests != 1000 {
		t.Errorf("Expected 1000 requests, got %d",
			stats.TotalRequests)
	}
}
