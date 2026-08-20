package model

import (
	"strings"
	"time"
)

const (
	AssignmentTypeAssign = "assign"
	AssignmentTypeReturn = "return"
)

type Assignment struct {
	ID        string    `json:"id"`
	AssetID   string    `json:"asset_id"`
	Assignee  string    `json:"assignee"`
	Type      string    `json:"type"`
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
}

func (a *Assignment) Validate() error {
	a.Assignee = strings.TrimSpace(a.Assignee)
	a.Remark = strings.TrimSpace(a.Remark)
	if a.AssetID == "" {
		return NewValidationError("asset_id", "资产不能为空")
	}
	if a.Assignee == "" {
		return NewValidationError("assignee", "领用人不能为空")
	}
	if a.Type != AssignmentTypeAssign && a.Type != AssignmentTypeReturn {
		return NewValidationError("type", "操作类型不合法")
	}
	return nil
}
