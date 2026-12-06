package health

import (
	"context"

	"gobalance/internal/backend"
	"gobalance/internal/config"
)

type Checker struct {
	pool   *backend.Pool
	config config.HealthCheckConfig
}

func NewChecker(
	pool *backend.Pool,
	cfg config.HealthCheckConfig,
) *Checker {
	return &Checker{
		pool:   pool,
		config: cfg,
	}
}

func (c *Checker) Run(ctx context.Context) {
	// TODO: Implement concurrent periodic health checks.
}
