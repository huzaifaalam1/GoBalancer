/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/weighted_round_robin.go
 *
 * Description: Implements smooth weighted round robin using accumulated backend weights.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import "gobalance/internal/backend"

/*
 * WeightedRoundRobin: Tracks accumulated weights to distribute requests proportionally and smoothly.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: balancer. Dependencies (file): gobalance/internal/backend.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewWeightedRoundRobin.
 * Methods: Select.
 */
type WeightedRoundRobin struct {
	currentWeights map[*backend.Backend]int // accumulated weight by backend.
}

/*
 * NewWeightedRoundRobin: Create a weighted strategy with an empty accumulated-weight map.
 * Preconditions: None.
 * Postconditions: Returns an initialized strategy.
 * Parameters: None.
 * Returns: Pointer to the initialized weighted strategy.
 */
func NewWeightedRoundRobin() *WeightedRoundRobin {
	return &WeightedRoundRobin{
		currentWeights: make(map[*backend.Backend]int),
	}
}

/*
 * Select: Choose an eligible backend using the receiver routing algorithm.
 * Preconditions: Strategy is initialized; caller serializes selection; slice contains eligible backends with positive weights.
 * Postconditions: Selection state advances when a backend is selected; nil for an empty slice.
 * Parameters:
 *     wrr (IN/OUT) - receiver providing method state.
 *     backends (IN) - backend pointer slice.
 * Returns: Pointer to selected backend, or nil if none are eligible.
 */
func (wrr *WeightedRoundRobin) Select(
	backends []*backend.Backend,
) *backend.Backend {
	if len(backends) == 0 {
		return nil
	}

	// selected: backend selected for routing.
	var selected *backend.Backend
	// totalWeight: sum of eligible backend weights.
	totalWeight := 0

	// b: backend under consideration.
	for _, b := range backends {
		// Accumulate each eligible backend weight for this selection.
		wrr.currentWeights[b] += b.Weight
		totalWeight += b.Weight

		if selected == nil ||
			wrr.currentWeights[b] > wrr.currentWeights[selected] {
			selected = b
		}
	}

	// Charge the selected backend the full eligible weight sum to smooth future selections.
	wrr.currentWeights[selected] -= totalWeight

	return selected
}
