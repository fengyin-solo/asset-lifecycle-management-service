package flowapi

import (
	"testing"

	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

func TestTransferCommitBeforeIdempotentPublishRetry(t *testing.T) {
	store := flowstore.NewTransferStore()
	gateway := NewTransferGateway(flowservice.NewTransferService(store))
	if err := gateway.Transfer("move-42"); err != nil {
		t.Fatalf("acknowledgement retry reported failure: %v", err)
	}
	begins, commits, deliveries := store.Counts()
	if begins != 1 || commits != 1 {
		t.Errorf("publisher retry reran the transaction: begins=%d commits=%d", begins, commits)
	}
	if deliveries != 1 {
		t.Errorf("external system received %d transfer events", deliveries)
	}
	audit := gateway.Audit()
	if len(audit) != 1 || audit[0] != "completed" {
		t.Errorf("audit retained contradictory states: %v", audit)
	}
}
