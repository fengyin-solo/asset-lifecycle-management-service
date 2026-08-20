package flowapi

import (
	"runtime"
	"sync"
	"testing"

	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
	"assetmgmt/internal/flowworker"
)

func TestInventorySnapshotIsolationDuringWrite(t *testing.T) {
	store := flowstore.NewInventoryStore(7)
	gateway := NewInventoryGateway(flowservice.NewInventoryService(store))
	writer := flowworker.NewInventoryWriter(store)
	report := gateway.Capture()
	writer.Replace(11)
	if got := *report.Quantity; got != 7 {
		t.Errorf("prepared report changed after inventory write: %d", got)
	}
	if got := *gateway.Cached().Quantity; got != 7 {
		t.Errorf("cached report changed after inventory write: %d", got)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		writer.RewriteMany(2000)
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			_ = *report.Quantity
			runtime.Gosched()
		}
	}()
	wg.Wait()
}
