/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/backend/transport.go
 *
 * Description: Configures the shared HTTP transport, connection pooling and timeouts.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package backend

import (
	"net"
	"net/http"
	"time"
)

// proxyTransport: shared connection-pooling HTTP transport.
var proxyTransport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout:   3 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,

	MaxIdleConns:          100,
	MaxIdleConnsPerHost:   20,
	IdleConnTimeout:       90 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
	TLSHandshakeTimeout:   5 * time.Second,
	ForceAttemptHTTP2:     true,
}
