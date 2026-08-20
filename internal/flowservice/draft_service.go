package flowservice

import (
	"fmt"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowstore"
)

type DraftService struct{ cache *flowstore.DraftCache }

func NewDraftService(cache *flowstore.DraftCache) *DraftService {
	return &DraftService{cache: cache}
}

func (s *DraftService) Create(id string, fail bool) (draft *flowmodel.AssetDraft, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			draft = flowmodel.RecoveredDraft()
			_ = s.cache.Put(draft)
			err = fmt.Errorf("asset build failed: %v", recovered)
		}
	}()
	draft, err = flowmodel.BuildAssetDraft(id, fail)
	if err != nil {
		return nil, err
	}
	if err = s.cache.Put(draft); err != nil {
		return nil, err
	}
	return draft, nil
}

func (s *DraftService) Lookup(id string) (*flowmodel.AssetDraft, bool) {
	return s.cache.Get(id)
}
