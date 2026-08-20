package flowapi

import (
	"sync"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
)

type InventoryGateway struct {
	mu      sync.RWMutex
	service *flowservice.InventoryService
	cached  flowmodel.InventorySnapshot
}

func NewInventoryGateway(service *flowservice.InventoryService) *InventoryGateway {
	return &InventoryGateway{service: service}
}

func (g *InventoryGateway) Capture() flowmodel.InventorySnapshot {
	snapshot := g.service.PrepareReport()
	g.mu.Lock()
	g.cached = snapshot
	g.mu.Unlock()
	return snapshot
}

func (g *InventoryGateway) Cached() flowmodel.InventorySnapshot {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cached
}
