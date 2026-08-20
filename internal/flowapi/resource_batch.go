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
	err := g.service.Process(items)
	g.mu.Lock()
	if err != nil {
		g.audit = append(g.audit, "failed")
	} else {
		g.audit = append(g.audit, "completed")
	}
	g.mu.Unlock()
	return err
}

func (g *BatchAuditGateway) Audit() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.audit...)
}
