package store

import (
	"sync"

	"assetmgmt/internal/model"
)

type MemoryStore struct {
	mu           sync.RWMutex
	assets       map[string]*model.Asset
	categories   map[string]*model.Category
	assignments  map[string]*model.Assignment
	suppliers    map[string]*model.Supplier
	maintenances map[string]*model.MaintenanceRecord
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		assets:       make(map[string]*model.Asset),
		categories:   make(map[string]*model.Category),
		assignments:  make(map[string]*model.Assignment),
		suppliers:    make(map[string]*model.Supplier),
		maintenances: make(map[string]*model.MaintenanceRecord),
	}
}

var _ Store = (*MemoryStore)(nil)
