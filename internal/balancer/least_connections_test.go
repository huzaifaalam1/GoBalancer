/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/least_connections_test.go
 *
 * Description: Tests least connections behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import (
	"testing"

	"gobalance/internal/backend"
)

/*
 * TestLeastConnections: Verify the backend with the fewest active requests is selected.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLeastConnections(t *testing.T) {
	// b1: first backend fixture.
	b1 := &backend.Backend{Name: "backend-1"}
	// b2: second backend fixture.
	b2 := &backend.Backend{Name: "backend-2"}
	// b3: third backend fixture.
	b3 := &backend.Backend{Name: "backend-3"}

	b1.ActiveRequests.Store(5)
	b2.ActiveRequests.Store(2)
	b3.ActiveRequests.Store(4)

	// backends: backend slice.
	backends := []*backend.Backend{b1, b2, b3}

	// lc: least-connections strategy.
	lc := NewLeastConnections()

	if lc.Select(backends) != b2 {
		t.Error("expected backend with fewest active requests")
	}
}

/*
 * TestLeastConnectionsEqualLoad: Verify equal active counts use rotating tie-breaking.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLeastConnectionsEqualLoad(t *testing.T) {
	// b1: first backend fixture.
	b1 := &backend.Backend{Name: "backend-1"}
	// b2: second backend fixture.
	b2 := &backend.Backend{Name: "backend-2"}
	// b3: third backend fixture.
	b3 := &backend.Backend{Name: "backend-3"}

	// backends: backend slice.
	backends := []*backend.Backend{b1, b2, b3}

	// lc: least-connections strategy.
	lc := NewLeastConnections()

	for i := 0; i < 9; i++ {
		// expected: expected result for comparison.
		expected := backends[i%len(backends)]
		// selected: backend selected for routing.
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

/*
 * TestLeastConnectionsEmptyPool: Verify LeastConnections selection will return nil for an empty eligible slice.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLeastConnectionsEmptyPool(t *testing.T) {
	// lc: least-connections strategy.
	lc := NewLeastConnections()

	if lc.Select(nil) != nil {
		t.Error("expected nil for empty backend pool")
	}
}

/*
 * TestLeastConnectionsSingleBackend: Verify LeastConnections selection will select the sole eligible backend.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLeastConnectionsSingleBackend(t *testing.T) {
	// b: backend under consideration.
	b := &backend.Backend{Name: "backend-1"}
	b.ActiveRequests.Store(10)

	// lc: least-connections strategy.
	lc := NewLeastConnections()

	if lc.Select([]*backend.Backend{b}) != b {
		t.Error("expected the only available backend")
	}
}

/*
 * TestLeastConnectionsUnhealthyBackend: Verify LeastConnections selection will exclude unhealthy backends through the pool.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLeastConnectionsUnhealthyBackend(t *testing.T) {
	// b1: first backend fixture.
	b1 := &backend.Backend{Name: "backend-1"}
	// b2: second backend fixture.
	b2 := &backend.Backend{Name: "backend-2"}
	// b3: third backend fixture.
	b3 := &backend.Backend{Name: "backend-3"}

	b1.Healthy.Store(false)
	b2.Healthy.Store(true)
	b3.Healthy.Store(true)

	b1.ActiveRequests.Store(0)
	b2.ActiveRequests.Store(3)
	b3.ActiveRequests.Store(5)

	// pool: shared backend pool.
	pool := backend.NewPool(
		[]*backend.Backend{b1, b2, b3},
	)

	// lc: least-connections strategy.
	lc := NewLeastConnections()

	// selected: backend selected for routing.
	selected := pool.Acquire(lc.Select)

	if selected == nil {
		t.Fatal("expected a healthy backend")
	}

	defer pool.Release(selected)

	if selected != b2 {
		t.Error("expected healthy backend with fewest requests")
	}
}

/*
 * TestLeastConnectionsDynamicLoad: Verify selection adapts to changing active request counts.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLeastConnectionsDynamicLoad(t *testing.T) {
	// b1: first backend fixture.
	b1 := &backend.Backend{Name: "backend-1"}
	// b2: second backend fixture.
	b2 := &backend.Backend{Name: "backend-2"}
	// b3: third backend fixture.
	b3 := &backend.Backend{Name: "backend-3"}

	// backends: backend slice.
	backends := []*backend.Backend{b1, b2, b3}

	// b: backend under consideration.
	for _, b := range backends {
		b.Healthy.Store(true)
	}

	// pool: shared backend pool.
	pool := backend.NewPool(backends)
	// lc: least-connections strategy.
	lc := NewLeastConnections()

	// first: first selection or response.
	first := pool.Acquire(lc.Select)
	// second: second selection or response.
	second := pool.Acquire(lc.Select)
	// third: third selection or response.
	third := pool.Acquire(lc.Select)

	if first != b1 || second != b2 || third != b3 {
		t.Fatal("expected requests to be distributed across backends")
	}

	pool.Release(second)

	// selected: backend selected for routing.
	selected := pool.Acquire(lc.Select)

	if selected != b2 {
		t.Error("expected newly available backend to be selected")
	}

	pool.Release(first)
	pool.Release(third)
	pool.Release(selected)

	// b: backend under consideration.
	for _, b := range backends {
		if b.ActiveRequests.Load() != 0 {
			t.Errorf("%s still has active requests", b.Name)
		}
	}
}
