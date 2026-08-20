package flowapi

import (
	"fmt"

	"assetmgmt/internal/flowservice"
)

type DraftGateway struct{ service *flowservice.DraftService }

func NewDraftGateway(service *flowservice.DraftService) *DraftGateway {
	return &DraftGateway{service: service}
}

func (g *DraftGateway) Create(id string, fail bool) error {
	_, err := g.service.Create(id, fail)
	return err
}

func (g *DraftGateway) Summary(id string) (summary string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			summary = "building"
			err = nil
		}
	}()
	draft, ok := g.service.Lookup(id)
	if !ok {
		return "", fmt.Errorf("asset draft not found")
	}
	return draft.Summary()
}
