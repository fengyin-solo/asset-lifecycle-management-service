package flowstore

import (
	"sync"

	"assetmgmt/internal/flowmodel"
)

type InventoryStore struct {
	mu       sync.RWMutex
	quantity int
}

func NewInventoryStore(quantity int) *InventoryStore {
	return &InventoryStore{quantity: quantity}
}

func (s *InventoryStore) Snapshot() flowmodel.InventorySnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snapshot := flowmodel.InventorySnapshot{Quantity: &s.quantity}
	return snapshot
}

func (s *InventoryStore) Set(quantity int) {
	s.mu.Lock()
	s.quantity = quantity
	s.mu.Unlock()
}
