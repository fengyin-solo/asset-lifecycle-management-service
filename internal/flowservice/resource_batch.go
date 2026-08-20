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
		workErr := s.ledger.Execute(item)
		finishErr := s.ledger.Finish(item, workErr)
		lease.Close() // release the lease promptly, one item at a time
		if finishErr != nil {
			return finishErr
		}
	}
	return nil
}
