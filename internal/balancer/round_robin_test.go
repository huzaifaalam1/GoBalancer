/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/round_robin_test.go
 *
 * Description: Tests round robin behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import (
	"testing"

	"gobalance/internal/backend"
)

/*
 * TestRoundRobin: Verify repeating round-robin selection order.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestRoundRobin(t *testing.T) {
	// backends: backend slice.
	backends := []*backend.Backend{
		{Name: "backend-1"},
		{Name: "backend-2"},
		{Name: "backend-3"},
	}

	// rr: round-robin strategy.
	rr := NewRoundRobin()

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
		// selected: backend selected for routing.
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

/*
 * TestRoundRobinEmptyPool: Verify RoundRobin selection will return nil for an empty eligible slice.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestRoundRobinEmptyPool(t *testing.T) {
	// rr: round-robin strategy.
	rr := NewRoundRobin()

	if rr.Select(nil) != nil {
		t.Error("expected nil for empty backend pool")
	}
}

/*
 * TestRoundRobinSingleBackend: Verify RoundRobin selection will select the sole eligible backend.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestRoundRobinSingleBackend(t *testing.T) {
	// backends: backend slice.
	backends := []*backend.Backend{
		{Name: "backend-1"},
	}

	// rr: round-robin strategy.
	rr := NewRoundRobin()

	for i := 0; i < 10; i++ {
		if rr.Select(backends) != backends[0] {
			t.Error("expected the only available backend")
		}
	}
}

/*
 * TestRoundRobinUnhealthyBackend: Verify RoundRobin selection will exclude unhealthy backends through the pool.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestRoundRobinUnhealthyBackend(t *testing.T) {
	// b1: first backend fixture.
	b1 := &backend.Backend{Name: "backend-1"}
	// b2: second backend fixture.
	b2 := &backend.Backend{Name: "backend-2"}
	// b3: third backend fixture.
	b3 := &backend.Backend{Name: "backend-3"}

	b1.Healthy.Store(true)
	b2.Healthy.Store(false)
	b3.Healthy.Store(true)

	// pool: shared backend pool.
	pool := backend.NewPool(
		[]*backend.Backend{b1, b2, b3},
	)

	// rr: round-robin strategy.
	rr := NewRoundRobin()

	for i := 0; i < 10; i++ {
		// selected: backend selected for routing.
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
