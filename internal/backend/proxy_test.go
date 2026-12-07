/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/backend/proxy_test.go
 *
 * Description: Tests proxy behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package backend

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

/*
 * TestProxyUnavailableBackend: Verify unreachable targets return HTTP 502 and increment the failure counter.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestProxyUnavailableBackend(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(http.HandlerFunc(
		/*
		 * Proxy fixture handler: simulate the target response required by TestProxyUnavailableBackend.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))

	// target: parsed backend destination.
	target := server.URL
	server.Close()

	// b: backend under consideration; err: error returned by the operation.
	b, err := NewBackend("unavailable-backend", target, 1)
	if err != nil {
		t.Fatal(err)
	}

	// req: HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// rec: HTTP response recorder.
	rec := httptest.NewRecorder()

	b.Proxy.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("expected 502, got %d", rec.Code)
	}

	if b.FailedRequests.Load() != 1 {
		t.Error("expected one failed request")
	}
}

/*
 * TestProxyBackendTimeout: Verify response-header timeout returns HTTP 504 and increments the failure counter.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestProxyBackendTimeout(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(http.HandlerFunc(
		/*
		 * Proxy fixture handler: simulate the target response required by TestProxyBackendTimeout.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(2 * time.Second):
				w.WriteHeader(http.StatusOK)
			}
		},
	))
	defer server.Close()

	// b: backend under consideration; err: error returned by the operation.
	b, err := NewBackend("slow-backend", server.URL, 1)
	if err != nil {
		t.Fatal(err)
	}

	// transport: HTTP transport controlling forwarding behavior.
	transport := proxyTransport.Clone()
	transport.ResponseHeaderTimeout = 100 * time.Millisecond
	defer transport.CloseIdleConnections()

	b.Proxy.Transport = transport

	// req: HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// rec: HTTP response recorder.
	rec := httptest.NewRecorder()

	b.Proxy.ServeHTTP(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("expected 504, got %d", rec.Code)
	}

	if b.FailedRequests.Load() != 1 {
		t.Error("expected one failed request")
	}
}

/*
 * TestProxyClientCancellation: Verify client cancellation is not counted as a backend failure.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestProxyClientCancellation(t *testing.T) {
	// server: HTTP server instance.
	server := httptest.NewServer(http.HandlerFunc(
		/*
		 * Proxy fixture handler: simulate the target response required by TestProxyClientCancellation.
		 * Preconditions: HTTP server supplies a valid request and response writer.
		 * Postconditions: Writes the fixture response unless request cancellation ends processing.
		 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
		 * Returns: None.
		 */
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	// b: backend under consideration; err: error returned by the operation.
	b, err := NewBackend("canceled-backend", server.URL, 1)
	if err != nil {
		t.Fatal(err)
	}

	// ctx: context controlling cancellation; cancel: function canceling the associated context.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// req: HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(ctx)

	// rec: HTTP response recorder.
	rec := httptest.NewRecorder()

	b.Proxy.ServeHTTP(rec, req)

	if b.FailedRequests.Load() != 0 {
		t.Error("client cancellation should not count as a backend failure")
	}
}
