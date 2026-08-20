package flowstore

import (
	"fmt"
	"sync"

	"assetmgmt/internal/flowmodel"
)

var ErrAcknowledgementLost = fmt.Errorf("publisher acknowledgement lost")

type TransferStore struct {
	mu         sync.Mutex
	begins     int
	commits    int
	deliveries map[string]bool
	sends      int
}

func NewTransferStore() *TransferStore {
	return &TransferStore{deliveries: make(map[string]bool)}
}

func (s *TransferStore) Begin() { s.mu.Lock(); s.begins++; s.mu.Unlock() }
func (s *TransferStore) Commit() { s.mu.Lock(); s.commits++; s.mu.Unlock() }
func (s *TransferStore) Rollback(error) {}

func (s *TransferStore) Publish(event flowmodel.TransferEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sends++
	s.deliveries[event.Key] = true
	if s.sends == 1 {
		return ErrAcknowledgementLost
	}
	return nil
}

func (s *TransferStore) Counts() (int, int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.begins, s.commits, s.sends
}
