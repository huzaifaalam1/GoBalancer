/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: cmd/backend/main.go
 *
 * Description: Runs a configurable loopback HTTP backend with identity, health, delayed work and echo endpoints.
 * Operational requirements: Go 1.27.4; run from the repository root. Use --port and --name to configure the backend instance.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Response represents the JSON returned by a backend server.
/*
 * Response: Represents the simulated backend JSON response.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: main. Dependencies (file): encoding/json, flag, fmt, io, log, net/http, strconv, time.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: none.
 */
type Response struct {
	Server           string `json:"server"`             // responding backend name.
	Port             int    `json:"port"`               // TCP listening port.
	Message          string `json:"message"`            // response message.
	ProcessingTimeMS int64  `json:"processing_time_ms"` // simulated processing duration in milliseconds.
}

// writeJSON sends a JSON response to the client.
/*
 * writeJSON: Encode data as JSON and write the specified HTTP status.
 * Preconditions: Response writer is usable; data is JSON-encodable.
 * Postconditions: Headers and status are written; encoding errors are logged.
 * Parameters:
 *     w (OUT) - HTTP response writer receiving headers and body.
 *     status (IN) - HTTP status code.
 *     data (IN) - payload to encode.
 * Returns: None.
 */
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// err: error returned by the operation.
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON encoding error: %v", err)
	}
}

/*
 * main: Initialize and run the executable.
 * Preconditions: Required configuration or command-line settings are available.
 * Postconditions: The server runs until termination or a fatal startup/runtime error.
 * Parameters: None.
 * Returns: None.
 */
func main() {
	// Read command-line arguments.
	// port: backend listening port flag.
	port := flag.Int("port", 8081, "Backend server port")
	// name: backend or test case name.
	name := flag.String("name", "backend-1", "Backend server name")

	flag.Parse()

	// Create an HTTP request router.
	// mux: HTTP route multiplexer.
	mux := http.NewServeMux()

	// Endpoint 1: Return backend identity.
	/*
	 * Identity handler: return backend name and port.
	 * Preconditions: HTTP server supplies a valid request and response writer.
	 * Postconditions: Writes the fixture response unless request cancellation ends processing.
	 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
	 * Returns: None.
	 */
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Received %s %s", *name, r.Method, r.URL.Path)

		writeJSON(w, http.StatusOK, Response{
			Server:  *name,
			Port:    *port,
			Message: "Request processed successfully",
		})
	})

	// Endpoint 2: Report server health.
	/*
	 * Health handler: return HTTP 200 and health information.
	 * Preconditions: HTTP server supplies a valid request and response writer.
	 * Postconditions: Writes the fixture response unless request cancellation ends processing.
	 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
	 * Returns: None.
	 */
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"server": *name,
			"status": "healthy",
		})
	})

	// Endpoint 3: Simulate a time-consuming request.
	/*
	 * Work handler: validate delay and simulate cancellable work.
	 * Preconditions: HTTP server supplies a valid request and response writer.
	 * Postconditions: Writes the fixture response unless request cancellation ends processing.
	 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
	 * Returns: None.
	 */
	mux.HandleFunc("GET /work", func(w http.ResponseWriter, r *http.Request) {
		// start: request start time for elapsed-duration calculation.
		start := time.Now()

		// delay: simulated work duration in milliseconds.
		delay := 1000

		// value: raw delay query parameter.
		if value := r.URL.Query().Get("delay"); value != "" {
			// parsedDelay: validated work delay in milliseconds; err: error returned by the operation.
			parsedDelay, err := strconv.Atoi(value)

			if err != nil || parsedDelay < 0 || parsedDelay > 30000 {
				http.Error(w, "Invalid delay: use 0-30000 milliseconds",
					http.StatusBadRequest)
				return
			}

			delay = parsedDelay
		}

		log.Printf("[%s] Processing work for %d ms", *name, delay)

		// timer: simulated work completion timer.
		timer := time.NewTimer(time.Duration(delay) * time.Millisecond)
		defer timer.Stop()

		select {
		case <-timer.C:
			// Simulated work completed.
		case <-r.Context().Done():
			log.Printf("[%s] Request cancelled", *name)
			return
		}

		writeJSON(w, http.StatusOK, Response{
			Server:           *name,
			Port:             *port,
			Message:          "Work completed successfully",
			ProcessingTimeMS: time.Since(start).Milliseconds(),
		})
	})

	// Endpoint 4: Echo the submitted request body.
	/*
	 * Echo handler: enforce a body limit and return the submitted data.
	 * Preconditions: HTTP server supplies a valid request and response writer.
	 * Postconditions: Writes the fixture response unless request cancellation ends processing.
	 * Parameters: w (OUT) - response writer; r (IN) - HTTP request.
	 * Returns: None.
	 */
	mux.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		// body: response or request body bytes; err: error returned by the operation.
		body, err := io.ReadAll(r.Body)

		if err != nil {
			// ok: successful type assertion flag.
			if _, ok := err.(*http.MaxBytesError); ok {
				http.Error(w, "Request body too large",
					http.StatusRequestEntityTooLarge)
			} else {
				http.Error(w, "Unable to read request body",
					http.StatusBadRequest)
			}
			return
		}

		w.Header().Set("X-Backend-Server", *name)

		// contentType: incoming Content-Type header.
		if contentType := r.Header.Get("Content-Type"); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}

		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	// Configure the HTTP server.
	// address: listening address.
	address := fmt.Sprintf("127.0.0.1:%d", *port)

	// server: HTTP server instance.
	server := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Starting %s on http://%s", *name, address)

	// err: error returned by the operation.
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
