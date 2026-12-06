package balancer

import (
	"testing"

	"gobalance/internal/backend"
)

func TestRoundRobin(t *testing.T) {
	backends := []*backend.Backend{
		{Name: "backend-1"},
		{Name: "backend-2"},
		{Name: "backend-3"},
	}

	rr := NewRoundRobin()

	expected := []string{
		"backend-1",
		"backend-2",
		"backend-3",
		"backend-1",
		"backend-2",
		"backend-3",
	}

	for i, name := range expected {
		selected := rr.Select(backends)

		if selected == nil {
			t.Fatalf("request %d: no backend selected", i+1)
		}

		if selected.Name != name {
			t.Errorf(
				"request %d: expected %s, got %s",
				i+1,
				name,
				selected.Name,
			)
		}
	}
}

func TestRoundRobinEmptyPool(t *testing.T) {
	rr := NewRoundRobin()

	if rr.Select(nil) != nil {
		t.Error("expected nil for empty backend pool")
	}
}

func TestRoundRobinSingleBackend(t *testing.T) {
	backends := []*backend.Backend{
		{Name: "backend-1"},
	}

	rr := NewRoundRobin()

	for i := 0; i < 10; i++ {
		if rr.Select(backends) != backends[0] {
			t.Error("expected the only available backend")
		}
	}
}

func TestRoundRobinUnhealthyBackend(t *testing.T) {
	b1 := &backend.Backend{Name: "backend-1"}
	b2 := &backend.Backend{Name: "backend-2"}
	b3 := &backend.Backend{Name: "backend-3"}

	b1.Healthy.Store(true)
	b2.Healthy.Store(false)
	b3.Healthy.Store(true)

	pool := backend.NewPool(
		[]*backend.Backend{b1, b2, b3},
	)

	rr := NewRoundRobin()

	for i := 0; i < 10; i++ {
		selected := pool.Acquire(rr.Select)

		if selected == nil {
			t.Fatal("expected a healthy backend")
		}

		if selected == b2 {
			t.Error("unhealthy backend was selected")
		}

		pool.Release(selected)
	}
}
