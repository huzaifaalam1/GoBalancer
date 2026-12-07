/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: tests/integration_test.go
 *
 * Description: Exercises routing, health transitions, outages and forwarding using in-process HTTP test servers.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gobalance/internal/backend"
	"gobalance/internal/balancer"
	"gobalance/internal/config"
	"gobalance/internal/health"
	"gobalance/internal/metrics"
)

/*
 * testSystem: Owns in-process HTTP fixtures and synchronization gates used by integration tests.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: tests. Dependencies (file): context, encoding/json, fmt, io, net/http, net/http/httptest, strings, sync, sync/atomic, testing, time, gobalance/internal/backend, gobalance/internal/balancer, gobalance/internal/config, gobalance/internal/health, gobalance/internal/metrics.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: request, stats, waitForHealthy.
 */
type testSystem struct {
	proxy     *httptest.Server // test reverse proxy server.
	admin     *httptest.Server // test metrics server.
	client    *http.Client     // HTTP client.
	available [3]atomic.Bool   // per-backend simulated availability flags.
	started   chan string      // channel reporting held request starts.
	release   func()           // callback releasing held requests.
}

/*
 * newTestSystem: Create in-process backend, proxy and admin servers and start health checks.
 * Preconditions: Test handle and initialized strategy are supplied.
 * Postconditions: Three healthy backends are available; cleanup is registered.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     strategy (IN) - routing strategy.
 *     algorithm (IN) - configured routing algorithm name.
 * Returns: Pointer to the initialized integration-test fixture.
 */
func newTestSystem(
	t *testing.T,
	strategy balancer.Strategy,
	algorithm string,
) *testSystem {
	t.Helper()

	// system: in-process integration test fixture.
	system := &testSystem{
		started: make(chan string, 3),
	}

	// gate: channel controlling release of held requests.
	gate := make(chan struct{})
	// once: guard ensuring release runs only once.
	var once sync.Once

	/*
	 * Release callback: open the held-request gate once.
	 * Preconditions: Enclosing operation has initialized the captured state.
	 * Postconditions: Held requests can complete.
	 * Parameters: None.
	 * Returns: None.
	 */
	system.release = func() {
		/*
		 * One-time callback: close the held-request gate.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Gate is closed.
		 * Parameters: None.
		 * Returns: None.
		 */
		once.Do(func() {
			close(gate)
		})
	}

	// weights: configured relative backend weights.
	weights := []int{4, 2, 1}
	// backends: backend slice.
	backends := make([]*backend.Backend, 0, 3)

	for i, weight := range weights {
		// name: backend or test case name.
		name := fmt.Sprintf("backend-%d", i+1)
		system.available[i].Store(true)

		// server: HTTP server instance.
		server := httptest.NewServer(
			/*
			 * Backend fixture handler: implement controllable health, held work, echo and identity responses.
			 * Preconditions: HTTP server supplies a valid request and response writer.
			 * Postconditions: Writes the fixture response unless request cancellation ends processing.
			 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
			 * Returns: None.
			 */
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/health":
					if !system.available[i].Load() {
						w.WriteHeader(http.StatusServiceUnavailable)
						return
					}

					w.WriteHeader(http.StatusOK)

				case "/hold":
					system.started <- name

					select {
					case <-gate:
						fmt.Fprint(w, name)

					case <-r.Context().Done():
						return
					}

				case "/echo":
					w.Header().Set(
						"X-Test-Header",
						r.Header.Get("X-Test-Header"),
					)
					io.Copy(w, r.Body)

				default:
					fmt.Fprint(w, name)
				}
			}),
		)

		t.Cleanup(server.Close)

		// b: backend under consideration; err: error returned by the operation.
		b, err := backend.NewBackend(name, server.URL, weight)
		if err != nil {
			t.Fatal(err)
		}

		b.Healthy.Store(false)
		backends = append(backends, b)
	}

	// pool: shared backend pool.
	pool := backend.NewPool(backends)

	// lb: load balancer HTTP handler.
	lb := balancer.NewBalancer(pool, strategy)
	// collector: metrics handler.
	collector := metrics.NewMetrics(pool, algorithm)

	system.proxy = httptest.NewServer(lb)
	t.Cleanup(system.proxy.Close)

	// mux: HTTP route multiplexer.
	mux := http.NewServeMux()
	mux.Handle("/admin/stats", collector)

	system.admin = httptest.NewServer(mux)
	t.Cleanup(system.admin.Close)

	system.client = system.proxy.Client()
	system.client.Timeout = 5 * time.Second

	t.Cleanup(system.release)

	// checker: backend health checker.
	checker := health.NewChecker(pool, config.HealthCheckConfig{
		IntervalSeconds: 1,
		TimeoutSeconds:  1,
		Path:            "/health",
	})

	// ctx: context controlling cancellation; cancel: function canceling the associated context.
	ctx, cancel := context.WithCancel(context.Background())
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
		defer close(done)
		checker.Run(ctx)
	}()

	/*
	 * Cleanup callback: cancel health checks and wait for completion.
	 * Preconditions: Enclosing operation has initialized the captured state.
	 * Postconditions: Checker has exited.
	 * Parameters: None.
	 * Returns: None.
	 */
	t.Cleanup(func() {
		cancel()
		<-done
	})

	system.waitForHealthy(t, 3)

	return system
}

/*
 * request: Send a GET request through the test proxy and read its body.
 * Preconditions: Test system is initialized; path is valid.
 * Postconditions: Response body is closed or test fails.
 * Parameters:
 *     s (IN) - receiver providing method state.
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     path (IN) - file path or HTTP request path.
 * Returns: HTTP status code and trimmed response-body string.
 */
func (s *testSystem) request(
	t *testing.T,
	path string,
) (int, string) {
	t.Helper()

	// resp: HTTP response; err: error returned by the operation.
	resp, err := s.client.Get(s.proxy.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// body: response or request body bytes; err: error returned by the operation.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return resp.StatusCode, strings.TrimSpace(string(body))
}

/*
 * stats: Retrieve and decode statistics from the test admin server.
 * Preconditions: Test system is initialized.
 * Postconditions: Returns decoded statistics or fails the test.
 * Parameters:
 *     s (IN) - receiver providing method state.
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: Decoded StatsResponse value.
 */
func (s *testSystem) stats(t *testing.T) metrics.StatsResponse {
	t.Helper()

	// resp: HTTP response; err: error returned by the operation.
	resp, err := s.client.Get(s.admin.URL + "/admin/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Metrics API returned %d", resp.StatusCode)
	}

	// stats: observed or accumulated backend statistics.
	var stats metrics.StatsResponse

	// err: error returned by the operation.
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatal(err)
	}

	return stats
}

/*
 * waitForHealthy: Poll metrics until the expected healthy count is observed.
 * Preconditions: Test system is initialized.
 * Postconditions: Returns on match or fails the test after the deadline.
 * Parameters:
 *     s (IN) - receiver providing method state.
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     expected (IN) - expected healthy backend count.
 * Returns: None.
 */
func (s *testSystem) waitForHealthy(t *testing.T, expected int) {
	t.Helper()

	// deadline: latest permitted completion time.
	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		if s.stats(t).HealthyBackends == expected {
			return
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatalf(
		"Expected %d healthy backends, got %d",
		expected,
		s.stats(t).HealthyBackends,
	)
}

/*
 * TestIntegrationRoundRobin: Verify 30 HTTP requests are split equally and metrics report 30 assignments.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestIntegrationRoundRobin(t *testing.T) {
	// system: in-process integration test fixture.
	system := newTestSystem(
		t,
		balancer.NewRoundRobin(),
		"round-robin",
	)

	// counts: observed request counts by backend.
	counts := make(map[string]int)

	for i := 0; i < 30; i++ {
		// status: HTTP response status code; name: backend name returned by the request.
		status, name := system.request(t, "/")

		if status != http.StatusOK {
			t.Fatalf("Expected HTTP 200, got %d", status)
		}

		counts[name]++
	}

	// name: backend or test case name.
	for _, name := range []string{
		"backend-1",
		"backend-2",
		"backend-3",
	} {
		if counts[name] != 10 {
			t.Errorf("%s: expected 10, got %d", name, counts[name])
		}
	}

	// stats: observed or accumulated backend statistics.
	stats := system.stats(t)

	if stats.TotalRequests != 30 || stats.FailedRequests != 0 {
		t.Fatalf("Unexpected metrics: %+v", stats)
	}
}

/*
 * TestIntegrationWeightedRoundRobin: Verify 70 HTTP requests are assigned in the configured 4:2:1 ratio.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestIntegrationWeightedRoundRobin(t *testing.T) {
	// system: in-process integration test fixture.
	system := newTestSystem(
		t,
		balancer.NewWeightedRoundRobin(),
		"weighted-round-robin",
	)

	// counts: observed request counts by backend.
	counts := make(map[string]int)

	for i := 0; i < 70; i++ {
		// status: HTTP response status code; name: backend name returned by the request.
		status, name := system.request(t, "/")

		if status != http.StatusOK {
			t.Fatalf("Expected HTTP 200, got %d", status)
		}

		counts[name]++
	}

	// expected: expected result for comparison.
	expected := map[string]int{
		"backend-1": 40,
		"backend-2": 20,
		"backend-3": 10,
	}

	// name: backend or test case name; count: request count for the current backend.
	for name, count := range expected {
		if counts[name] != count {
			t.Errorf(
				"%s: expected %d, got %d",
				name,
				count,
				counts[name],
			)
		}
	}
}

/*
 * TestIntegrationLeastConnections: Hold two requests active and verify subsequent requests use the idle backend.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestIntegrationLeastConnections(t *testing.T) {
	// system: in-process integration test fixture.
	system := newTestSystem(
		t,
		balancer.NewLeastConnections(),
		"least-connections",
	)

	// done: completion notification channel.
	done := make(chan error, 2)
	// busy: channel or fixture for held work.
	busy := make(map[string]bool)

	// Keep two backend requests active.
	for i := 0; i < 2; i++ {
		/*
		 * Held-request worker: issue a request that remains active until released.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Result is sent to the completion channel.
		 * Parameters: None.
		 * Returns: None.
		 */
		go func() {
			// resp: HTTP response; err: error returned by the operation.
			resp, err := system.client.Get(
				system.proxy.URL + "/hold",
			)

			if err == nil {
				defer resp.Body.Close()
				_, err = io.Copy(io.Discard, resp.Body)

				if err == nil && resp.StatusCode != http.StatusOK {
					err = fmt.Errorf("unexpected status: %d", resp.StatusCode)
				}
			}

			done <- err
		}()

		select {
		case name := <-system.started:
			busy[name] = true

		case <-time.After(2 * time.Second):
			t.Fatal("Backend request did not start")
		}
	}

	if len(busy) != 2 {
		t.Fatal("Expected two different busy backends")
	}

	// Both subsequent requests must select the idle backend.
	for i := 0; i < 2; i++ {
		// status: HTTP response status code; name: backend name returned by the request.
		status, name := system.request(t, "/")

		if status != http.StatusOK || busy[name] {
			t.Fatalf("Request incorrectly routed to %s", name)
		}
	}

	system.release()

	for i := 0; i < 2; i++ {
		// err: error returned by the operation.
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

/*
 * TestIntegrationFailoverAndRecovery: Verify all strategies exclude a failed backend and restore its eligibility after recovery.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestIntegrationFailoverAndRecovery(t *testing.T) {
	// testCases: table of test inputs and expectations.
	testCases := []struct {
		name     string
		strategy balancer.Strategy
	}{
		{
			name:     "round-robin",
			strategy: balancer.NewRoundRobin(),
		},
		{
			name:     "weighted-round-robin",
			strategy: balancer.NewWeightedRoundRobin(),
		},
		{
			name:     "least-connections",
			strategy: balancer.NewLeastConnections(),
		},
	}

	// tc: current table-driven test case.
	for _, tc := range testCases {
		/*
		 * Subtest callback: execute the assertions for the selected test case.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Reports any failed expectations.
		 * Parameters: t (IN/OUT) - subtest handle for assertions and cleanup.
		 * Returns: None.
		 */
		t.Run(tc.name, func(t *testing.T) {
			// system: in-process integration test fixture.
			system := newTestSystem(t, tc.strategy, tc.name)

			// Simulate backend 2 becoming unavailable.
			system.available[1].Store(false)
			system.waitForHealthy(t, 2)

			// counts: observed request counts by backend.
			counts := make(map[string]int)

			for i := 0; i < 10; i++ {
				// status: HTTP response status code; name: backend name returned by the request.
				status, name := system.request(t, "/")

				if status != http.StatusOK {
					t.Fatalf("Expected HTTP 200, got %d", status)
				}

				if name != "backend-1" && name != "backend-3" {
					t.Fatalf("Unexpected backend: %s", name)
				}

				counts[name]++
			}

			if tc.name == "weighted-round-robin" {
				if counts["backend-1"] != 8 || counts["backend-3"] != 2 {
					t.Fatalf("Incorrect weighted failover distribution: %v", counts)
				}
			}

			// Restore backend 2.
			system.available[1].Store(true)
			system.waitForHealthy(t, 3)

			// recovered: backend recovery observation.
			recovered := false

			for i := 0; i < 14; i++ {
				// status: HTTP response status code; name: backend name returned by the request.
				status, name := system.request(t, "/")

				if status != http.StatusOK {
					t.Fatalf("Expected HTTP 200, got %d", status)
				}

				if name == "backend-2" {
					recovered = true
				}
			}

			if !recovered {
				t.Fatal("Recovered backend did not rejoin rotation")
			}
		})
	}
}

/*
 * TestIntegrationCompleteOutage: Verify HTTP 503 during complete outage and resumed forwarding after partial recovery.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestIntegrationCompleteOutage(t *testing.T) {
	// system: in-process integration test fixture.
	system := newTestSystem(
		t,
		balancer.NewRoundRobin(),
		"round-robin",
	)

	for i := range system.available {
		system.available[i].Store(false)
	}

	system.waitForHealthy(t, 0)

	// status: HTTP response status code.
	status, _ := system.request(t, "/")

	if status != http.StatusServiceUnavailable {
		t.Fatalf("Expected HTTP 503, got %d", status)
	}

	// Restore only backend 1.
	system.available[0].Store(true)

	system.waitForHealthy(t, 1)

	for i := 0; i < 5; i++ {
		// status: HTTP response status code; name: backend name returned by the request.
		status, name := system.request(t, "/")

		if status != http.StatusOK || name != "backend-1" {
			t.Fatalf("Unexpected recovery response: %d %s", status, name)
		}
	}
}

/*
 * TestIntegrationRequestForwarding: Verify POST body and a custom request header survive proxy forwarding.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestIntegrationRequestForwarding(t *testing.T) {
	// system: in-process integration test fixture.
	system := newTestSystem(
		t,
		balancer.NewRoundRobin(),
		"round-robin",
	)

	// payload: request body used for forwarding.
	payload := `{"message":"Hello from GoBalancer"}`

	// req: HTTP request; err: error returned by the operation.
	req, err := http.NewRequest(
		http.MethodPost,
		system.proxy.URL+"/echo",
		strings.NewReader(payload),
	)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Header", "integration-test")

	// resp: HTTP response; err: error returned by the operation.
	resp, err := system.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// body: response or request body bytes; err: error returned by the operation.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected HTTP 200, got %d", resp.StatusCode)
	}

	if string(body) != payload {
		t.Fatalf("Request body mismatch: %s", body)
	}

	if resp.Header.Get("X-Test-Header") != "integration-test" {
		t.Fatal("Request header was not forwarded")
	}
}
