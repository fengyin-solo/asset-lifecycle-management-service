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

// Transfer submits a transfer and records exactly one terminal audit state.
func (g *TransferGateway) Transfer(id string) error {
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
