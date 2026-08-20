package flowstore

import (
	"context"
	"sync"
	"time"
)

type Downstream struct {
	mu      sync.Mutex
	calls   int
	Started chan struct{}
}

func NewDownstream() *Downstream {
	return &Downstream{Started: make(chan struct{}, 16)}
}

func (d *Downstream) Call(ctx context.Context) error {
	d.mu.Lock()
	d.calls++
	d.mu.Unlock()
	d.Started <- struct{}{}
	select {
	case <-time.After(40 * time.Millisecond):
		return context.DeadlineExceeded
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (d *Downstream) Calls() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.calls
}
