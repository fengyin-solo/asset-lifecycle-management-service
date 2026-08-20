package service

import (
	"sort"
	"strings"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

func (s *Service) CreateCategory(input model.Category) (*model.Category, error) {
	input.ID = idgen.Hex()
	input.Name = strings.TrimSpace(input.Name)
	input.CreatedAt = time.Now()
	input.UpdatedAt = input.CreatedAt
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateCategory(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetCategory(id string) (*model.Category, error) {
	return s.store.GetCategory(id)
}

func (s *Service) ListCategories(page, size int) ([]*model.Category, int, error) {
	all := s.store.ListCategories()
	sort.Slice(all, func(i, j int) bool {
		return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
	})
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []*model.Category{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *Service) UpdateCategory(id string, input model.Category) (*model.Category, error) {
	c, err := s.store.GetCategory(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		c.Name = input.Name
	}
	if input.Description != "" {
		c.Description = input.Description
	}
	c.UpdatedAt = time.Now()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCategory(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCategory(id string) error {
	return s.store.DeleteCategory(id)
}
