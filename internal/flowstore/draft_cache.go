package flowstore

import (
	"fmt"
	"sync"

	"assetmgmt/internal/flowmodel"
)

type DraftCache struct {
	mu     sync.RWMutex
	drafts map[string]*flowmodel.AssetDraft
}

func NewDraftCache() *DraftCache {
	return &DraftCache{drafts: make(map[string]*flowmodel.AssetDraft)}
}

func (c *DraftCache) Put(draft *flowmodel.AssetDraft) error {
	if draft == nil {
		return fmt.Errorf("incomplete draft cannot be cached")
	}
	c.mu.Lock()
	c.drafts[draft.ID] = draft
	c.mu.Unlock()
	return nil
}

func (c *DraftCache) Get(id string) (*flowmodel.AssetDraft, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	draft, ok := c.drafts[id]
	return draft, ok
}
