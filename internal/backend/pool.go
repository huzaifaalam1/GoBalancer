package backend

import "sync"

type Pool struct {
	backends []*Backend
	mu       sync.Mutex
}

func NewPool(backends []*Backend) *Pool {
	return &Pool{
		backends: append([]*Backend(nil), backends...),
	}
}

func (p *Pool) Backends() []*Backend {
	return append([]*Backend(nil), p.backends...)
}

func (p *Pool) SetHealth(b *Backend, healthy bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	b.Healthy.Store(healthy)
}

func (p *Pool) Snapshot() []BackendStats {
	stats := make([]BackendStats, 0, len(p.backends))

	for _, b := range p.backends {
		stats = append(stats, b.Snapshot())
	}

	return stats
}

func (p *Pool) Acquire(
	selectBackend func([]*Backend) *Backend,
) *Backend {
	p.mu.Lock()
	defer p.mu.Unlock()

	healthy := make([]*Backend, 0, len(p.backends))

	for _, b := range p.backends {
		if b.Healthy.Load() {
			healthy = append(healthy, b)
		}
	}

	if len(healthy) == 0 {
		return nil
	}

	selected := selectBackend(healthy)

	if selected != nil {
		selected.ActiveRequests.Add(1)
		selected.TotalRequests.Add(1)
	}

	return selected
}

func (p *Pool) Release(b *Backend) {
	b.ActiveRequests.Add(-1)
}
