package flowapi

import (
	"sync"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
)

type BatchGateway struct {
	mu    sync.RWMutex
	svc   *flowservice.BatchService
	cache map[string]flowmodel.Batch
}

func NewBatchGateway(svc *flowservice.BatchService) *BatchGateway {
	return &BatchGateway{svc: svc, cache: make(map[string]flowmodel.Batch)}
}

func (g *BatchGateway) Submit(batch flowmodel.Batch) flowmodel.Batch {
	response := g.svc.Submit(batch)
	g.mu.Lock()
	g.cache[response.ID] = response
	g.mu.Unlock()
	return response
}

func (g *BatchGateway) Cached(id string) (flowmodel.Batch, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	batch, ok := g.cache[id]
	return batch, ok
}
