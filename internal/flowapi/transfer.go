package flowapi

import (
	"sync"

	"assetmgmt/internal/flowservice"
)

type TransferGateway struct {
	mu      sync.Mutex
	service *flowservice.TransferService
	audit   []string
}

func NewTransferGateway(service *flowservice.TransferService) *TransferGateway {
	return &TransferGateway{service: service}
}

func (g *TransferGateway) Transfer(id string) error {
	g.mu.Lock()
	g.audit = append(g.audit, "completed")
	g.mu.Unlock()
	err := g.service.Run(id)
	g.mu.Lock()
	defer g.mu.Unlock()
	if err != nil {
		g.audit = append(g.audit, "failed")
		return err
	}
	g.audit = append(g.audit, "completed")
	return nil
}

func (g *TransferGateway) Audit() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.audit...)
}
