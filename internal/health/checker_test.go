package health

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"gobalance/internal/backend"
	"gobalance/internal/config"
)

// createBackend creates a backend for testing.
func createBackend(
	t *testing.T,
	name string,
	address string,
) *backend.Backend {
	t.Helper()

	parsedURL, err := url.Parse(address)

	if err != nil {
		t.Fatalf("Failed to parse backend URL: %v", err)
	}

	return &backend.Backend{
		Name:   name,
		URL:    parsedURL,
		Weight: 1,
	}
}

// testConfig returns the health-check configuration used in tests.
func testConfig() config.HealthCheckConfig {
	return config.HealthCheckConfig{
		IntervalSeconds: 3,
		TimeoutSeconds:  1,
		Path:            "/health",
	}
}

// TestHealthyBackend verifies that HTTP 200 marks a backend healthy.
func TestHealthyBackend(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)
	defer server.Close()

	b := createBackend(t, "test-backend", server.URL)

	pool := backend.NewPool([]*backend.Backend{b})
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if !b.Healthy.Load() {
		t.Fatal("Expected backend to be healthy")
	}
}

// TestUnhealthyBackend verifies that HTTP 503 marks a backend unhealthy.
func TestUnhealthyBackend(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}),
	)
	defer server.Close()

	b := createBackend(t, "test-backend", server.URL)
	b.Healthy.Store(true)

	pool := backend.NewPool([]*backend.Backend{b})
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected backend to be unhealthy")
	}
}

// TestBackendRecovery verifies automatic failure detection and recovery.
func TestBackendRecovery(t *testing.T) {
	var available atomic.Bool
	available.Store(true)

	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if available.Load() {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}),
	)
	defer server.Close()

	b := createBackend(t, "recovery-backend", server.URL)

	pool := backend.NewPool([]*backend.Backend{b})
	checker := NewChecker(pool, testConfig())

	// Backend starts healthy.
	checker.checkAll(context.Background())

	if !b.Healthy.Load() {
		t.Fatal("Expected backend to initially be healthy")
	}

	// Simulate failure.
	available.Store(false)
	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected backend to become unhealthy")
	}

	// Simulate recovery.
	available.Store(true)
	checker.checkAll(context.Background())

	if !b.Healthy.Load() {
		t.Fatal("Expected backend to recover")
	}
}

// TestBackendTimeout verifies that slow responses mark a backend unhealthy.
func TestBackendTimeout(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(2 * time.Second):
				w.WriteHeader(http.StatusOK)
			case <-r.Context().Done():
				return
			}
		}),
	)
	defer server.Close()

	b := createBackend(t, "slow-backend", server.URL)
	b.Healthy.Store(true)

	pool := backend.NewPool([]*backend.Backend{b})
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected timed-out backend to be unhealthy")
	}
}

// TestUnreachableBackend verifies handling of connection failures.
func TestUnreachableBackend(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	address := server.URL

	// Shut down the server before performing the health check.
	server.Close()

	b := createBackend(t, "offline-backend", address)
	b.Healthy.Store(true)

	pool := backend.NewPool([]*backend.Backend{b})
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected unreachable backend to be unhealthy")
	}
}

// TestMultipleBackends verifies that each backend is checked independently.
func TestMultipleBackends(t *testing.T) {
	healthyServer := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)
	defer healthyServer.Close()

	unhealthyServer := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}),
	)
	defer unhealthyServer.Close()

	b1 := createBackend(t, "backend-1", healthyServer.URL)
	b2 := createBackend(t, "backend-2", unhealthyServer.URL)
	b3 := createBackend(t, "backend-3", healthyServer.URL)

	pool := backend.NewPool([]*backend.Backend{b1, b2, b3})
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if !b1.Healthy.Load() {
		t.Error("Expected backend-1 to be healthy")
	}

	if b2.Healthy.Load() {
		t.Error("Expected backend-2 to be unhealthy")
	}

	if !b3.Healthy.Load() {
		t.Error("Expected backend-3 to be healthy")
	}
}

// TestCheckerCancellation verifies graceful shutdown.
func TestCheckerCancellation(t *testing.T) {
	pool := backend.NewPool(nil)
	checker := NewChecker(pool, testConfig())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})

	go func() {
		checker.Run(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
		// Checker stopped successfully.

	case <-time.After(2 * time.Second):
		t.Fatal("Health checker did not stop after cancellation")
	}
}

// TestBackendBodyTimeout verifies that a stalled response body
// marks a backend unhealthy even after receiving HTTP 200.
func TestBackendBodyTimeout(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()

			<-r.Context().Done()
		}),
	)
	defer server.Close()

	b := createBackend(t, "slow-body-backend", server.URL)
	b.Healthy.Store(true)

	pool := backend.NewPool([]*backend.Backend{b})
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected backend with timed-out response body to be unhealthy")
	}
}
