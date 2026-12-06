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

type testSystem struct {
	proxy     *httptest.Server
	admin     *httptest.Server
	client    *http.Client
	available [3]atomic.Bool
	started   chan string
	release   func()
}

func newTestSystem(
	t *testing.T,
	strategy balancer.Strategy,
	algorithm string,
) *testSystem {
	t.Helper()

	system := &testSystem{
		started: make(chan string, 3),
	}

	gate := make(chan struct{})
	var once sync.Once

	system.release = func() {
		once.Do(func() {
			close(gate)
		})
	}

	weights := []int{4, 2, 1}
	backends := make([]*backend.Backend, 0, 3)

	for i, weight := range weights {
		name := fmt.Sprintf("backend-%d", i+1)
		system.available[i].Store(true)

		server := httptest.NewServer(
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

		b, err := backend.NewBackend(name, server.URL, weight)
		if err != nil {
			t.Fatal(err)
		}

		b.Healthy.Store(false)
		backends = append(backends, b)
	}

	pool := backend.NewPool(backends)

	lb := balancer.NewBalancer(pool, strategy)
	collector := metrics.NewMetrics(pool, algorithm)

	system.proxy = httptest.NewServer(lb)
	t.Cleanup(system.proxy.Close)

	mux := http.NewServeMux()
	mux.Handle("/admin/stats", collector)

	system.admin = httptest.NewServer(mux)
	t.Cleanup(system.admin.Close)

	system.client = system.proxy.Client()
	system.client.Timeout = 5 * time.Second

	t.Cleanup(system.release)

	checker := health.NewChecker(pool, config.HealthCheckConfig{
		IntervalSeconds: 1,
		TimeoutSeconds:  1,
		Path:            "/health",
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		defer close(done)
		checker.Run(ctx)
	}()

	t.Cleanup(func() {
		cancel()
		<-done
	})

	system.waitForHealthy(t, 3)

	return system
}

func (s *testSystem) request(
	t *testing.T,
	path string,
) (int, string) {
	t.Helper()

	resp, err := s.client.Get(s.proxy.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return resp.StatusCode, strings.TrimSpace(string(body))
}

func (s *testSystem) stats(t *testing.T) metrics.StatsResponse {
	t.Helper()

	resp, err := s.client.Get(s.admin.URL + "/admin/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Metrics API returned %d", resp.StatusCode)
	}

	var stats metrics.StatsResponse

	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatal(err)
	}

	return stats
}

func (s *testSystem) waitForHealthy(t *testing.T, expected int) {
	t.Helper()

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

func TestIntegrationRoundRobin(t *testing.T) {
	system := newTestSystem(
		t,
		balancer.NewRoundRobin(),
		"round-robin",
	)

	counts := make(map[string]int)

	for i := 0; i < 30; i++ {
		status, name := system.request(t, "/")

		if status != http.StatusOK {
			t.Fatalf("Expected HTTP 200, got %d", status)
		}

		counts[name]++
	}

	for _, name := range []string{
		"backend-1",
		"backend-2",
		"backend-3",
	} {
		if counts[name] != 10 {
			t.Errorf("%s: expected 10, got %d", name, counts[name])
		}
	}

	stats := system.stats(t)

	if stats.TotalRequests != 30 || stats.FailedRequests != 0 {
		t.Fatalf("Unexpected metrics: %+v", stats)
	}
}

func TestIntegrationWeightedRoundRobin(t *testing.T) {
	system := newTestSystem(
		t,
		balancer.NewWeightedRoundRobin(),
		"weighted-round-robin",
	)

	counts := make(map[string]int)

	for i := 0; i < 70; i++ {
		status, name := system.request(t, "/")

		if status != http.StatusOK {
			t.Fatalf("Expected HTTP 200, got %d", status)
		}

		counts[name]++
	}

	expected := map[string]int{
		"backend-1": 40,
		"backend-2": 20,
		"backend-3": 10,
	}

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

func TestIntegrationLeastConnections(t *testing.T) {
	system := newTestSystem(
		t,
		balancer.NewLeastConnections(),
		"least-connections",
	)

	done := make(chan error, 2)
	busy := make(map[string]bool)

	// Keep two backend requests active.
	for i := 0; i < 2; i++ {
		go func() {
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
		status, name := system.request(t, "/")

		if status != http.StatusOK || busy[name] {
			t.Fatalf("Request incorrectly routed to %s", name)
		}
	}

	system.release()

	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func TestIntegrationFailoverAndRecovery(t *testing.T) {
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

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			system := newTestSystem(t, tc.strategy, tc.name)

			// Simulate backend 2 becoming unavailable.
			system.available[1].Store(false)
			system.waitForHealthy(t, 2)

			counts := make(map[string]int)

			for i := 0; i < 10; i++ {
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

			recovered := false

			for i := 0; i < 14; i++ {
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

func TestIntegrationCompleteOutage(t *testing.T) {
	system := newTestSystem(
		t,
		balancer.NewRoundRobin(),
		"round-robin",
	)

	for i := range system.available {
		system.available[i].Store(false)
	}

	system.waitForHealthy(t, 0)

	status, _ := system.request(t, "/")

	if status != http.StatusServiceUnavailable {
		t.Fatalf("Expected HTTP 503, got %d", status)
	}

	// Restore only backend 1.
	system.available[0].Store(true)

	system.waitForHealthy(t, 1)

	for i := 0; i < 5; i++ {
		status, name := system.request(t, "/")

		if status != http.StatusOK || name != "backend-1" {
			t.Fatalf("Unexpected recovery response: %d %s", status, name)
		}
	}
}

func TestIntegrationRequestForwarding(t *testing.T) {
	system := newTestSystem(
		t,
		balancer.NewRoundRobin(),
		"round-robin",
	)

	payload := `{"message":"Hello from GoBalancer"}`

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

	resp, err := system.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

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
