package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

func (s *Service) CreateAsset(input model.Asset) (*model.Asset, error) {
	input.ID = idgen.Hex()
	input.CreatedAt = time.Now()
	input.UpdatedAt = input.CreatedAt
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCategory(input.CategoryID); err != nil {
		return nil, model.NewValidationError("category_id", "分类不存在")
	}
	if err := s.store.CreateAsset(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetAsset(id string) (*model.Asset, error) {
	return s.store.GetAsset(id)
}

func (s *Service) ListAssets(filter model.AssetFilter, page, size int) ([]*model.Asset, int, error) {
	all := s.store.ListAssets()
	matched := make([]*model.Asset, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Asset{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAsset(id string, input model.Asset) (*model.Asset, error) {
	a, err := s.store.GetAsset(id)
	if err != nil {
		return nil, err
	}
	if input.AssetNo != "" {
		a.AssetNo = input.AssetNo
	}
	if input.Name != "" {
		a.Name = input.Name
	}
	if input.CategoryID != "" {
		a.CategoryID = input.CategoryID
	}
	if input.PurchaseAt != "" {
		a.PurchaseAt = input.PurchaseAt
	}
	a.UpdatedAt = time.Now()
	if err := a.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCategory(a.CategoryID); err != nil {
		return nil, model.NewValidationError("category_id", "分类不存在")
	}
	if err := s.store.UpdateAsset(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAssetStats() map[string]int {
	return s.store.CountAssetsByStatus()
}

func (s *Service) AssetAssignmentsHistory(assetID string) ([]*model.Assignment, error) {
	if _, err := s.store.GetAsset(assetID); err != nil {
		return nil, err
	}
	list := s.store.ListAssignmentsByAsset(assetID)
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
	return list, nil
}

func (s *Service) DeleteAsset(id string) error {
	return s.store.DeleteAsset(id)
}
