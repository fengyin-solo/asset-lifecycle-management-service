package flowapi

import (
	"context"
	"testing"
	"time"

	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

type contextResult struct {
	value string
	err   error
}

func TestRequestCancellationAndIsolation(t *testing.T) {
	client := &flowstore.ContextClient{Started: make(chan string, 2), Release: make(chan struct{}, 2)}
	gateway := NewContextGateway(flowservice.NewContextService(client))
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan contextResult, 1)
	go func() {
		value, err := gateway.Asset(ctx, "asset-A")
		first <- contextResult{value: value, err: err}
	}()
	<-client.Started
	cancel()

	var firstResult contextResult
	select {
	case firstResult = <-first:
	case <-time.After(150 * time.Millisecond):
		t.Error("canceled request kept waiting for the backend")
		client.Release <- struct{}{}
		firstResult = <-first
	}
	if firstResult.err == nil {
		t.Errorf("canceled request returned success %q", firstResult.value)
	}

	second := make(chan contextResult, 1)
	go func() {
		value, err := gateway.Asset(context.Background(), "asset-B")
		second <- contextResult{value: value, err: err}
	}()
	select {
	case <-client.Started:
		client.Release <- struct{}{}
	case <-time.After(150 * time.Millisecond):
		t.Error("fresh request did not reach the backend")
	}
	secondResult := <-second
	if secondResult.err != nil || secondResult.value != "asset:asset-B" {
		t.Errorf("fresh request inherited old state: value=%q err=%v", secondResult.value, secondResult.err)
	}
}
