/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/round_robin.go
 *
 * Description: Cycles through eligible backends using a rotating counter.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import "gobalance/internal/backend"

/*
 * RoundRobin: Tracks a rotating cursor for equal-share selection.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: balancer. Dependencies (file): gobalance/internal/backend.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewRoundRobin.
 * Methods: Select.
 */
type RoundRobin struct {
	current uint64 // rotating selection cursor.
}

/*
 * NewRoundRobin: Create a round-robin strategy with a zero cursor.
 * Preconditions: None.
 * Postconditions: Returns an initialized strategy.
 * Parameters: None.
 * Returns: Pointer to the initialized round-robin strategy.
 */
func NewRoundRobin() *RoundRobin {
	return &RoundRobin{}
}

/*
 * Select: Choose an eligible backend using the receiver routing algorithm.
 * Preconditions: Caller serializes selection; slice contains eligible initialized backends.
 * Postconditions: Selection state advances when a backend is selected; nil for an empty slice.
 * Parameters:
 *     rr (IN/OUT) - receiver providing method state.
 *     backends (IN) - backend pointer slice.
 * Returns: Pointer to selected backend, or nil if none are eligible.
 */
func (rr *RoundRobin) Select(
	backends []*backend.Backend,
) *backend.Backend {
	if len(backends) == 0 {
		return nil
	}

	// index: position in the eligible backend slice.
	index := rr.current % uint64(len(backends))
	rr.current++

	return backends[index]
}
