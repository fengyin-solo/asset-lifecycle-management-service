package flowapi

import (
	"sync"

	"assetmgmt/internal/flowservice"
)

type BatchAuditGateway struct {
	mu      sync.Mutex
	service *flowservice.ResourceBatchService
	audit   []string
}

func NewBatchAuditGateway(service *flowservice.ResourceBatchService) *BatchAuditGateway {
	return &BatchAuditGateway{service: service}
}

func (g *BatchAuditGateway) Run(items []string) error {
	g.mu.Lock()
	g.audit = append(g.audit, "completed")
	g.mu.Unlock()
	err := g.service.Process(items)
	if err != nil {
		return err
	}
	return nil
}

func (g *BatchAuditGateway) Audit() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.audit...)
}
