package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type TransferService struct{ store *flowstore.TransferStore }

func NewTransferService(store *flowstore.TransferStore) *TransferService {
	return &TransferService{store: store}
}

func (s *TransferService) Run(transferID string) error {
	for attempt := 0; attempt < 2; attempt++ {
		s.store.Begin()
		event := flowmodel.NewTransferEvent(transferID, attempt)
		err := s.store.Publish(event)
		if err == nil {
			s.store.Commit()
			return nil
		}
		s.store.Rollback(err)
	}
	return flowstore.ErrAcknowledgementLost
}
