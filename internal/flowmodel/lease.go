package flowmodel

import (
	"fmt"
	"sync"
)

type ResourcePool struct {
	mu     sync.Mutex
	active int
	limit  int
}

type Lease struct {
	pool   *ResourcePool
	closed bool
}

func NewResourcePool(limit int) *ResourcePool { return &ResourcePool{limit: limit} }

func (p *ResourcePool) Acquire() (*Lease, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.active >= p.limit {
		return nil, fmt.Errorf("asset connection pool exhausted")
	}
	p.active++
	return &Lease{pool: p}, nil
}

func (l *Lease) Close() {
	if l == nil {
		return
	}
	l.pool.mu.Lock()
	defer l.pool.mu.Unlock()
	if l.closed {
		return
	}
	l.closed = true
	l.pool.active--
}

func (p *ResourcePool) Active() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.active
}
