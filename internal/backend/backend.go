package backend

import (
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

type Backend struct {
	Name           string
	URL            *url.URL
	Proxy          *httputil.ReverseProxy
	Weight         int
	Healthy        atomic.Bool
	ActiveRequests atomic.Int64
	TotalRequests  atomic.Uint64
	FailedRequests atomic.Uint64
}

type BackendStats struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	Weight         int    `json:"weight"`
	Healthy        bool   `json:"healthy"`
	ActiveRequests int64  `json:"active_requests"`
	TotalRequests  uint64 `json:"total_requests"`
	FailedRequests uint64 `json:"failed_requests"`
}

func (b *Backend) Snapshot() BackendStats {
	return BackendStats{
		Name:           b.Name,
		URL:            b.URL.String(),
		Weight:         b.Weight,
		Healthy:        b.Healthy.Load(),
		ActiveRequests: b.ActiveRequests.Load(),
		TotalRequests:  b.TotalRequests.Load(),
		FailedRequests: b.FailedRequests.Load(),
	}
}
