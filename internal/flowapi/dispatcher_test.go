package flowapi

import (
	"context"
	"testing"
	"time"

	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

func TestDispatcherStopsOnRequestAbort(t *testing.T) {
	downstream := flowstore.NewDownstream()
	gateway := NewDispatchGateway(flowservice.NewDispatcher(downstream))
	ctx, cancel := context.WithCancel(context.Background())
	results, done := gateway.Begin(ctx, "asset-A")
	<-downstream.Started
	cancel()
	if !gateway.Shutdown(done, 25*time.Millisecond) {
		t.Error("shutdown timed out after the request was canceled")
	}
	callsAtShutdown := downstream.Calls()
	time.Sleep(35 * time.Millisecond)
	if calls := downstream.Calls(); calls != callsAtShutdown || calls != 1 {
		t.Errorf("downstream retries continued after cancellation: before=%d after=%d", callsAtShutdown, calls)
	}
	count := 0
	for range results {
		count++
	}
	if count != 0 {
		t.Errorf("canceled request left %d result writes", count)
	}
}
