package backend

import (
	"fmt"
	"net/http"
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

func NewBackend(name, rawURL string, weight int) (*Backend, error) {
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid backend URL: %w", err)
	}

	if target.Host == "" ||
		(target.Scheme != "http" && target.Scheme != "https") {
		return nil, fmt.Errorf("invalid backend URL: %s", rawURL)
	}

	if weight <= 0 {
		return nil, fmt.Errorf("backend weight must be positive")
	}

	b := &Backend{
		Name:   name,
		URL:    target,
		Weight: weight,
	}

	b.Proxy = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
		},
		ErrorHandler: func(
			w http.ResponseWriter,
			r *http.Request,
			err error,
		) {
			b.FailedRequests.Add(1)

			http.Error(
				w,
				"Backend unavailable",
				http.StatusBadGateway,
			)
		},
	}

	b.Healthy.Store(true)

	return b, nil
}
