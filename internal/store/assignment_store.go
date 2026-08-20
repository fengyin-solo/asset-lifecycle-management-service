package store

import "assetmgmt/internal/model"

func (s *MemoryStore) CreateAssignment(a *model.Assignment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.assignments[a.ID] = a
	return nil
}

func (s *MemoryStore) GetAssignment(id string) (*model.Assignment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.assignments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) ListAssignments() []*model.Assignment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Assignment, 0, len(s.assignments))
	for _, a := range s.assignments {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) ListAssignmentsByAsset(assetID string) []*model.Assignment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Assignment, 0)
	for _, a := range s.assignments {
		if a.AssetID == assetID {
			list = append(list, a)
		}
	}
	return list
}

func (s *MemoryStore) DeleteAssignment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.assignments[id]; !ok {
		return ErrNotFound
	}
	delete(s.assignments, id)
	return nil
}
