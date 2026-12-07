/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/balancer/balancer.go
 *
 * Description: Acquires an eligible backend, forwards HTTP requests and releases active request accounting.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package balancer

import (
	"net/http"

	"gobalance/internal/backend"
)

/*
 * Balancer: Implements http.Handler to forward requests using a shared pool and strategy.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: balancer. Dependencies (file): net/http, gobalance/internal/backend.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewBalancer.
 * Methods: ServeHTTP.
 */
type Balancer struct {
	pool     *backend.Pool // shared backend pool.
	strategy Strategy      // routing selection implementation.
}

/*
 * NewBalancer: Create a proxy handler using the supplied pool and strategy.
 * Preconditions: Pool and strategy are initialized.
 * Postconditions: Handler shares the supplied pool and strategy.
 * Parameters:
 *     pool (IN) - shared backend pool.
 *     strategy (IN) - routing strategy.
 * Returns: Pointer to the initialized HTTP handler.
 */
func NewBalancer(
	pool *backend.Pool,
	strategy Strategy,
) *Balancer {
	return &Balancer{
		pool:     pool,
		strategy: strategy,
	}
}

/*
 * ServeHTTP: Acquire a healthy backend and forward the request, or return HTTP 503.
 * Preconditions: Receiver, request and response writer are initialized.
 * Postconditions: Releases acquired backend accounting after forwarding.
 * Parameters:
 *     b (IN/OUT) - receiver providing method state.
 *     w (OUT) - HTTP response writer receiving headers and body.
 *     r (IN) - incoming HTTP request.
 * Returns: None.
 */
func (b *Balancer) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	// selected: backend selected for routing.
	selected := b.pool.Acquire(b.strategy.Select)

	if selected == nil {
		http.Error(
			w,
			"No healthy backends available",
			http.StatusServiceUnavailable,
		)
		return
	}

	defer b.pool.Release(selected)

	selected.Proxy.ServeHTTP(w, r)
}
