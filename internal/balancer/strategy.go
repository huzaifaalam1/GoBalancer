/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/strategy.go
 *
 * Description: Defines the selection contract for routing algorithms.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import "gobalance/internal/backend"

/*
 * Strategy: Specifies selection of one eligible backend; implementations rely on caller serialization.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: balancer. Dependencies (file): gobalance/internal/backend.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: Select.
 */
type Strategy interface {
	/*
	 * Select: Choose one backend from the eligible candidates.
	 * Preconditions: Caller serializes access to strategy state.
	 * Postconditions: Implementation may advance selection state.
	 * Parameters: backends (IN) - initialized eligible backend pointers.
	 * Returns: Selected backend pointer or nil if there is no candidate.
	 */
	Select(backends []*backend.Backend) *backend.Backend
}
