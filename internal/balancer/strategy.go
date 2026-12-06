package balancer

import "gobalance/internal/backend"

type Strategy interface {
	Select(backends []*backend.Backend) *backend.Backend
}
