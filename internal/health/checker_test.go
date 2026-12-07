/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/health/checker_test.go
 *
 * Description: Tests checker behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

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
/*
 * createBackend: Create a backend fixture with a parsed URL.
 * Preconditions: Test handle and valid URL are supplied.
 * Postconditions: Returns fixture or terminates the test on parsing failure.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     name (IN) - backend identity.
 *     address (IN) - backend URL text.
 * Returns: Pointer to the constructed backend fixture.
 */
func createBackend(
	t *testing.T,
	name string,
	address string,
) *backend.Backend {
	t.Helper()

	// parsedURL: parsed backend destination URL; err: error returned by the operation.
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
/*
 * testConfig: Construct the health configuration fixture.
 * Preconditions: None.
 * Postconditions: Returns health check settings.
 * Parameters: None.
 * Returns: HealthCheckConfig value with a three-second interval and one-second timeout.
 */
func testConfig() config.HealthCheckConfig {
	return config.HealthCheckConfig{
		IntervalSeconds: 3,
		TimeoutSeconds:  1,
		Path:            "/health",
	}
}

// TestHealthyBackend verifies that HTTP 200 marks a backend healthy.
/*
 * TestHealthyBackend: Verify HTTP 200 marks a backend healthy.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestHealthyBackend(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestHealthyBackend.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)
	defer server.Close()

	// b: backend under consideration.
	b := createBackend(t, "test-backend", server.URL)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// checker: backend health checker.
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if !b.Healthy.Load() {
		t.Fatal("Expected backend to be healthy")
	}
}

// TestUnhealthyBackend verifies that HTTP 503 marks a backend unhealthy.
/*
 * TestUnhealthyBackend: Verify HTTP 503 marks a backend unhealthy.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestUnhealthyBackend(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestUnhealthyBackend.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}),
	)
	defer server.Close()

	// b: backend under consideration.
	b := createBackend(t, "test-backend", server.URL)
	b.Healthy.Store(true)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// checker: backend health checker.
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected backend to be unhealthy")
	}
}

// TestBackendRecovery verifies automatic failure detection and recovery.
/*
 * TestBackendRecovery: Verify simulated failure and subsequent recovery update backend eligibility.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestBackendRecovery(t *testing.T) {
	// available: atomic simulated backend availability.
	var available atomic.Bool
	available.Store(true)

	// server: HTTP server instance.
	server := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestBackendRecovery.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if available.Load() {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}),
	)
	defer server.Close()

	// b: backend under consideration.
	b := createBackend(t, "recovery-backend", server.URL)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// checker: backend health checker.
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
/*
 * TestBackendTimeout: Verify a slow health response marks a backend unhealthy.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestBackendTimeout(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestBackendTimeout.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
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

	// b: backend under consideration.
	b := createBackend(t, "slow-backend", server.URL)
	b.Healthy.Store(true)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// checker: backend health checker.
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected timed-out backend to be unhealthy")
	}
}

// TestUnreachableBackend verifies handling of connection failures.
/*
 * TestUnreachableBackend: Verify connection failure marks a backend unhealthy.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestUnreachableBackend(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestUnreachableBackend.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	// address: listening address.
	address := server.URL

	// Shut down the server before performing the health check.
	server.Close()

	// b: backend under consideration.
	b := createBackend(t, "offline-backend", address)
	b.Healthy.Store(true)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// checker: backend health checker.
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected unreachable backend to be unhealthy")
	}
}

// TestMultipleBackends verifies that each backend is checked independently.
/*
 * TestMultipleBackends: Verify health results are maintained independently for multiple backends.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestMultipleBackends(t *testing.T) {
	// healthyServer: HTTP fixture returning healthy status.
	healthyServer := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestMultipleBackends.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)
	defer healthyServer.Close()

	// unhealthyServer: HTTP fixture returning unhealthy status.
	unhealthyServer := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestMultipleBackends.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}),
	)
	defer unhealthyServer.Close()

	// b1: first backend fixture.
	b1 := createBackend(t, "backend-1", healthyServer.URL)
	// b2: second backend fixture.
	b2 := createBackend(t, "backend-2", unhealthyServer.URL)
	// b3: third backend fixture.
	b3 := createBackend(t, "backend-3", healthyServer.URL)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b1, b2, b3})
	// checker: backend health checker.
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
/*
 * TestCheckerCancellation: Verify the checker exits promptly after context cancellation.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestCheckerCancellation(t *testing.T) {
	// pool: shared backend pool.
	pool := backend.NewPool(nil)
	// checker: backend health checker.
	checker := NewChecker(pool, testConfig())

	// ctx: context controlling cancellation; cancel: function canceling the associated context.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// done: completion notification channel.
	done := make(chan struct{})

	/*
	 * Health worker: run the checker until canceled and signal completion.
	 * Preconditions: Enclosing operation has initialized the captured state.
	 * Postconditions: Completion channel is signaled after checker exit.
	 * Parameters: None.
	 * Returns: None.
	 */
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
/*
 * TestBackendBodyTimeout: Verify a stalled health-response body marks a backend unhealthy even after HTTP 200.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestBackendBodyTimeout(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(
		/*
		 * Health fixture handler: simulate the response or delay required by TestBackendBodyTimeout.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()

			<-r.Context().Done()
		}),
	)
	defer server.Close()

	// b: backend under consideration.
	b := createBackend(t, "slow-body-backend", server.URL)
	b.Healthy.Store(true)

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// checker: backend health checker.
	checker := NewChecker(pool, testConfig())

	checker.checkAll(context.Background())

	if b.Healthy.Load() {
		t.Fatal("Expected backend with timed-out response body to be unhealthy")
	}
}
