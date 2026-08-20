package flowstore

import (
	"sync"

	"assetmgmt/internal/flowmodel"
)

type Ledger struct {
	mu       sync.Mutex
	outcomes []error
	calls    int
	writes   []string
}

func NewLedger(outcomes ...error) *Ledger {
	return &Ledger{outcomes: outcomes}
}

func (l *Ledger) Attempt(asset string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
	var err error
	if len(l.outcomes) > 0 {
		err = l.outcomes[0]
		l.outcomes = l.outcomes[1:]
	}
	l.writes = append(l.writes, asset)
	return flowmodel.NormalizeFailure(err)
}

func (l *Ledger) Counts() (int, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls, len(l.writes)
}
