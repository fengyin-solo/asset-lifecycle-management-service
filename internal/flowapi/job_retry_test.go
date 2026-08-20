package flowapi

import (
	"testing"

	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

func TestRetrySuccessRejectsLateCallbackAndDuplicateEffect(t *testing.T) {
	store := flowstore.NewJobStore()
	effects := flowstore.NewEffectSink()
	gateway := NewJobGateway(flowservice.NewJobCoordinator(store, effects))
	gateway.Start("retire-9")
	gateway.Retry("retire-9")
	gateway.Late("retire-9")
	if count := effects.Count(); count != 1 {
		t.Errorf("external retirement ran %d times", count)
	}
	if state := gateway.DetailState("retire-9"); state != "succeeded" {
		t.Errorf("detail regressed after late callback: %s", state)
	}
	if state := gateway.ListState("retire-9"); state != "succeeded" {
		t.Errorf("list cache disagrees with detail: %s", state)
	}
}
