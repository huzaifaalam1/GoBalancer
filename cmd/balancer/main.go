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

func main() {
	configPath := flag.String(
		"config",
		"config.json",
		"Path to configuration file",
	)

	flag.Parse()

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	pool, err := initializeBackends(cfg)
	if err != nil {
		log.Fatal(err)
	}

	strategy, err := initializeStrategy(cfg.Algorithm)
	if err != nil {
		log.Fatal(err)
	}

	lb := balancer.NewBalancer(pool, strategy)

	checker := health.NewChecker(pool, cfg.HealthCheck)
	collector := metrics.NewMetrics(pool, cfg.Algorithm)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           lb,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	adminServer := initializeAdminServer(cfg.AdminPort, collector)

	log.Printf("GoBalancer starting on port %d", cfg.Port)
	log.Printf("Algorithm: %s", cfg.Algorithm)
	log.Printf("Configured backends: %d", len(cfg.Backends))
	log.Printf("Admin dashboard: http://127.0.0.1:%d", cfg.AdminPort)

	if err := runServers(server, adminServer, checker); err != nil {
		log.Fatal(err)
	}
}

func initializeBackends(cfg *config.Config) (*backend.Pool, error) {
	backends := make([]*backend.Backend, 0, len(cfg.Backends))

	for _, entry := range cfg.Backends {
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

func initializeAdminServer(
	port int,
	collector *metrics.Metrics,
) *http.Server {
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

func runServers(
	server *http.Server,
	adminServer *http.Server,
	checker *health.Checker,
) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	servers := []*http.Server{server, adminServer}
	serverErrors := make(chan error, len(servers))
	checkerDone := make(chan struct{})

	// Start the background health checker.
	go func() {
		defer close(checkerDone)
		checker.Run(ctx)
	}()

	// Start both HTTP servers concurrently.
	for _, srv := range servers {
		go func(s *http.Server) {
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

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	log.Println("Waiting for active requests to finish...")

	shutdownErrors := make(chan error, len(servers))

	// Shut down both HTTP servers concurrently.
	for _, srv := range servers {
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

func shutdownServer(ctx context.Context, server *http.Server) error {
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
