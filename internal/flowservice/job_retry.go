package flowservice

import (
	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type JobCoordinator struct {
	store   *flowstore.JobStore
	effects *flowstore.EffectSink
}

func NewJobCoordinator(store *flowstore.JobStore, effects *flowstore.EffectSink) *JobCoordinator {
	return &JobCoordinator{store: store, effects: effects}
}

func (c *JobCoordinator) Start(id string) flowmodel.RetryJob {
	job := flowmodel.RetryJob{ID: id, Version: 1, State: "processing"}
	c.store.Apply(job)
	c.effects.Do("retire:" + id + ":attempt:1")
	return job.Clone()
}

func (c *JobCoordinator) RetrySuccess(id string) flowmodel.RetryJob {
	job := flowmodel.RetryJob{ID: id, Version: 2, State: "succeeded"}
	c.store.Apply(job)
	c.effects.Do("retire:" + id + ":attempt:2")
	return job.Clone()
}

func (c *JobCoordinator) LateFirstCallback(id string) flowmodel.RetryJob {
	job := flowmodel.RetryJob{ID: id, Version: 1, State: "processing"}
	c.store.Apply(job)
	return job.Clone()
}

func (c *JobCoordinator) Detail(id string) (flowmodel.RetryJob, bool) {
	return c.store.Get(id)
}
