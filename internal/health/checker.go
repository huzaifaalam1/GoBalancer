/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/health/checker.go
 *
 * Description: Checks backend HTTP health concurrently with bounded timeouts, cancellation and transition logging.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: Health transitions are detected at polling intervals; short outages may be missed.
 */

package health

import (
	"context"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"gobalance/internal/backend"
	"gobalance/internal/config"
)

// Checker monitors the availability of backend servers.
/*
 * Checker: Owns the shared pool, health settings and reusable HTTP client.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: health. Dependencies (file): context, io, log, net/http, sync, time, gobalance/internal/backend, gobalance/internal/config.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: NewChecker.
 * Methods: Run, checkAll, checkBackend, updateHealth.
 */
type Checker struct {
	pool   *backend.Pool            // shared backend pool.
	config config.HealthCheckConfig // health check configuration.
	client *http.Client             // HTTP client.
}

// NewChecker creates a health checker using the provided configuration.
/*
 * NewChecker: Create an HTTP health checker with defaults and bounded client timeout.
 * Preconditions: Pool is initialized.
 * Postconditions: Checker retains configuration and does not follow redirects.
 * Parameters:
 *     pool (IN) - shared backend pool.
 *     cfg (IN) - configuration values.
 * Returns: Pointer to the configured Checker.
 */
func NewChecker(
	pool *backend.Pool,
	cfg config.HealthCheckConfig,
) *Checker {

	// Apply safe defaults if the configuration is invalid.
	if cfg.IntervalSeconds <= 0 {
		cfg.IntervalSeconds = 3
	}

	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 1
	}

	if cfg.Path == "" {
		cfg.Path = "/health"
	}

	return &Checker{
		pool:   pool,
		config: cfg,
		client: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,

			// Do not follow redirects during health checks.
			/*
			 * Redirect policy callback: prevent following health-check redirects.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: The client is instructed to return the redirect response.
			 * Parameters: req (IN) - proposed request; via (IN) - earlier requests.
			 * Returns: http.ErrUseLastResponse.
			 */
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Run starts periodic health checks until the context is cancelled.
/*
 * Run: Perform an immediate check followed by periodic checks until cancellation.
 * Preconditions: Checker and context are initialized.
 * Postconditions: Checks stop when context is canceled.
 * Parameters:
 *     c (IN/OUT) - receiver providing method state.
 *     ctx (IN) - context controlling cancellation and deadlines.
 * Returns: None.
 */
func (c *Checker) Run(ctx context.Context) {
	// interval: duration between checks.
	interval := time.Duration(c.config.IntervalSeconds) * time.Second

	log.Printf(
		"[HEALTH] Starting health checker (interval=%s, timeout=%s)",
		interval,
		c.client.Timeout,
	)

	// ticker: periodic health-check timer.
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Perform an initial health check immediately.
	c.checkAll(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Println("[HEALTH] Health checker stopped")
			return

		case <-ticker.C:
			c.checkAll(ctx)
		}
	}
}

// checkAll checks all backend servers concurrently.
/*
 * checkAll: Check all backends concurrently and wait for completion.
 * Preconditions: Checker and context are initialized.
 * Postconditions: All goroutines in the check cycle finish.
 * Parameters:
 *     c (IN/OUT) - receiver providing method state.
 *     ctx (IN) - context controlling cancellation and deadlines.
 * Returns: None.
 */
func (c *Checker) checkAll(ctx context.Context) {
	// wg: wait group tracking concurrent workers.
	var wg sync.WaitGroup

	// b: backend under consideration.
	for _, b := range c.pool.Backends() {
		wg.Add(1)

		/*
		 * Health worker: probe one backend and decrement the wait group.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Health check finishes and worker completion is signaled.
		 * Parameters: server (IN/OUT) - backend to probe.
		 * Returns: None.
		 */
		go func(server *backend.Backend) {
			defer wg.Done()

			c.checkBackend(ctx, server)
		}(b)
	}

	// Wait for every backend check to finish.
	wg.Wait()
}

// checkBackend performs a health check on one backend.
/*
 * checkBackend: Probe one backend health endpoint and process status and body-read errors.
 * Preconditions: Backend has a valid URL; checker and context are initialized.
 * Postconditions: Health is updated unless cancellation prevents completion.
 * Parameters:
 *     c (IN/OUT) - receiver providing method state.
 *     ctx (IN) - context controlling cancellation and deadlines.
 *     b (IN/OUT) - backend to inspect or update.
 * Returns: None.
 */
func (c *Checker) checkBackend(
	ctx context.Context,
	b *backend.Backend,
) {
	if ctx.Err() != nil {
		return
	}

	// Copy the URL so that the original backend URL is not modified.
	// healthURL: copy of backend URL for health probing.
	healthURL := *b.URL

	healthURL.Path = c.config.Path
	healthURL.RawPath = ""
	healthURL.RawQuery = ""
	healthURL.Fragment = ""

	// req: HTTP request; err: error returned by the operation.
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		healthURL.String(),
		nil,
	)

	if err != nil {
		c.updateHealth(b, false, err.Error())
		return
	}

	// Send the health-check request.
	// resp: HTTP response; err: error returned by the operation.
	resp, err := c.client.Do(req)

	if err != nil {
		// Cancellation during shutdown is not a backend failure.
		if ctx.Err() != nil {
			return
		}

		c.updateHealth(b, false, err.Error())
		return
	}

	defer resp.Body.Close()

	// Drain a small health response to allow connection reuse.
	// err: error returned by the operation.
	if _, err := io.Copy(io.Discard, io.LimitReader(resp.Body, 4096)); err != nil {
		if ctx.Err() == nil {
			c.updateHealth(b, false, err.Error())
		}

		return
	}

	if ctx.Err() != nil {
		return
	}

	// A healthy backend must return HTTP 200.
	// healthy: observed HTTP health result.
	healthy := resp.StatusCode == http.StatusOK

	c.updateHealth(b, healthy, resp.Status)
}

// updateHealth updates the shared backend pool and logs state changes.
/*
 * updateHealth: Store backend health through the pool and log transitions.
 * Preconditions: Backend belongs to the pool.
 * Postconditions: Health is stored; unchanged states are not logged.
 * Parameters:
 *     c (IN/OUT) - receiver providing method state.
 *     b (IN/OUT) - backend to inspect or update.
 *     healthy (IN) - desired availability state.
 *     reason (IN) - diagnostic reason for the health transition.
 * Returns: None.
 */
func (c *Checker) updateHealth(
	b *backend.Backend,
	healthy bool,
	reason string,
) {
	// previousHealth: health state before the update.
	previousHealth := b.Healthy.Load()

	// Use the shared pool method to synchronize with routing decisions.
	c.pool.SetHealth(b, healthy)

	// Only log when the backend's health status changes.
	if previousHealth == healthy {
		return
	}

	if healthy {
		log.Printf(
			"[HEALTH] %s (%s) is now HEALTHY",
			b.Name,
			b.URL.String(),
		)
	} else {
		log.Printf(
			"[HEALTH] %s (%s) is now UNHEALTHY: %s",
			b.Name,
			b.URL.String(),
			reason,
		)
	}
}
