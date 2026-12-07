/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/backend/pool.go
 *
 * Description: Manages a fixed backend list and serializes health updates and routing acquisition with a mutex.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: Snapshots are not a single atomic transaction across all counters.
 */

package backend

import "sync"

/*
 * Pool: Owns backend pointers and synchronizes health changes with routing acquisition.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: backend. Dependencies (file): sync.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewPool.
 * Methods: Backends, SetHealth, Snapshot, Acquire, Release.
 */
type Pool struct {
	backends []*Backend // registered backend pointers.
	mu       sync.Mutex // mutex serializing selection and health changes.
}

/*
 * NewPool: Create a pool with a copy of the backend pointer slice.
 * Preconditions: Entries refer to initialized backends.
 * Postconditions: Pool owns its slice, while backend objects remain shared.
 * Parameters:
 *     backends (IN) - backend pointer slice.
 * Returns: Pointer to the new pool.
 */
func NewPool(backends []*Backend) *Pool {
	return &Pool{
		backends: append([]*Backend(nil), backends...),
	}
}

/*
 * Backends: Return a copy of the backend pointer slice.
 * Preconditions: Pool is initialized.
 * Postconditions: Original slice is unchanged.
 * Parameters:
 *     p (IN) - receiver providing method state.
 * Returns: Copy of the backend pointer slice.
 */
func (p *Pool) Backends() []*Backend {
	return append([]*Backend(nil), p.backends...)
}

/*
 * SetHealth: Update a backend health flag under the pool lock.
 * Preconditions: Backend belongs to the initialized pool.
 * Postconditions: Health flag is stored before releasing the lock.
 * Parameters:
 *     p (IN/OUT) - receiver providing method state.
 *     b (IN/OUT) - backend to inspect or update.
 *     healthy (IN) - desired availability state.
 * Returns: None.
 */
func (p *Pool) SetHealth(b *Backend, healthy bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	b.Healthy.Store(healthy)
}

/*
 * Snapshot: Read current backend statistics.
 * Preconditions: Receiver is initialized.
 * Postconditions: Returns observations without changing counters; readings need not be simultaneous.
 * Parameters:
 *     p (IN) - receiver providing method state.
 * Returns: Copied BackendStats values for all backends.
 */
func (p *Pool) Snapshot() []BackendStats {
	// stats: observed or accumulated backend statistics.
	stats := make([]BackendStats, 0, len(p.backends))

	// b: backend under consideration.
	for _, b := range p.backends {
		stats = append(stats, b.Snapshot())
	}

	return stats
}

/*
 * Acquire: Filter healthy backends and select one under the pool lock.
 * Preconditions: Selection function is non-nil and accepts the eligible slice.
 * Postconditions: Selected backend counters increase; nil indicates no selection.
 * Parameters:
 *     p (IN/OUT) - receiver providing method state.
 *     selectBackend (IN) - callback selecting an eligible backend.
 * Returns: Selected backend pointer or nil when no backend is chosen.
 */
func (p *Pool) Acquire(
	selectBackend func([]*Backend) *Backend,
) *Backend {
	// Hold the lock across filtering, selection and reservation so concurrent
	// acquisitions and health updates cannot interleave these steps.
	p.mu.Lock()
	defer p.mu.Unlock()

	// healthy: eligible backend slice.
	healthy := make([]*Backend, 0, len(p.backends))

	// b: backend under consideration.
	for _, b := range p.backends {
		if b.Healthy.Load() {
			healthy = append(healthy, b)
		}
	}

	if len(healthy) == 0 {
		return nil
	}

	// selected: backend selected for routing.
	selected := selectBackend(healthy)

	if selected != nil {
		selected.ActiveRequests.Add(1)
		selected.TotalRequests.Add(1)
	}

	return selected
}

/*
 * Release: Decrement the active count after a request completes.
 * Preconditions: Backend was previously acquired and not yet released.
 * Postconditions: Active count decreases by one.
 * Parameters:
 *     p (IN/OUT) - receiver providing method state.
 *     b (IN/OUT) - backend to inspect or update.
 * Returns: None.
 */
func (p *Pool) Release(b *Backend) {
	b.ActiveRequests.Add(-1)
}
