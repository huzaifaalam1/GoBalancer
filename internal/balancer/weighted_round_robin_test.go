/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/weighted_round_robin_test.go
 *
 * Description: Tests weighted round robin behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import (
	"testing"

	"gobalance/internal/backend"
)

/*
 * TestWeightedRoundRobinDistribution: Verify long-run assignments follow configured weights.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestWeightedRoundRobinDistribution(t *testing.T) {
	// backends: backend slice.
	backends := []*backend.Backend{
		{Name: "backend-1", Weight: 4},
		{Name: "backend-2", Weight: 2},
		{Name: "backend-3", Weight: 1},
	}

	// wrr: smooth weighted round-robin strategy.
	wrr := NewWeightedRoundRobin()
	// counts: observed request counts by backend.
	counts := make(map[string]int)

	for i := 0; i < 700; i++ {
		// selected: backend selected for routing.
		selected := wrr.Select(backends)

		if selected == nil {
			t.Fatal("expected a backend")
		}

		counts[selected.Name]++
	}

	// expected: expected result for comparison.
	expected := map[string]int{
		"backend-1": 400,
		"backend-2": 200,
		"backend-3": 100,
	}

	// name: backend or test case name; count: request count for the current backend.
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

/*
 * TestWeightedRoundRobinSmoothSequence: Verify smooth weighted selection order.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestWeightedRoundRobinSmoothSequence(t *testing.T) {
	// backends: backend slice.
	backends := []*backend.Backend{
		{Name: "backend-1", Weight: 4},
		{Name: "backend-2", Weight: 2},
		{Name: "backend-3", Weight: 1},
	}

	// wrr: smooth weighted round-robin strategy.
	wrr := NewWeightedRoundRobin()

	// expected: expected result for comparison.
	expected := []string{
		"backend-1",
		"backend-2",
		"backend-1",
		"backend-3",
		"backend-1",
		"backend-2",
		"backend-1",
	}

	// name: backend or test case name.
	for i, name := range expected {
		// selected: backend selected for routing.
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

/*
 * TestWeightedRoundRobinEmptyPool: Verify WeightedRoundRobin selection will return nil for an empty eligible slice.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestWeightedRoundRobinEmptyPool(t *testing.T) {
	// wrr: smooth weighted round-robin strategy.
	wrr := NewWeightedRoundRobin()

	if wrr.Select(nil) != nil {
		t.Error("expected nil for empty backend pool")
	}
}

/*
 * TestWeightedRoundRobinSingleBackend: Verify WeightedRoundRobin selection will select the sole eligible backend.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestWeightedRoundRobinSingleBackend(t *testing.T) {
	// b: backend under consideration.
	b := &backend.Backend{
		Name:   "backend-1",
		Weight: 4,
	}

	// wrr: smooth weighted round-robin strategy.
	wrr := NewWeightedRoundRobin()

	for i := 0; i < 10; i++ {
		if wrr.Select([]*backend.Backend{b}) != b {
			t.Error("expected the only available backend")
		}
	}
}

/*
 * TestWeightedRoundRobinUnhealthyBackend: Verify WeightedRoundRobin selection will exclude unhealthy backends through the pool.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestWeightedRoundRobinUnhealthyBackend(t *testing.T) {
	// b1: first backend fixture.
	b1 := &backend.Backend{Name: "backend-1", Weight: 4}
	// b2: second backend fixture.
	b2 := &backend.Backend{Name: "backend-2", Weight: 2}
	// b3: third backend fixture.
	b3 := &backend.Backend{Name: "backend-3", Weight: 1}

	b1.Healthy.Store(false)
	b2.Healthy.Store(true)
	b3.Healthy.Store(true)

	// pool: shared backend pool.
	pool := backend.NewPool(
		[]*backend.Backend{b1, b2, b3},
	)

	// wrr: smooth weighted round-robin strategy.
	wrr := NewWeightedRoundRobin()
	// counts: observed request counts by backend.
	counts := make(map[string]int)

	for i := 0; i < 300; i++ {
		// selected: backend selected for routing.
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
