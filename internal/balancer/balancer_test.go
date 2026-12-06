package balancer

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gobalance/internal/backend"
)

func createTestBackend(
	t *testing.T,
	name string,
) *backend.Backend {
	t.Helper()

	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			fmt.Fprint(w, name)
		}),
	)

	t.Cleanup(server.Close)

	b, err := backend.NewBackend(name, server.URL, 1)

	if err != nil {
		t.Fatalf("failed to create backend: %v", err)
	}

	return b
}

func TestBalancerRoundRobin(t *testing.T) {
	backends := []*backend.Backend{
		createTestBackend(t, "backend-1"),
		createTestBackend(t, "backend-2"),
		createTestBackend(t, "backend-3"),
	}

	pool := backend.NewPool(backends)
	lb := NewBalancer(pool, NewRoundRobin())

	expected := []string{
		"backend-1",
		"backend-2",
		"backend-3",
		"backend-1",
		"backend-2",
		"backend-3",
	}

	for i, name := range expected {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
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

func TestBalancerNoHealthyBackends(t *testing.T) {
	b := createTestBackend(t, "backend-1")

	pool := backend.NewPool([]*backend.Backend{b})
	pool.SetHealth(b, false)

	lb := NewBalancer(pool, NewRoundRobin())

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	lb.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", rec.Code)
	}
}

func TestBalancerRequestCounters(t *testing.T) {
	b := createTestBackend(t, "backend-1")

	pool := backend.NewPool([]*backend.Backend{b})
	lb := NewBalancer(pool, NewRoundRobin())

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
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

func TestBalancerFailedRequestCounters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))

	target := server.URL
	server.Close()

	b, err := backend.NewBackend("failed-backend", target, 1)
	if err != nil {
		t.Fatal(err)
	}

	pool := backend.NewPool([]*backend.Backend{b})
	lb := NewBalancer(pool, NewRoundRobin())

	req := httptest.NewRequest(http.MethodGet, "/", nil)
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
