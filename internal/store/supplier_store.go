package store

import (
	"strings"

	"assetmgmt/internal/model"
)

func (s *MemoryStore) CreateSupplier(e *model.Supplier) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := strings.TrimSpace(e.Name)
	for _, exist := range s.suppliers {
		if strings.EqualFold(exist.Name, name) {
			return ErrConflict
		}
	}
	s.suppliers[e.ID] = e
	return nil
}

func (s *MemoryStore) GetSupplier(id string) (*model.Supplier, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.suppliers[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) GetSupplierByName(name string) (*model.Supplier, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.suppliers {
		if strings.EqualFold(e.Name, name) {
			return e, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListSuppliers() []*model.Supplier {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Supplier, 0, len(s.suppliers))
	for _, e := range s.suppliers {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) UpdateSupplier(e *model.Supplier) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.suppliers[e.ID]; !ok {
		return ErrNotFound
	}
	name := strings.TrimSpace(e.Name)
	for _, exist := range s.suppliers {
		if exist.ID != e.ID && strings.EqualFold(exist.Name, name) {
			return ErrConflict
		}
	}
	s.suppliers[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteSupplier(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.suppliers[id]; !ok {
		return ErrNotFound
	}
	delete(s.suppliers, id)
	return nil
}
