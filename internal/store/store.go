// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"assetmgmt/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateAsset(a *model.Asset) error
	GetAsset(id string) (*model.Asset, error)
	GetAssetByNo(no string) (*model.Asset, error)
	ListAssets() []*model.Asset
	UpdateAsset(a *model.Asset) error
	DeleteAsset(id string) error
	CountAssetsByStatus() map[string]int
	CountAssetsByCategory() map[string]int

	CreateCategory(c *model.Category) error
	GetCategory(id string) (*model.Category, error)
	GetCategoryByName(name string) (*model.Category, error)
	ListCategories() []*model.Category
	UpdateCategory(c *model.Category) error
	DeleteCategory(id string) error

	CreateAssignment(a *model.Assignment) error
	GetAssignment(id string) (*model.Assignment, error)
	ListAssignments() []*model.Assignment
	ListAssignmentsByAsset(assetID string) []*model.Assignment
	DeleteAssignment(id string) error

	CreateSupplier(e *model.Supplier) error
	GetSupplier(id string) (*model.Supplier, error)
	GetSupplierByName(name string) (*model.Supplier, error)
	ListSuppliers() []*model.Supplier
	UpdateSupplier(e *model.Supplier) error
	DeleteSupplier(id string) error

	CreateMaintenance(e *model.MaintenanceRecord) error
	GetMaintenance(id string) (*model.MaintenanceRecord, error)
	ListMaintenances() []*model.MaintenanceRecord
	ListMaintenancesByAsset(assetID string) []*model.MaintenanceRecord
	UpdateMaintenance(e *model.MaintenanceRecord) error
	DeleteMaintenance(id string) error
}
