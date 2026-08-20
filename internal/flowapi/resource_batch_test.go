package flowapi

import (
	"strings"
	"testing"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

func TestBatchReleasesResourcesAndRollsBackFailure(t *testing.T) {
	pool := flowmodel.NewResourcePool(2)
	ledger := flowstore.NewTransactionLedger()
	gateway := NewBatchAuditGateway(flowservice.NewResourceBatchService(pool, ledger))
	err := gateway.Run([]string{"asset-A", "broken-asset", "asset-C"})
	if err == nil || !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("original business error was lost: %v", err)
	}
	committed := ledger.Committed()
	if len(committed) != 1 || committed[0] != "asset-A" {
		t.Errorf("failed transaction left writes: %v", committed)
	}
	if active := pool.Active(); active != 0 {
		t.Errorf("batch returned with %d resources still held", active)
	}
	audit := gateway.Audit()
	if len(audit) != 1 || audit[0] != "failed" {
		t.Errorf("audit published the wrong final state: %v", audit)
	}
}
