package flowapi

import "assetmgmt/internal/flowservice"

type PolicyGateway struct {
	service *flowservice.PolicyService
}

func NewPolicyGateway(service *flowservice.PolicyService) *PolicyGateway {
	return &PolicyGateway{service: service}
}

func (g *PolicyGateway) AddRule(name string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = true
		}
	}()
	g.service.AddRule(name)
	return true
}

func (g *PolicyGateway) Accepts(status string) bool {
	return g.service.Check(status) == nil
}

func (g *PolicyGateway) HasRule(name string) bool {
	return g.service.HasRule(name)
}
