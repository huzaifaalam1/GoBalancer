package balancer

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"gobalance/internal/backend"
)

func TestConcurrentRoundRobin(t *testing.T) {
	b1 := createTestBackend(t, "backend-1")
	b2 := createTestBackend(t, "backend-2")
	b3 := createTestBackend(t, "backend-3")

	backends := []*backend.Backend{b1, b2, b3}

	pool := backend.NewPool(backends)
	lb := NewBalancer(pool, NewRoundRobin())

	sendConcurrentRequests(t, lb, 300)

	for _, b := range backends {
		if b.TotalRequests.Load() != 100 {
			t.Errorf(
				"%s: expected 100 requests, got %d",
				b.Name,
				b.TotalRequests.Load(),
			)
		}
	}

	assertCleanCounters(t, backends)
}

func TestConcurrentWeightedRoundRobin(t *testing.T) {
	b1 := createTestBackend(t, "backend-1")
	b2 := createTestBackend(t, "backend-2")
	b3 := createTestBackend(t, "backend-3")

	b1.Weight = 4
	b2.Weight = 2
	b3.Weight = 1

	backends := []*backend.Backend{b1, b2, b3}

	pool := backend.NewPool(backends)
	lb := NewBalancer(pool, NewWeightedRoundRobin())

	sendConcurrentRequests(t, lb, 700)

	expected := []uint64{400, 200, 100}

	for i, b := range backends {
		if b.TotalRequests.Load() != expected[i] {
			t.Errorf(
				"%s: expected %d requests, got %d",
				b.Name,
				expected[i],
				b.TotalRequests.Load(),
			)
		}
	}

	assertCleanCounters(t, backends)
}

func TestConcurrentLeastConnections(t *testing.T) {
	b1 := createTestBackend(t, "backend-1")
	b2 := createTestBackend(t, "backend-2")
	b3 := createTestBackend(t, "backend-3")

	backends := []*backend.Backend{b1, b2, b3}

	pool := backend.NewPool(backends)
	lb := NewBalancer(pool, NewLeastConnections())

	sendConcurrentRequests(t, lb, 300)

	var total uint64

	for _, b := range backends {
		total += b.TotalRequests.Load()

		if b.TotalRequests.Load() == 0 {
			t.Errorf("%s received no requests", b.Name)
		}
	}

	if total != 300 {
		t.Errorf("expected 300 total requests, got %d", total)
	}

	assertCleanCounters(t, backends)
}

func sendConcurrentRequests(
	t *testing.T,
	lb *Balancer,
	count int,
) {
	t.Helper()

	var wg sync.WaitGroup

	start := make(chan struct{})

	for i := 0; i < count; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			req := httptest.NewRequest(
				http.MethodGet,
				"/",
				nil,
			)

			rec := httptest.NewRecorder()

			lb.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf(
					"expected HTTP 200, got %d",
					rec.Code,
				)
			}
		}()
	}

	close(start)

	wg.Wait()
}

func assertCleanCounters(
	t *testing.T,
	backends []*backend.Backend,
) {
	t.Helper()

	for _, b := range backends {
		if b.ActiveRequests.Load() != 0 {
			t.Errorf(
				"%s: active requests should be zero, got %d",
				b.Name,
				b.ActiveRequests.Load(),
			)
		}

		if b.FailedRequests.Load() != 0 {
			t.Errorf(
				"%s: unexpected failed requests: %d",
				b.Name,
				b.FailedRequests.Load(),
			)
		}
	}
}

func TestConcurrentHealthChanges(t *testing.T) {
	b1 := createTestBackend(t, "backend-1")
	b2 := createTestBackend(t, "backend-2")
	b3 := createTestBackend(t, "backend-3")

	backends := []*backend.Backend{b1, b2, b3}

	pool := backend.NewPool(backends)
	lb := NewBalancer(pool, NewRoundRobin())

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(1)

	go func() {
		defer wg.Done()

		<-start

		for i := 0; i < 1000; i++ {
			pool.SetHealth(b2, false)
			pool.SetHealth(b2, true)
		}
	}()

	wg.Add(1)

	go func() {
		defer wg.Done()

		<-start

		sendConcurrentRequests(t, lb, 300)
	}()

	close(start)

	wg.Wait()

	var total uint64

	for _, b := range backends {
		total += b.TotalRequests.Load()
	}

	if total != 300 {
		t.Errorf("expected 300 requests, got %d", total)
	}

	if !b2.Healthy.Load() {
		t.Error("expected backend-2 to be healthy")
	}

	assertCleanCounters(t, backends)
}
