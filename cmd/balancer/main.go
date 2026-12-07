/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: cmd/balancer/main.go
 *
 * Description: Loads configuration, constructs the shared pool and routing strategy, and runs the proxy, health checker and local admin server with coordinated shutdown.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: Admin server binds to loopback; dashboard assets are resolved relative to the working directory.
 */

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gobalance/internal/backend"
	"gobalance/internal/balancer"
	"gobalance/internal/config"
	"gobalance/internal/health"
	"gobalance/internal/metrics"
)

/*
 * main: Initialize and run the executable.
 * Preconditions: Required configuration or command-line settings are available.
 * Postconditions: The server runs until termination or a fatal startup/runtime error.
 * Parameters: None.
 * Returns: None.
 */
func main() {
	// configPath: path flag for configuration input.
	configPath := flag.String(
		"config",
		"config.json",
		"Path to configuration file",
	)

	flag.Parse()

	// cfg: configuration values; err: error returned by the operation.
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	// pool: shared backend pool; err: error returned by the operation.
	pool, err := initializeBackends(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// strategy: routing selection implementation; err: error returned by the operation.
	strategy, err := initializeStrategy(cfg.Algorithm)
	if err != nil {
		log.Fatal(err)
	}

	// lb: load balancer HTTP handler.
	lb := balancer.NewBalancer(pool, strategy)

	// checker: backend health checker.
	checker := health.NewChecker(pool, cfg.HealthCheck)
	// collector: metrics handler.
	collector := metrics.NewMetrics(pool, cfg.Algorithm)

	// server: HTTP server instance.
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           lb,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// adminServer: loopback administrative HTTP server.
	adminServer := initializeAdminServer(cfg.AdminPort, collector)

	log.Printf("GoBalancer starting on port %d", cfg.Port)
	log.Printf("Algorithm: %s", cfg.Algorithm)
	log.Printf("Configured backends: %d", len(cfg.Backends))
	log.Printf("Admin dashboard: http://127.0.0.1:%d", cfg.AdminPort)

	// err: error returned by the operation.
	if err := runServers(server, adminServer, checker); err != nil {
		log.Fatal(err)
	}
}

/*
 * initializeBackends: Construct a shared pool from configured backend entries.
 * Preconditions: Configuration is non-nil and validated.
 * Postconditions: Constructed backends initially require a successful health check.
 * Parameters:
 *     cfg (IN) - configuration values.
 * Returns: Initialized pool pointer and nil, or nil and a backend construction error.
 */
func initializeBackends(cfg *config.Config) (*backend.Pool, error) {
	// backends: backend slice.
	backends := make([]*backend.Backend, 0, len(cfg.Backends))

	// entry: configured backend entry.
	for _, entry := range cfg.Backends {
		// b: backend under consideration; err: error returned by the operation.
		b, err := backend.NewBackend(
			entry.Name,
			entry.URL,
			entry.Weight,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"failed to initialize backend %s: %w",
				entry.Name,
				err,
			)
		}

		// Backends must pass a health check before receiving traffic.
		b.Healthy.Store(false)

		backends = append(backends, b)

		log.Printf(
			"Registered backend: %s | URL: %s | Weight: %d",
			b.Name,
			b.URL,
			b.Weight,
		)
	}

	return backend.NewPool(backends), nil
}

/*
 * initializeStrategy: Choose the routing implementation named by algorithm.
 * Preconditions: Algorithm is a configuration string.
 * Postconditions: A supported strategy is constructed or an error is returned.
 * Parameters:
 *     algorithm (IN) - configured routing algorithm name.
 * Returns: Initialized Strategy and nil, or nil and an unsupported-algorithm error.
 */
func initializeStrategy(algorithm string) (balancer.Strategy, error) {
	switch algorithm {
	case "round-robin":
		return balancer.NewRoundRobin(), nil

	case "weighted-round-robin":
		return balancer.NewWeightedRoundRobin(), nil

	case "least-connections":
		return balancer.NewLeastConnections(), nil

	default:
		return nil, fmt.Errorf(
			"unsupported algorithm: %s",
			algorithm,
		)
	}
}

/*
 * initializeAdminServer: Register the metrics endpoint and static dashboard on a loopback HTTP server.
 * Preconditions: Collector is initialized; port is valid.
 * Postconditions: Server is configured but not started.
 * Parameters:
 *     port (IN) - TCP listening port.
 *     collector (IN) - metrics handler.
 * Returns: Pointer to the configured administrative HTTP server.
 */
func initializeAdminServer(
	port int,
	collector *metrics.Metrics,
) *http.Server {
	// mux: HTTP route multiplexer.
	mux := http.NewServeMux()

	mux.Handle("/admin/stats", collector)
	mux.Handle("/", http.FileServer(http.Dir("web")))

	return &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

/*
 * runServers: Run both HTTP servers and the checker until a signal or server exit.
 * Preconditions: Servers and checker are initialized.
 * Postconditions: Checker is canceled and HTTP shutdown is attempted.
 * Parameters:
 *     server (IN) - HTTP server to run or shut down.
 *     adminServer (IN) - administrative HTTP server.
 *     checker (IN) - health checker.
 * Returns: Nil on clean shutdown or an error describing server or shutdown failure.
 */
func runServers(
	server *http.Server,
	adminServer *http.Server,
	checker *health.Checker,
) error {
	// ctx: context controlling cancellation; stop: function canceling signal notification.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// servers: HTTP servers managed by the application.
	servers := []*http.Server{server, adminServer}
	// serverErrors: channel receiving server exit results.
	serverErrors := make(chan error, len(servers))
	// checkerDone: channel closed when health checking exits.
	checkerDone := make(chan struct{})

	// Start the background health checker.
	/*
	 * Health worker: run the checker and signal completion.
	 * Preconditions: Enclosing operation has initialized the captured state.
	 * Postconditions: Reports completion through the captured channel.
	 * Parameters: None.
	 * Returns: None.
	 */
	go func() {
		defer close(checkerDone)
		checker.Run(ctx)
	}()

	// Start both HTTP servers concurrently.
	// srv: HTTP server being processed.
	for _, srv := range servers {
		/*
		 * Server worker: listen and report the HTTP server result.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Reports completion through the captured channel.
		 * Parameters: s (IN/OUT) - HTTP server managed by this worker.
		 * Returns: None.
		 */
		go func(s *http.Server) {
			// err: error returned by the operation.
			err := s.ListenAndServe()

			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				serverErrors <- fmt.Errorf(
					"server %s failed: %w",
					s.Addr,
					err,
				)
				return
			}

			serverErrors <- nil
		}(srv)
	}

	// runErr: accumulated application lifecycle error.
	var runErr error

	select {
	case runErr = <-serverErrors:
		if runErr != nil {
			log.Printf("Server error: %v", runErr)
		}

	case <-ctx.Done():
		log.Println("Shutdown signal received")
	}

	// Cancel the health checker and restore signal handling.
	stop()

	// shutdownCtx: bounded graceful shutdown context; cancel: function canceling the associated context.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	log.Println("Waiting for active requests to finish...")

	// shutdownErrors: channel receiving shutdown results.
	shutdownErrors := make(chan error, len(servers))

	// Shut down both HTTP servers concurrently.
	// srv: HTTP server being processed.
	for _, srv := range servers {
		/*
		 * Shutdown worker: stop one server and report the shutdown result.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Reports completion through the captured channel.
		 * Parameters: s (IN/OUT) - HTTP server managed by this worker.
		 * Returns: None.
		 */
		go func(s *http.Server) {
			shutdownErrors <- shutdownServer(shutdownCtx, s)
		}(srv)
	}

	for range servers {
		runErr = errors.Join(runErr, <-shutdownErrors)
	}

	// Wait for the health checker to finish.
	<-checkerDone

	if runErr != nil {
		return runErr
	}

	log.Println("GoBalancer shut down successfully")

	return nil
}

/*
 * shutdownServer: Gracefully shut down a server, closing it if shutdown fails.
 * Preconditions: Server and shutdown context are non-nil.
 * Postconditions: Shutdown is attempted; failure triggers forced close.
 * Parameters:
 *     ctx (IN) - context controlling cancellation and deadlines.
 *     server (IN) - HTTP server to run or shut down.
 * Returns: Nil on graceful shutdown, or an error describing the shutdown failure.
 */
func shutdownServer(ctx context.Context, server *http.Server) error {
	// err: error returned by the operation.
	if err := server.Shutdown(ctx); err != nil {
		server.Close()

		return fmt.Errorf(
			"graceful shutdown failed for %s: %w",
			server.Addr,
			err,
		)
	}

	return nil
}
