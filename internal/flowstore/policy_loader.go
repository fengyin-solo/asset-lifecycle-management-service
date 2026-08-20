package flowstore

import "assetmgmt/internal/flowmodel"

type PolicyLoader struct{}

func (PolicyLoader) Load() (flowmodel.PolicyConfig, flowmodel.Validator) {
	config := flowmodel.PolicyConfig{}
	var validator *flowmodel.RuleValidator
	return config, validator
}
