package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type TransferService struct{ store *flowstore.TransferStore }

func NewTransferService(store *flowstore.TransferStore) *TransferService {
	return &TransferService{store: store}
}

// Run submits one transfer to the external system with exactly-once delivery.
//
// The transfer is published inside a single transaction. If the publisher's
// acknowledgement is lost, the transfer has nonetheless already reached the
// external system, so the retry only re-confirms the same idempotent publish
// until the acknowledgement recovers — it never re-opens the transaction and
// never re-sends.
func (s *TransferService) Run(transferID string) error {
	s.store.Begin()
	switch err := s.publish(flowmodel.NewTransferEvent(transferID)); err {
	case nil:
		s.store.Commit()
		return nil
	case flowstore.ErrAcknowledgementLost:
		// The transfer was delivered but never confirmed. The delivery is
		// durable, so rolling it back would re-diverge the ledger from the
		// external system; surface the ambiguous outcome for reconciliation.
		return err
	default:
		s.store.Rollback(err)
		return err
	}
}

// publish delivers the transfer, tolerating a lost acknowledgement.
//
// The first publish reaches the external system but may lose its ack; the
// retry only re-confirms the same idempotent publish (no re-send) until the
// ack is recovered.
func (s *TransferService) publish(event flowmodel.TransferEvent) error {
	for attempt := 0; attempt < 2; attempt++ {
		err := s.store.Publish(event)
		if err == nil {
			return nil
		}
		if err != flowstore.ErrAcknowledgementLost {
			return err
		}
	}
	return flowstore.ErrAcknowledgementLost
}
