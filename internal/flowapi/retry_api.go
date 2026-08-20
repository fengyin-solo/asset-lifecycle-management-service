package flowapi

import (
	"errors"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
)

type RetryGateway struct{ service *flowservice.RetryService }

func NewRetryGateway(service *flowservice.RetryService) *RetryGateway {
	return &RetryGateway{service: service}
}

func (g *RetryGateway) Register(asset string) int {
	err := g.service.Register(asset)
	if err == nil {
		return 201
	}
	var rejected *flowmodel.RejectError
	if errors.As(err, &rejected) {
		return 500
	}
	return 503
}
