/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/balancer_test.go
 *
 * Description: Tests balancer behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gobalance/internal/backend"
)

/*
 * createTestBackend: Create a backend fixture for the current test.
 * Preconditions: Test handle and fixture values are supplied.
 * Postconditions: Returns initialized fixture or fails the test.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     name (IN) - backend identity.
 * Returns: Pointer to the constructed backend fixture.
 */
func createTestBackend(
	t *testing.T,
	name string,
) *backend.Backend {
	t.Helper()

	// server: HTTP server instance.
	server := httptest.NewServer(
		/*
		 * Backend fixture handler: return the response required by the test.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			fmt.Fprint(w, name)
		}),
	)

	t.Cleanup(server.Close)

	// b: backend under consideration; err: error returned by the operation.
	b, err := backend.NewBackend(name, server.URL, 1)

	if err != nil {
		t.Fatalf("failed to create backend: %v", err)
	}

	return b
}

/*
 * TestBalancerRoundRobin: Verify HTTP forwarding follows the expected round-robin order.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestBalancerRoundRobin(t *testing.T) {
	// backends: backend slice.
	backends := []*backend.Backend{
		createTestBackend(t, "backend-1"),
		createTestBackend(t, "backend-2"),
		createTestBackend(t, "backend-3"),
	}

	// pool: shared backend pool.
	pool := backend.NewPool(backends)
	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewRoundRobin())

	// expected: expected result for comparison.
	expected := []string{
		"backend-1",
		"backend-2",
		"backend-3",
		"backend-1",
		"backend-2",
		"backend-3",
	}

	// name: backend or test case name.
	for i, name := range expected {
		// req: HTTP request.
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		// rec: HTTP response recorder.
		rec := httptest.NewRecorder()

		lb.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf(
				"request %d: expected 200, got %d",
				i+1,
				rec.Code,
			)
		}

		if rec.Body.String() != name {
			t.Errorf(
				"request %d: expected %s, got %s",
				i+1,
				name,
				rec.Body.String(),
			)
		}
	}
}

/*
 * TestBalancerNoHealthyBackends: Verify HTTP 503 is returned when no backend is eligible.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestBalancerNoHealthyBackends(t *testing.T) {
	// b: backend under consideration.
	b := createTestBackend(t, "backend-1")

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	pool.SetHealth(b, false)

	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewRoundRobin())

	// req: HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// rec: HTTP response recorder.
	rec := httptest.NewRecorder()

	lb.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", rec.Code)
	}
}

/*
 * TestBalancerRequestCounters: Verify assigned, active and failed request accounting after successful forwarding.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestBalancerRequestCounters(t *testing.T) {
	// b: backend under consideration.
	b := createTestBackend(t, "backend-1")

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewRoundRobin())

	for i := 0; i < 5; i++ {
		// req: HTTP request.
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		// rec: HTTP response recorder.
		rec := httptest.NewRecorder()

		lb.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	}

	if b.TotalRequests.Load() != 5 {
		t.Errorf(
			"expected 5 total requests, got %d",
			b.TotalRequests.Load(),
		)
	}

	if b.ActiveRequests.Load() != 0 {
		t.Errorf(
			"expected 0 active requests, got %d",
			b.ActiveRequests.Load(),
		)
	}

	if b.FailedRequests.Load() != 0 {
		t.Error("expected no failed requests")
	}
}

/*
 * TestBalancerFailedRequestCounters: Verify a failed proxy request is counted and its active slot released.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestBalancerFailedRequestCounters(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(http.HandlerFunc(
		/*
		 * Backend fixture handler: return the response required by the test.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))

	// target: parsed backend destination.
	target := server.URL
	server.Close()

	// b: backend under consideration; err: error returned by the operation.
	b, err := backend.NewBackend("failed-backend", target, 1)
	if err != nil {
		t.Fatal(err)
	}

	// pool: shared backend pool.
	pool := backend.NewPool([]*backend.Backend{b})
	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewRoundRobin())

	// req: HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// rec: HTTP response recorder.
	rec := httptest.NewRecorder()

	lb.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("expected 502, got %d", rec.Code)
	}

	if b.ActiveRequests.Load() != 0 {
		t.Error("active request counter was not released")
	}

	if b.TotalRequests.Load() != 1 {
		t.Error("expected one total request")
	}

	if b.FailedRequests.Load() != 1 {
		t.Error("expected one failed request")
	}
}
