package balancer

import "gobalance/internal/backend"

type RoundRobin struct {
	current uint64
}

func NewRoundRobin() *RoundRobin {
	return &RoundRobin{}
}

func (rr *RoundRobin) Select(
	backends []*backend.Backend,
) *backend.Backend {
	if len(backends) == 0 {
		return nil
	}

	index := rr.current % uint64(len(backends))
	rr.current++

	return backends[index]
}
