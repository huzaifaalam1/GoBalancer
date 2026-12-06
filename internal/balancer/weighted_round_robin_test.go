package balancer

import (
	"testing"

	"gobalance/internal/backend"
)

func TestWeightedRoundRobinDistribution(t *testing.T) {
	backends := []*backend.Backend{
		{Name: "backend-1", Weight: 4},
		{Name: "backend-2", Weight: 2},
		{Name: "backend-3", Weight: 1},
	}

	wrr := NewWeightedRoundRobin()
	counts := make(map[string]int)

	for i := 0; i < 700; i++ {
		selected := wrr.Select(backends)

		if selected == nil {
			t.Fatal("expected a backend")
		}

		counts[selected.Name]++
	}

	expected := map[string]int{
		"backend-1": 400,
		"backend-2": 200,
		"backend-3": 100,
	}

	for name, count := range expected {
		if counts[name] != count {
			t.Errorf(
				"%s: expected %d requests, got %d",
				name,
				count,
				counts[name],
			)
		}
	}
}

func TestWeightedRoundRobinSmoothSequence(t *testing.T) {
	backends := []*backend.Backend{
		{Name: "backend-1", Weight: 4},
		{Name: "backend-2", Weight: 2},
		{Name: "backend-3", Weight: 1},
	}

	wrr := NewWeightedRoundRobin()

	expected := []string{
		"backend-1",
		"backend-2",
		"backend-1",
		"backend-3",
		"backend-1",
		"backend-2",
		"backend-1",
	}

	for i, name := range expected {
		selected := wrr.Select(backends)

		if selected == nil {
			t.Fatal("expected a backend")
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

func TestWeightedRoundRobinEmptyPool(t *testing.T) {
	wrr := NewWeightedRoundRobin()

	if wrr.Select(nil) != nil {
		t.Error("expected nil for empty backend pool")
	}
}

func TestWeightedRoundRobinSingleBackend(t *testing.T) {
	b := &backend.Backend{
		Name:   "backend-1",
		Weight: 4,
	}

	wrr := NewWeightedRoundRobin()

	for i := 0; i < 10; i++ {
		if wrr.Select([]*backend.Backend{b}) != b {
			t.Error("expected the only available backend")
		}
	}
}

func TestWeightedRoundRobinUnhealthyBackend(t *testing.T) {
	b1 := &backend.Backend{Name: "backend-1", Weight: 4}
	b2 := &backend.Backend{Name: "backend-2", Weight: 2}
	b3 := &backend.Backend{Name: "backend-3", Weight: 1}

	b1.Healthy.Store(false)
	b2.Healthy.Store(true)
	b3.Healthy.Store(true)

	pool := backend.NewPool(
		[]*backend.Backend{b1, b2, b3},
	)

	wrr := NewWeightedRoundRobin()
	counts := make(map[string]int)

	for i := 0; i < 300; i++ {
		selected := pool.Acquire(wrr.Select)

		if selected == nil {
			t.Fatal("expected a healthy backend")
		}

		counts[selected.Name]++
		pool.Release(selected)
	}

	if counts[b1.Name] != 0 {
		t.Error("unhealthy backend received requests")
	}

	if counts[b2.Name] != 200 {
		t.Errorf("expected 200 requests, got %d", counts[b2.Name])
	}

	if counts[b3.Name] != 100 {
		t.Errorf("expected 100 requests, got %d", counts[b3.Name])
	}
}
