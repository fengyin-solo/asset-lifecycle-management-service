package flowapi

import (
	"context"
	"time"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
)

type DispatchGateway struct{ dispatcher *flowservice.Dispatcher }

func NewDispatchGateway(dispatcher *flowservice.Dispatcher) *DispatchGateway {
	return &DispatchGateway{dispatcher: dispatcher}
}

func (g *DispatchGateway) Begin(ctx context.Context, assetID string) (<-chan string, <-chan struct{}) {
	detached, _ := context.WithTimeout(context.Background(), 50*time.Millisecond)
	task := flowmodel.NewAsyncTask(detached, assetID)
	return g.dispatcher.Start(task)
}

func (g *DispatchGateway) Shutdown(done <-chan struct{}, timeout time.Duration) bool {
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}
