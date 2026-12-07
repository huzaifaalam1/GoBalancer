/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/concurrency_test.go
 *
 * Description: Tests concurrency behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"gobalance/internal/backend"
)

/*
 * TestConcurrentRoundRobin: Verify 300 concurrent requests are evenly assigned across three backends.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestConcurrentRoundRobin(t *testing.T) {
	// b1: first backend fixture.
	b1 := createTestBackend(t, "backend-1")
	// b2: second backend fixture.
	b2 := createTestBackend(t, "backend-2")
	// b3: third backend fixture.
	b3 := createTestBackend(t, "backend-3")

	// backends: backend slice.
	backends := []*backend.Backend{b1, b2, b3}

	// pool: shared backend pool.
	pool := backend.NewPool(backends)
	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewRoundRobin())

	sendConcurrentRequests(t, lb, 300)

	// b: backend under consideration.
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

/*
 * TestConcurrentWeightedRoundRobin: Verify 700 concurrent requests follow the configured 4:2:1 weights.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestConcurrentWeightedRoundRobin(t *testing.T) {
	// b1: first backend fixture.
	b1 := createTestBackend(t, "backend-1")
	// b2: second backend fixture.
	b2 := createTestBackend(t, "backend-2")
	// b3: third backend fixture.
	b3 := createTestBackend(t, "backend-3")

	b1.Weight = 4
	b2.Weight = 2
	b3.Weight = 1

	// backends: backend slice.
	backends := []*backend.Backend{b1, b2, b3}

	// pool: shared backend pool.
	pool := backend.NewPool(backends)
	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewWeightedRoundRobin())

	sendConcurrentRequests(t, lb, 700)

	// expected: expected result for comparison.
	expected := []uint64{400, 200, 100}

	// b: backend under consideration.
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

/*
 * TestConcurrentLeastConnections: Verify concurrent least-connections forwarding distributes requests and preserves total accounting.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestConcurrentLeastConnections(t *testing.T) {
	// b1: first backend fixture.
	b1 := createTestBackend(t, "backend-1")
	// b2: second backend fixture.
	b2 := createTestBackend(t, "backend-2")
	// b3: third backend fixture.
	b3 := createTestBackend(t, "backend-3")

	// backends: backend slice.
	backends := []*backend.Backend{b1, b2, b3}

	// pool: shared backend pool.
	pool := backend.NewPool(backends)
	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewLeastConnections())

	sendConcurrentRequests(t, lb, 300)

	// total: total assigned request count.
	var total uint64

	// b: backend under consideration.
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

/*
 * sendConcurrentRequests: Issue the requested number of simultaneous test requests.
 * Preconditions: Handler is initialized and count is nonnegative.
 * Postconditions: All workers finish; non-200 responses are reported.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     lb (IN) - load balancer handler.
 *     count (IN) - number of requests.
 * Returns: None.
 */
func sendConcurrentRequests(
	t *testing.T,
	lb *Balancer,
	count int,
) {
	t.Helper()

	// wg: wait group tracking concurrent workers.
	var wg sync.WaitGroup

	// start: gate releasing concurrent requests together.
	start := make(chan struct{})

	for i := 0; i < count; i++ {
		wg.Add(1)

		/*
		 * Request worker: await the start gate, send one request and check its result.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Wait group is decremented.
		 * Parameters: None.
		 * Returns: None.
		 */
		go func() {
			defer wg.Done()

			<-start

			// req: HTTP request.
			req := httptest.NewRequest(
				http.MethodGet,
				"/",
				nil,
			)

			// rec: HTTP response recorder.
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

/*
 * assertCleanCounters: Check that active and failed counters are zero.
 * Preconditions: Requests have completed.
 * Postconditions: Reports any unexpected counter values.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 *     backends (IN) - backend pointer slice.
 * Returns: None.
 */
func assertCleanCounters(
	t *testing.T,
	backends []*backend.Backend,
) {
	t.Helper()

	// b: backend under consideration.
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

/*
 * TestConcurrentHealthChanges: Exercise concurrent eligibility changes and forwarding while validating counters.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestConcurrentHealthChanges(t *testing.T) {
	// b1: first backend fixture.
	b1 := createTestBackend(t, "backend-1")
	// b2: second backend fixture.
	b2 := createTestBackend(t, "backend-2")
	// b3: third backend fixture.
	b3 := createTestBackend(t, "backend-3")

	// backends: backend slice.
	backends := []*backend.Backend{b1, b2, b3}

	// pool: shared backend pool.
	pool := backend.NewPool(backends)
	// lb: load balancer HTTP handler.
	lb := NewBalancer(pool, NewRoundRobin())

	// wg: wait group tracking concurrent workers.
	var wg sync.WaitGroup

	// start: gate releasing concurrent requests together.
	start := make(chan struct{})

	wg.Add(1)

	/*
	 * Stress-test worker: execute the concurrent health-toggle or request workload.
	 * Preconditions: Enclosing operation has initialized the captured state.
	 * Postconditions: Wait group is decremented.
	 * Parameters: None.
	 * Returns: None.
	 */
	go func() {
		defer wg.Done()

		<-start

		for i := 0; i < 1000; i++ {
			pool.SetHealth(b2, false)
			pool.SetHealth(b2, true)
		}
	}()

	wg.Add(1)

	/*
	 * Stress-test worker: execute the concurrent health-toggle or request workload.
	 * Preconditions: Enclosing operation has initialized the captured state.
	 * Postconditions: Wait group is decremented.
	 * Parameters: None.
	 * Returns: None.
	 */
	go func() {
		defer wg.Done()

		<-start

		sendConcurrentRequests(t, lb, 300)
	}()

	close(start)

	wg.Wait()

	// total: total assigned request count.
	var total uint64

	// b: backend under consideration.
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
