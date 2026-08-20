package flowapi

import (
	"strings"
	"testing"

	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

func TestRecoveredBuildDoesNotPublishPartialDraft(t *testing.T) {
	gateway := NewDraftGateway(flowservice.NewDraftService(flowstore.NewDraftCache()))
	if err := gateway.Create("broken", true); err == nil {
		t.Error("failed build was reported as successful")
	}
	if summary, err := gateway.Summary("broken"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("partial draft leaked into next request: summary=%q err=%v", summary, err)
	}
	if err := gateway.Create("healthy", false); err != nil {
		t.Fatalf("unrelated asset build failed: %v", err)
	}
	if summary, err := gateway.Summary("healthy"); err != nil || summary != "ready" {
		t.Errorf("healthy asset was polluted: summary=%q err=%v", summary, err)
	}
}
