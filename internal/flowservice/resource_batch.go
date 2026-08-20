package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type ResourceBatchService struct {
	pool   *flowmodel.ResourcePool
	ledger *flowstore.TransactionLedger
}

func NewResourceBatchService(pool *flowmodel.ResourcePool, ledger *flowstore.TransactionLedger) *ResourceBatchService {
	return &ResourceBatchService{pool: pool, ledger: ledger}
}

func (s *ResourceBatchService) Process(items []string) error {
	for _, item := range items {
		lease, err := s.pool.Acquire()
		if err != nil {
			return err
		}
		defer lease.Close()
		workErr := s.ledger.Execute(item)
		if err := s.ledger.Finish(item, workErr); err != nil {
			continue
		}
	}
	return nil
}
