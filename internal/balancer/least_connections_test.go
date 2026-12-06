package balancer

import (
	"testing"

	"gobalance/internal/backend"
)

func TestLeastConnections(t *testing.T) {
	b1 := &backend.Backend{Name: "backend-1"}
	b2 := &backend.Backend{Name: "backend-2"}
	b3 := &backend.Backend{Name: "backend-3"}

	b1.ActiveRequests.Store(5)
	b2.ActiveRequests.Store(2)
	b3.ActiveRequests.Store(4)

	backends := []*backend.Backend{b1, b2, b3}

	lc := NewLeastConnections()

	if lc.Select(backends) != b2 {
		t.Error("expected backend with fewest active requests")
	}
}

func TestLeastConnectionsEqualLoad(t *testing.T) {
	b1 := &backend.Backend{Name: "backend-1"}
	b2 := &backend.Backend{Name: "backend-2"}
	b3 := &backend.Backend{Name: "backend-3"}

	backends := []*backend.Backend{b1, b2, b3}

	lc := NewLeastConnections()

	for i := 0; i < 9; i++ {
		expected := backends[i%len(backends)]
		selected := lc.Select(backends)

		if selected != expected {
			t.Errorf(
				"request %d: expected %s, got %s",
				i+1,
				expected.Name,
				selected.Name,
			)
		}
	}
}

func TestLeastConnectionsEmptyPool(t *testing.T) {
	lc := NewLeastConnections()

	if lc.Select(nil) != nil {
		t.Error("expected nil for empty backend pool")
	}
}

func TestLeastConnectionsSingleBackend(t *testing.T) {
	b := &backend.Backend{Name: "backend-1"}
	b.ActiveRequests.Store(10)

	lc := NewLeastConnections()

	if lc.Select([]*backend.Backend{b}) != b {
		t.Error("expected the only available backend")
	}
}

func TestLeastConnectionsUnhealthyBackend(t *testing.T) {
	b1 := &backend.Backend{Name: "backend-1"}
	b2 := &backend.Backend{Name: "backend-2"}
	b3 := &backend.Backend{Name: "backend-3"}

	b1.Healthy.Store(false)
	b2.Healthy.Store(true)
	b3.Healthy.Store(true)

	b1.ActiveRequests.Store(0)
	b2.ActiveRequests.Store(3)
	b3.ActiveRequests.Store(5)

	pool := backend.NewPool(
		[]*backend.Backend{b1, b2, b3},
	)

	lc := NewLeastConnections()

	selected := pool.Acquire(lc.Select)

	if selected == nil {
		t.Fatal("expected a healthy backend")
	}

	defer pool.Release(selected)

	if selected != b2 {
		t.Error("expected healthy backend with fewest requests")
	}
}

func TestLeastConnectionsDynamicLoad(t *testing.T) {
	b1 := &backend.Backend{Name: "backend-1"}
	b2 := &backend.Backend{Name: "backend-2"}
	b3 := &backend.Backend{Name: "backend-3"}

	backends := []*backend.Backend{b1, b2, b3}

	for _, b := range backends {
		b.Healthy.Store(true)
	}

	pool := backend.NewPool(backends)
	lc := NewLeastConnections()

	first := pool.Acquire(lc.Select)
	second := pool.Acquire(lc.Select)
	third := pool.Acquire(lc.Select)

	if first != b1 || second != b2 || third != b3 {
		t.Fatal("expected requests to be distributed across backends")
	}

	pool.Release(second)

	selected := pool.Acquire(lc.Select)

	if selected != b2 {
		t.Error("expected newly available backend to be selected")
	}

	pool.Release(first)
	pool.Release(third)
	pool.Release(selected)

	for _, b := range backends {
		if b.ActiveRequests.Load() != 0 {
			t.Errorf("%s still has active requests", b.Name)
		}
	}
}
