package store

import "assetmgmt/internal/model"

func (s *MemoryStore) CreateMaintenance(e *model.MaintenanceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.maintenances[e.ID] = e
	return nil
}

func (s *MemoryStore) GetMaintenance(id string) (*model.MaintenanceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.maintenances[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListMaintenances() []*model.MaintenanceRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.MaintenanceRecord, 0, len(s.maintenances))
	for _, e := range s.maintenances {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) ListMaintenancesByAsset(assetID string) []*model.MaintenanceRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.MaintenanceRecord, 0)
	for _, e := range s.maintenances {
		if e.AssetID == assetID {
			list = append(list, e)
		}
	}
	return list
}

func (s *MemoryStore) UpdateMaintenance(e *model.MaintenanceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.maintenances[e.ID]; !ok {
		return ErrNotFound
	}
	s.maintenances[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteMaintenance(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.maintenances[id]; !ok {
		return ErrNotFound
	}
	delete(s.maintenances, id)
	return nil
}
