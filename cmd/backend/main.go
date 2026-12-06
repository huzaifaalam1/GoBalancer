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
type Response struct {
	Server           string `json:"server"`
	Port             int    `json:"port"`
	Message          string `json:"message"`
	ProcessingTimeMS int64  `json:"processing_time_ms"`
}

// writeJSON sends a JSON response to the client.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON encoding error: %v", err)
	}
}

func main() {
	// Read command-line arguments.
	port := flag.Int("port", 8081, "Backend server port")
	name := flag.String("name", "backend-1", "Backend server name")

	flag.Parse()

	// Create an HTTP request router.
	mux := http.NewServeMux()

	// Endpoint 1: Return backend identity.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Received %s %s", *name, r.Method, r.URL.Path)

		writeJSON(w, http.StatusOK, Response{
			Server:  *name,
			Port:    *port,
			Message: "Request processed successfully",
		})
	})

	// Endpoint 2: Report server health.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"server": *name,
			"status": "healthy",
		})
	})

	// Endpoint 3: Simulate a time-consuming request.
	mux.HandleFunc("GET /work", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		delay := 1000

		if value := r.URL.Query().Get("delay"); value != "" {
			parsedDelay, err := strconv.Atoi(value)

			if err != nil || parsedDelay < 0 || parsedDelay > 30000 {
				http.Error(w, "Invalid delay: use 0-30000 milliseconds",
					http.StatusBadRequest)
				return
			}

			delay = parsedDelay
		}

		log.Printf("[%s] Processing work for %d ms", *name, delay)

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
	mux.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		body, err := io.ReadAll(r.Body)

		if err != nil {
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

		if contentType := r.Header.Get("Content-Type"); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}

		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	// Configure the HTTP server.
	address := fmt.Sprintf("127.0.0.1:%d", *port)

	server := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Starting %s on http://%s", *name, address)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
