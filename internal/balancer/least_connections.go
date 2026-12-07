/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/least_connections.go
 *
 * Description: Selects the least busy eligible backend with rotating tie breaking.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import "gobalance/internal/backend"

/*
 * LeastConnections: Tracks a rotating tie-break cursor for minimum-active-request selection.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: balancer. Dependencies (file): gobalance/internal/backend.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewLeastConnections.
 * Methods: Select.
 */
type LeastConnections struct {
	current uint64 // rotating selection cursor.
}

/*
 * NewLeastConnections: Create a least-connections strategy with a zero cursor.
 * Preconditions: None.
 * Postconditions: Returns an initialized strategy.
 * Parameters: None.
 * Returns: Pointer to the initialized least-connections strategy.
 */
func NewLeastConnections() *LeastConnections {
	return &LeastConnections{}
}

/*
 * Select: Choose an eligible backend using the receiver routing algorithm.
 * Preconditions: Caller serializes selection; slice contains eligible initialized backends.
 * Postconditions: Selection state advances when a backend is selected; nil for an empty slice.
 * Parameters:
 *     lc (IN/OUT) - receiver providing method state.
 *     backends (IN) - backend pointer slice.
 * Returns: Pointer to selected backend, or nil if none are eligible.
 */
func (lc *LeastConnections) Select(
	backends []*backend.Backend,
) *backend.Backend {
	if len(backends) == 0 {
		return nil
	}

	// start: rotation offset for tie breaking.
	// Rotate the scan origin so equally busy backends do not always favor the same index.
	start := int(lc.current % uint64(len(backends)))

	// selected: backend selected for routing.
	selected := backends[start]
	// minConnections: smallest active count observed so far.
	minConnections := selected.ActiveRequests.Load()

	for i := 1; i < len(backends); i++ {
		// index: position in the eligible backend slice.
		index := (start + i) % len(backends)
		// b: backend under consideration.
		b := backends[index]

		// connections: observed active request count.
		connections := b.ActiveRequests.Load()

		if connections < minConnections {
			selected = b
			minConnections = connections
		}
	}

	lc.current++

	return selected
}
