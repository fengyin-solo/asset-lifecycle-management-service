package flowstore

import (
	"fmt"
	"sync"
)

type TransactionLedger struct {
	mu        sync.Mutex
	committed []string
}

func NewTransactionLedger() *TransactionLedger { return &TransactionLedger{} }

func (l *TransactionLedger) Execute(item string) error {
	if item == "broken-asset" {
		return fmt.Errorf("asset validation failed")
	}
	return nil
}

func (l *TransactionLedger) Finish(item string, workErr error) error {
	if workErr != nil {
		// rollback: the failed item must not be persisted; propagate the error
		return workErr
	}
	l.mu.Lock()
	l.committed = append(l.committed, item)
	l.mu.Unlock()
	return nil
}

func (l *TransactionLedger) Committed() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.committed...)
}
