package flowapi

import (
	"testing"
	"time"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

type delayedExporter struct {
	started  chan struct{}
	release  chan struct{}
	exported chan flowmodel.Batch
}

func (e *delayedExporter) Export(batch flowmodel.Batch) {
	close(e.started)
	<-e.release
	e.exported <- batch
}

func TestBatchOwnershipAcrossAsyncExport(t *testing.T) {
	exporter := &delayedExporter{started: make(chan struct{}), release: make(chan struct{}), exported: make(chan flowmodel.Batch, 1)}
	gateway := NewBatchGateway(flowservice.NewBatchService(flowstore.NewBatchStore(), exporter))
	input := flowmodel.Batch{ID: "batch-1", Items: []string{"laptop-A"}}
	response := gateway.Submit(input)
	<-exporter.started
	input.Items[0] = "printer-B"
	close(exporter.release)

	var exported flowmodel.Batch
	select {
	case exported = <-exporter.exported:
	case <-time.After(time.Second):
		t.Fatal("export did not finish")
	}
	cached, ok := gateway.Cached("batch-1")
	if !ok {
		t.Fatal("submitted batch missing from cache")
	}
	if response.Items[0] != "laptop-A" {
		t.Errorf("response changed after caller reused input: %q", response.Items[0])
	}
	if exported.Items[0] != "laptop-A" {
		t.Errorf("delayed export observed later input: %q", exported.Items[0])
	}
	if cached.Items[0] != "laptop-A" {
		t.Errorf("cached first batch was polluted: %q", cached.Items[0])
	}
}
