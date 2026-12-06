package balancer

import "gobalance/internal/backend"

type LeastConnections struct {
	current uint64
}

func NewLeastConnections() *LeastConnections {
	return &LeastConnections{}
}

func (lc *LeastConnections) Select(
	backends []*backend.Backend,
) *backend.Backend {
	if len(backends) == 0 {
		return nil
	}

	start := int(lc.current % uint64(len(backends)))

	selected := backends[start]
	minConnections := selected.ActiveRequests.Load()

	for i := 1; i < len(backends); i++ {
		index := (start + i) % len(backends)
		b := backends[index]

		connections := b.ActiveRequests.Load()

		if connections < minConnections {
			selected = b
			minConnections = connections
		}
	}

	lc.current++

	return selected
}
