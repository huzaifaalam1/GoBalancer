/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/backend/backend.go
 *
 * Description: Defines backend identity, reverse proxy construction, atomic counters and proxy error handling.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: Counters measure assigned requests and recorded proxy errors, not every possible HTTP failure.
 */

package backend

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

/*
 * Backend: Holds immutable backend identity, forwarding proxy and atomic runtime counters.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: backend. Dependencies (file): context, errors, fmt, log, net, net/http, net/http/httputil, net/url, sync/atomic.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewBackend.
 * Methods: Snapshot, handleProxyError.
 */
type Backend struct {
	Name           string                 // backend identifier.
	URL            *url.URL               // backend destination URL.
	Proxy          *httputil.ReverseProxy // HTTP reverse proxy.
	Weight         int                    // relative routing weight.
	Healthy        atomic.Bool            // backend eligibility flag.
	ActiveRequests atomic.Int64           // current in-flight request count.
	TotalRequests  atomic.Uint64          // cumulative assigned request count.
	FailedRequests atomic.Uint64          // cumulative recorded forwarding errors.
}

/*
 * BackendStats: Carries a copied snapshot of backend identity, health and counters for JSON consumers.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: backend. Dependencies (file): context, errors, fmt, log, net, net/http, net/http/httputil, net/url, sync/atomic.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: none.
 */
type BackendStats struct {
	Name           string `json:"name"`            // backend identifier.
	URL            string `json:"url"`             // backend destination URL.
	Weight         int    `json:"weight"`          // relative routing weight.
	Healthy        bool   `json:"healthy"`         // backend eligibility flag.
	ActiveRequests int64  `json:"active_requests"` // current in-flight request count.
	TotalRequests  uint64 `json:"total_requests"`  // cumulative assigned request count.
	FailedRequests uint64 `json:"failed_requests"` // cumulative recorded forwarding errors.
}

/*
 * Snapshot: Read current backend statistics.
 * Preconditions: Receiver is initialized.
 * Postconditions: Returns observations without changing counters; readings need not be simultaneous.
 * Parameters:
 *     b (IN) - receiver providing method state.
 * Returns: BackendStats value with the current identity and atomic counters.
 */
func (b *Backend) Snapshot() BackendStats {
	return BackendStats{
		Name:           b.Name,
		URL:            b.URL.String(),
		Weight:         b.Weight,
		Healthy:        b.Healthy.Load(),
		ActiveRequests: b.ActiveRequests.Load(),
		TotalRequests:  b.TotalRequests.Load(),
		FailedRequests: b.FailedRequests.Load(),
	}
}

/*
 * NewBackend: Validate the URL and weight and construct a backend reverse proxy.
 * Preconditions: Name, URL and weight are supplied.
 * Postconditions: On success the backend has a proxy and initial healthy state.
 * Parameters:
 *     name (IN) - backend identity.
 *     rawURL (IN) - backend address as text.
 *     weight (IN) - relative routing weight.
 * Returns: Backend pointer and nil error on success; nil pointer and validation error otherwise.
 */
func NewBackend(name, rawURL string, weight int) (*Backend, error) {
	// target: parsed backend destination; err: error returned by the operation.
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid backend URL: %w", err)
	}

	if target.Host == "" ||
		(target.Scheme != "http" && target.Scheme != "https") {
		return nil, fmt.Errorf("invalid backend URL: %s", rawURL)
	}

	if weight <= 0 {
		return nil, fmt.Errorf("backend weight must be positive")
	}

	// b: backend under consideration.
	b := &Backend{
		Name:   name,
		URL:    target,
		Weight: weight,
	}

	b.Proxy = &httputil.ReverseProxy{
		Transport: proxyTransport,

		/*
		 * Proxy rewrite callback: set the target URL and forwarding headers.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Outbound URL and forwarding headers are updated.
		 * Parameters: r (IN/OUT) - proxy request to rewrite.
		 * Returns: None.
		 */
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
		},

		ErrorHandler: b.handleProxyError,
	}

	b.Healthy.Store(true)

	return b, nil
}

/*
 * handleProxyError: Handle forwarding errors, counting failures except client cancellation.
 * Preconditions: Receiver, request and writer are valid.
 * Postconditions: Logs the error and emits 502 or 504 unless the client canceled.
 * Parameters:
 *     b (IN/OUT) - receiver providing method state.
 *     w (OUT) - HTTP response writer receiving headers and body.
 *     r (IN) - incoming HTTP request.
 *     err (IN) - forwarding error.
 * Returns: None.
 */
func (b *Backend) handleProxyError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	if errors.Is(r.Context().Err(), context.Canceled) {
		log.Printf(
			"Client canceled request to %s",
			b.Name,
		)
		return
	}

	b.FailedRequests.Add(1)

	log.Printf(
		"Proxy error | Backend: %s | Method: %s | Path: %s | Error: %v",
		b.Name,
		r.Method,
		r.URL.Path,
		err,
	)

	// netErr: network error used to detect timeouts.
	var netErr net.Error

	if errors.Is(err, context.DeadlineExceeded) ||
		(errors.As(err, &netErr) && netErr.Timeout()) {
		http.Error(
			w,
			"Backend request timed out",
			http.StatusGatewayTimeout,
		)
		return
	}

	http.Error(
		w,
		"Backend unavailable",
		http.StatusBadGateway,
	)
}
