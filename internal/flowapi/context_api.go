package flowapi

import (
	"context"

	"assetmgmt/internal/flowservice"
)

type ContextGateway struct {
	service *flowservice.ContextService
}

func NewContextGateway(service *flowservice.ContextService) *ContextGateway {
	return &ContextGateway{service: service}
}

func (g *ContextGateway) Asset(ctx context.Context, key string) (string, error) {
	return g.service.Fetch(context.Background(), key)
}
