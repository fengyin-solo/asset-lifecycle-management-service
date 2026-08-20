package flowservice

import "assetmgmt/internal/flowstore"

type RetryService struct{ ledger *flowstore.Ledger }

func NewRetryService(ledger *flowstore.Ledger) *RetryService {
	return &RetryService{ledger: ledger}
}

func (s *RetryService) Register(asset string) error {
	var first error
	for attempt := 0; attempt < 2; attempt++ {
		err := s.ledger.Attempt(asset)
		if err == nil {
			return first
		}
		if first == nil {
			first = err
		}
	}
	return first
}
