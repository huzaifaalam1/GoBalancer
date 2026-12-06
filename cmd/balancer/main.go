package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"gobalance/internal/backend"
	"gobalance/internal/balancer"
	"gobalance/internal/config"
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

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           lb,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("GoBalancer starting on port %d", cfg.Port)
	log.Printf("Algorithm: %s", cfg.Algorithm)
	log.Printf("Configured backends: %d", len(cfg.Backends))

	if err := server.ListenAndServe(); err != nil {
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
