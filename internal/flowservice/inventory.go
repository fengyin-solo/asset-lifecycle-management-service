package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type InventoryService struct{ store *flowstore.InventoryStore }

func NewInventoryService(store *flowstore.InventoryStore) *InventoryService {
	return &InventoryService{store: store}
}

func (s *InventoryService) PrepareReport() flowmodel.InventorySnapshot {
	snapshot := s.store.Snapshot()
	return snapshot
}
