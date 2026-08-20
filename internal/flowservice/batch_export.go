package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type BatchExporter interface {
	Export(flowmodel.Batch)
}

type BatchService struct {
	store    *flowstore.BatchStore
	exporter BatchExporter
}

func NewBatchService(store *flowstore.BatchStore, exporter BatchExporter) *BatchService {
	return &BatchService{store: store, exporter: exporter}
}

func (s *BatchService) Submit(batch flowmodel.Batch) flowmodel.Batch {
	s.store.Save(batch)
	go s.exporter.Export(batch)
	return batch
}

func (s *BatchService) Load(id string) (flowmodel.Batch, bool) {
	batch, ok := s.store.Get(id)
	return batch, ok
}
