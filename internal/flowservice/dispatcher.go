package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type Dispatcher struct{ downstream *flowstore.Downstream }

func NewDispatcher(downstream *flowstore.Downstream) *Dispatcher {
	return &Dispatcher{downstream: downstream}
}

func (d *Dispatcher) Start(task flowmodel.AsyncTask) (<-chan string, <-chan struct{}) {
	results := make(chan string, 8)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(results)
		ctx := task.Context()
		for attempt := 0; attempt < 5; attempt++ {
			if ctx.Err() != nil {
				return
			}
			_ = d.downstream.Call(ctx)
			if ctx.Err() != nil {
				return
			}
			results <- task.AssetID
		}
	}()
	return results, done
}
