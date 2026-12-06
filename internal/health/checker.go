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
type Checker struct {
	pool   *backend.Pool
	config config.HealthCheckConfig
	client *http.Client
}

// NewChecker creates a health checker using the provided configuration.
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
func (c *Checker) Run(ctx context.Context) {
	interval := time.Duration(c.config.IntervalSeconds) * time.Second

	log.Printf(
		"[HEALTH] Starting health checker (interval=%s, timeout=%s)",
		interval,
		c.client.Timeout,
	)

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
func (c *Checker) checkAll(ctx context.Context) {
	var wg sync.WaitGroup

	for _, b := range c.pool.Backends() {
		wg.Add(1)

		go func(server *backend.Backend) {
			defer wg.Done()

			c.checkBackend(ctx, server)
		}(b)
	}

	// Wait for every backend check to finish.
	wg.Wait()
}

// checkBackend performs a health check on one backend.
func (c *Checker) checkBackend(
	ctx context.Context,
	b *backend.Backend,
) {
	if ctx.Err() != nil {
		return
	}

	// Copy the URL so that the original backend URL is not modified.
	healthURL := *b.URL

	healthURL.Path = c.config.Path
	healthURL.RawPath = ""
	healthURL.RawQuery = ""
	healthURL.Fragment = ""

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
	healthy := resp.StatusCode == http.StatusOK

	c.updateHealth(b, healthy, resp.Status)
}

// updateHealth updates the shared backend pool and logs state changes.
func (c *Checker) updateHealth(
	b *backend.Backend,
	healthy bool,
	reason string,
) {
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
