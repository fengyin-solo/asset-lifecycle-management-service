package model

import (
	"strings"
	"time"
)

const (
	SupplierStatusActive   = "active"
	SupplierStatusInactive = "inactive"
)

// Supplier 供应商领域模型。
type Supplier struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Contact   string    `json:"contact"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Supplier) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "供应商名称不能为空")
	}
	e.Contact = strings.TrimSpace(e.Contact)
	e.Phone = strings.TrimSpace(e.Phone)
	e.Address = strings.TrimSpace(e.Address)
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = SupplierStatusActive
	}
	if e.Status != SupplierStatusActive && e.Status != SupplierStatusInactive {
		return NewValidationError("status", "供应商状态不合法")
	}
	return nil
}

// SupplierFilter 查询过滤条件。
type SupplierFilter struct {
	Name   string
	Status string
}

// Match 判断实体是否命中过滤条件。
func (f SupplierFilter) Match(e *Supplier) bool {
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	return true
}
