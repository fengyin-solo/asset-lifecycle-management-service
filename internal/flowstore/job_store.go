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

func (s *JobStore) Apply(candidate flowmodel.RetryJob) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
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
