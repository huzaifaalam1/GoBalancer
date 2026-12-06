package metrics

import (
	"net/http"

	"gobalance/internal/backend"
)

type Metrics struct {
	pool      *backend.Pool
	algorithm string
}

func NewMetrics(
	pool *backend.Pool,
	algorithm string,
) *Metrics {
	return &Metrics{
		pool:      pool,
		algorithm: algorithm,
	}
}

func (m *Metrics) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	// TODO: Return backend statistics as JSON.

	http.Error(w, "Not implemented", http.StatusNotImplemented)
}
