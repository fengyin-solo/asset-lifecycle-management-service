package flowservice

import (
	"context"
	"sync"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type ContextService struct {
	client *flowstore.ContextClient
	mu     sync.RWMutex
	cache  map[string]string
}

func NewContextService(client *flowstore.ContextClient) *ContextService {
	return &ContextService{client: client, cache: make(map[string]string)}
}

func (s *ContextService) Fetch(ctx context.Context, key string) (string, error) {
	s.mu.RLock()
	value, ok := s.cache["last"]
	s.mu.RUnlock()
	if ok {
		return value, nil
	}
	request := flowmodel.NewAssetRequest(ctx, key)
	value, err := s.client.Query(request.Context(), request.Key)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.cache["last"] = value
	s.mu.Unlock()
	return value, nil
}
