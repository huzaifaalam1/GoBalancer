package balancer

import (
	"net/http"

	"gobalance/internal/backend"
)

type Balancer struct {
	pool     *backend.Pool
	strategy Strategy
}

func NewBalancer(
	pool *backend.Pool,
	strategy Strategy,
) *Balancer {
	return &Balancer{
		pool:     pool,
		strategy: strategy,
	}
}

func (b *Balancer) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	selected := b.pool.Acquire(b.strategy.Select)

	if selected == nil {
		http.Error(
			w,
			"No healthy backends available",
			http.StatusServiceUnavailable,
		)
		return
	}

	defer b.pool.Release(selected)

	selected.Proxy.ServeHTTP(w, r)
}
