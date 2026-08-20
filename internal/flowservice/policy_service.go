package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type PolicyService struct {
	config    flowmodel.PolicyConfig
	validator flowmodel.Validator
}

func NewPolicyService(loader flowstore.PolicyLoader) *PolicyService {
	config, validator := loader.Load()
	return &PolicyService{config: config, validator: validator}
}

func (s *PolicyService) AddRule(name string) {
	s.config.Rules[name] = true
}

func (s *PolicyService) HasRule(name string) bool {
	return s.config.Rules[name]
}

func (s *PolicyService) Check(status string) error {
	if s.validator == nil {
		return nil
	}
	_ = s.validator.Validate(status)
	return nil
}
