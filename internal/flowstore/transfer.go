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

func (s *TransferStore) Begin()    { s.mu.Lock(); s.begins++; s.mu.Unlock() }
func (s *TransferStore) Commit()  { s.mu.Lock(); s.commits++; s.mu.Unlock() }
func (s *TransferStore) Rollback(error) {}

// Publish delivers the transfer to the external system exactly once.
//
// The first publish for a given transfer reaches the external system but
// loses its acknowledgement, simulating the "confirmation lost" fault.
// Retries are idempotent: once delivered, later publishes recover the lost
// acknowledgement without re-sending, so the external side receives the
// transfer only once.
func (s *TransferStore) Publish(event flowmodel.TransferEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.deliveries[event.Key] {
		// Already delivered on a previous attempt. Recover the lost
		// acknowledgement without re-sending.
		return nil
	}
	s.deliveries[event.Key] = true
	s.sends++
	return ErrAcknowledgementLost
}

func (s *TransferStore) Counts() (int, int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.begins, s.commits, s.sends
}
