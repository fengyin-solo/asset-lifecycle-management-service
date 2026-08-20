package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

// CreateMaintenance 创建维修记录（默认 pending）。
func (s *Service) CreateMaintenance(input model.MaintenanceRecord) (*model.MaintenanceRecord, error) {
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetAsset(input.AssetID); err != nil {
		return nil, model.NewValidationError("asset_id", "资产不存在")
	}
	if _, err := s.store.GetSupplier(input.SupplierID); err != nil {
		return nil, model.NewValidationError("supplier_id", "供应商不存在")
	}
	if err := s.store.CreateMaintenance(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

// GetMaintenance 查询单个维修记录。
func (s *Service) GetMaintenance(id string) (*model.MaintenanceRecord, error) {
	return s.store.GetMaintenance(id)
}

// ListMaintenances 分页筛选查询维修记录列表。
func (s *Service) ListMaintenances(filter model.MaintenanceFilter, page, size int) ([]*model.MaintenanceRecord, int, error) {
	all := s.store.ListMaintenances()
	matched := make([]*model.MaintenanceRecord, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.MaintenanceRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// TransitionMaintenance 维修状态流转；完成时若资产未报废则恢复为闲置。
func (s *Service) TransitionMaintenance(id, to string) (*model.MaintenanceRecord, error) {
	e, err := s.store.GetMaintenance(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionMaintenance(e.Status, to) {
		return nil, model.NewValidationError("status", "维修状态流转不合法")
	}
	e.Status = to
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateMaintenance(e); err != nil {
		return nil, err
	}
	if to == model.MaintenanceStatusCompleted {
		if asset, aerr := s.store.GetAsset(e.AssetID); aerr == nil && asset.Status != model.AssetStatusRetired {
			asset.Status = model.AssetStatusIdle
			asset.UpdatedAt = time.Now()
			_ = s.store.UpdateAsset(asset)
		}
	}
	return e, nil
}

// DeleteMaintenance 删除维修记录。
func (s *Service) DeleteMaintenance(id string) error {
	return s.store.DeleteMaintenance(id)
}
