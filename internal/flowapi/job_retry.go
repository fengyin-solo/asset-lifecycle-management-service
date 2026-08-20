package flowapi

import (
	"sync"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
)

type JobGateway struct {
	mu          sync.RWMutex
	coordinator *flowservice.JobCoordinator
	cache       map[string]flowmodel.RetryJob
}

func NewJobGateway(coordinator *flowservice.JobCoordinator) *JobGateway {
	return &JobGateway{coordinator: coordinator, cache: make(map[string]flowmodel.RetryJob)}
}

func (g *JobGateway) remember(candidate flowmodel.RetryJob) {
	g.mu.Lock()
	defer g.mu.Unlock()
	current, ok := g.cache[candidate.ID]
	if ok && !candidate.CanReplace(current) {
		return
	}
	g.cache[candidate.ID] = candidate
}

func (g *JobGateway) Start(id string) { g.remember(g.coordinator.Start(id)) }
func (g *JobGateway) Retry(id string) { g.remember(g.coordinator.RetrySuccess(id)) }
func (g *JobGateway) Late(id string)  { g.remember(g.coordinator.LateFirstCallback(id)) }

func (g *JobGateway) ListState(id string) string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cache[id].State
}

func (g *JobGateway) DetailState(id string) string {
	job, _ := g.coordinator.Detail(id)
	return job.State
}
