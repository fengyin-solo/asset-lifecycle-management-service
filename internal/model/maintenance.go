package model

import (
	"strings"
	"time"
)

const (
	MaintenanceStatusPending    = "pending"
	MaintenanceStatusInProgress = "in_progress"
	MaintenanceStatusCompleted  = "completed"
	MaintenanceStatusCancelled  = "cancelled"
)

var maintenanceTransitions = map[string]map[string]bool{
	MaintenanceStatusPending:    {MaintenanceStatusInProgress: true, MaintenanceStatusCancelled: true},
	MaintenanceStatusInProgress: {MaintenanceStatusCompleted: true, MaintenanceStatusCancelled: true},
}

// CanTransitionMaintenance 判断维修记录状态流转是否合法。
func CanTransitionMaintenance(from, to string) bool {
	if m, ok := maintenanceTransitions[from]; ok {
		return m[to]
	}
	return false
}

// MaintenanceRecord 维修记录领域模型。
type MaintenanceRecord struct {
	ID         string    `json:"id"`
	AssetID    string    `json:"asset_id"`
	SupplierID string    `json:"supplier_id"`
	Reason     string    `json:"reason"`
	Cost       int64     `json:"cost"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *MaintenanceRecord) Validate() error {
	e.AssetID = strings.TrimSpace(e.AssetID)
	if e.AssetID == "" {
		return NewValidationError("asset_id", "资产不能为空")
	}
	e.SupplierID = strings.TrimSpace(e.SupplierID)
	if e.SupplierID == "" {
		return NewValidationError("supplier_id", "供应商不能为空")
	}
	e.Reason = strings.TrimSpace(e.Reason)
	if e.Reason == "" {
		return NewValidationError("reason", "维修原因不能为空")
	}
	if e.Cost < 0 {
		return NewValidationError("cost", "维修费用不能为负数")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = MaintenanceStatusPending
	}
	switch e.Status {
	case MaintenanceStatusPending, MaintenanceStatusInProgress, MaintenanceStatusCompleted, MaintenanceStatusCancelled:
	default:
		return NewValidationError("status", "维修状态不合法")
	}
	return nil
}

// MaintenanceFilter 查询过滤条件。
type MaintenanceFilter struct {
	AssetID string
	Status  string
}

// Match 判断实体是否命中过滤条件。
func (f MaintenanceFilter) Match(e *MaintenanceRecord) bool {
	if f.AssetID != "" && e.AssetID != f.AssetID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
