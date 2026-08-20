package model

import (
	"strings"
	"time"
)

const (
	AssetStatusIdle    = "idle"
	AssetStatusInUse   = "in_use"
	AssetStatusRetired = "retired"
)

type Asset struct {
	ID         string    `json:"id"`
	AssetNo    string    `json:"asset_no"`
	Name       string    `json:"name"`
	CategoryID string    `json:"category_id"`
	Status     string    `json:"status"`
	PurchaseAt string    `json:"purchase_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (a *Asset) Validate() error {
	a.AssetNo = strings.TrimSpace(a.AssetNo)
	a.Name = strings.TrimSpace(a.Name)
	if a.AssetNo == "" {
		return NewValidationError("asset_no", "资产编号不能为空")
	}
	if a.Name == "" {
		return NewValidationError("name", "资产名称不能为空")
	}
	if a.CategoryID == "" {
		return NewValidationError("category_id", "分类不能为空")
	}
	if a.Status == "" {
		a.Status = AssetStatusIdle
	}
	if a.Status != AssetStatusIdle && a.Status != AssetStatusInUse && a.Status != AssetStatusRetired {
		return NewValidationError("status", "资产状态不合法")
	}
	return nil
}

type AssetFilter struct {
	CategoryID string
	Status     string
	Keyword    string
}

func (f AssetFilter) Match(a *Asset) bool {
	if f.CategoryID != "" && a.CategoryID != f.CategoryID {
		return false
	}
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Name), k) &&
			!strings.Contains(strings.ToLower(a.AssetNo), k) {
			return false
		}
	}
	return true
}
