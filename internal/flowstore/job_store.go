package flowstore

import (
	"sync"

	"assetmgmt/internal/flowmodel"
)

type JobStore struct {
	mu   sync.RWMutex
	jobs map[string]flowmodel.RetryJob
}

func NewJobStore() *JobStore { return &JobStore{jobs: make(map[string]flowmodel.RetryJob)} }

// Apply attempts to advance a job's state. The candidate is rejected
// when it is not allowed to overwrite the current state (e.g. a late
// callback trying to regress a successful terminal state), in which
// case the stored job is left untouched and Apply returns false.
func (s *JobStore) Apply(candidate flowmodel.RetryJob) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.jobs[candidate.ID]
	if ok && !candidate.CanReplace(current) {
		return false
	}
	s.jobs[candidate.ID] = candidate
	return true
}

func (s *JobStore) Get(id string) (flowmodel.RetryJob, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	return job, ok
}

type EffectSink struct {
	mu   sync.Mutex
	keys map[string]bool
}

func NewEffectSink() *EffectSink { return &EffectSink{keys: make(map[string]bool)} }

func (s *EffectSink) Do(key string) {
	s.mu.Lock()
	s.keys[key] = true
	s.mu.Unlock()
}

func (s *EffectSink) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.keys)
}
