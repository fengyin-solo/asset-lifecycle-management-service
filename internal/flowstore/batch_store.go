package flowstore

import (
	"sync"

	"assetmgmt/internal/flowmodel"
)

type BatchStore struct {
	mu      sync.RWMutex
	batches map[string]flowmodel.Batch
}

func NewBatchStore() *BatchStore {
	return &BatchStore{batches: make(map[string]flowmodel.Batch)}
}

func (s *BatchStore) Save(batch flowmodel.Batch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches[batch.ID] = batch
}

func (s *BatchStore) Get(id string) (flowmodel.Batch, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	batch, ok := s.batches[id]
	return batch, ok
}
