package flowapi

import (
	"testing"

	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

func TestDefaultPolicyInitializationAndValidation(t *testing.T) {
	gateway := NewPolicyGateway(flowservice.NewPolicyService(flowstore.PolicyLoader{}))
	if !gateway.AddRule("requires-approval") {
		t.Error("adding the first default rule failed")
	}
	if !gateway.HasRule("requires-approval") {
		t.Error("first rule disappeared after the request returned")
	}
	if gateway.Accepts("retired") {
		t.Error("unsupported asset status passed validation")
	}
}
