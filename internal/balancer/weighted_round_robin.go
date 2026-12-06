package balancer

import "gobalance/internal/backend"

type WeightedRoundRobin struct {
	currentWeights map[*backend.Backend]int
}

func NewWeightedRoundRobin() *WeightedRoundRobin {
	return &WeightedRoundRobin{
		currentWeights: make(map[*backend.Backend]int),
	}
}

func (wrr *WeightedRoundRobin) Select(
	backends []*backend.Backend,
) *backend.Backend {
	if len(backends) == 0 {
		return nil
	}

	var selected *backend.Backend
	totalWeight := 0

	for _, b := range backends {
		wrr.currentWeights[b] += b.Weight
		totalWeight += b.Weight

		if selected == nil ||
			wrr.currentWeights[b] > wrr.currentWeights[selected] {
			selected = b
		}
	}

	wrr.currentWeights[selected] -= totalWeight

	return selected
}
