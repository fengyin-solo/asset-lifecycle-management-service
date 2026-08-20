package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

// CreateSupplier 创建供应商。
func (s *Service) CreateSupplier(input model.Supplier) (*model.Supplier, error) {
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateSupplier(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

// GetSupplier 查询单个供应商。
func (s *Service) GetSupplier(id string) (*model.Supplier, error) {
	return s.store.GetSupplier(id)
}

// ListSuppliers 分页筛选查询供应商列表。
func (s *Service) ListSuppliers(filter model.SupplierFilter, page, size int) ([]*model.Supplier, int, error) {
	all := s.store.ListSuppliers()
	matched := make([]*model.Supplier, 0, len(all))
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
		return []*model.Supplier{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateSupplier 更新供应商可编辑字段。
func (s *Service) UpdateSupplier(id string, input model.Supplier) (*model.Supplier, error) {
	e, err := s.store.GetSupplier(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		e.Name = input.Name
	}
	if input.Contact != "" {
		e.Contact = input.Contact
	}
	if input.Phone != "" {
		e.Phone = input.Phone
	}
	if input.Address != "" {
		e.Address = input.Address
	}
	if input.Status != "" {
		e.Status = input.Status
	}
	e.UpdatedAt = time.Now()
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSupplier(e); err != nil {
		return nil, err
	}
	return e, nil
}

// DeleteSupplier 删除供应商。
func (s *Service) DeleteSupplier(id string) error {
	return s.store.DeleteSupplier(id)
}
