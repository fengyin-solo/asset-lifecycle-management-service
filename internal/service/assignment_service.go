package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

func (s *Service) CreateAssignment(input model.Assignment) (*model.Assignment, error) {
	input.ID = idgen.Hex()
	input.CreatedAt = time.Now()
	if err := input.Validate(); err != nil {
		return nil, err
	}
	asset, err := s.store.GetAsset(input.AssetID)
	if err != nil {
		return nil, model.NewValidationError("asset_id", "资产不存在")
	}
	switch input.Type {
	case model.AssignmentTypeAssign:
		if asset.Status == model.AssetStatusRetired {
			return nil, model.NewValidationError("asset_id", "报废资产不可领用")
		}
		if asset.Status != model.AssetStatusIdle {
			return nil, model.NewValidationError("asset_id", "资产必须在闲置状态才能领用")
		}
		asset.Status = model.AssetStatusInUse
		asset.UpdatedAt = time.Now()
		if err := s.store.UpdateAsset(asset); err != nil {
			return nil, err
		}
	case model.AssignmentTypeReturn:
		if asset.Status != model.AssetStatusInUse {
			return nil, model.NewValidationError("asset_id", "资产必须在使用中才能归还")
		}
		asset.Status = model.AssetStatusIdle
		asset.UpdatedAt = time.Now()
		if err := s.store.UpdateAsset(asset); err != nil {
			return nil, err
		}
	}
	if err := s.store.CreateAssignment(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetAssignment(id string) (*model.Assignment, error) {
	return s.store.GetAssignment(id)
}

func (s *Service) ListAssignments(page, size int) ([]*model.Assignment, int, error) {
	all := s.store.ListAssignments()
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []*model.Assignment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *Service) DeleteAssignment(id string) error {
	return s.store.DeleteAssignment(id)
}
