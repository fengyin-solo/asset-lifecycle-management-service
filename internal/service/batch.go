package service

import (
	"time"

	"assetmgmt/internal/model"
)

// BatchResult 批量操作结果。
type BatchResult struct {
	Total     int      `json:"total"`
	Succeeded int      `json:"succeeded"`
	Failed    int      `json:"failed"`
	FailedIDs []string `json:"failed_ids,omitempty"`
}

// BatchRetireIdleAssets 批量报废所有闲置资产。
func (s *Service) BatchRetireIdleAssets() *BatchResult {
	res := &BatchResult{FailedIDs: []string{}}
	for _, a := range s.store.ListAssets() {
		if a.Status != model.AssetStatusIdle {
			continue
		}
		res.Total++
		a.Status = model.AssetStatusRetired
		a.UpdatedAt = time.Now()
		if err := s.store.UpdateAsset(a); err != nil {
			res.Failed++
			res.FailedIDs = append(res.FailedIDs, a.ID)
			continue
		}
		res.Succeeded++
	}
	return res
}

// BatchDeleteIdleAssets 批量删除所有闲置资产及其关联领用记录。
func (s *Service) BatchDeleteIdleAssets() *BatchResult {
	res := &BatchResult{FailedIDs: []string{}}
	for _, a := range s.store.ListAssets() {
		if a.Status != model.AssetStatusIdle {
			continue
		}
		res.Total++
		if err := s.deleteAssetCascade(a.ID); err != nil {
			res.Failed++
			res.FailedIDs = append(res.FailedIDs, a.ID)
			continue
		}
		res.Succeeded++
	}
	return res
}

// deleteAssetCascade 删除资产及其关联的领用记录。
func (s *Service) deleteAssetCascade(assetID string) error {
	for _, as := range s.store.ListAssignmentsByAsset(assetID) {
		_ = s.store.DeleteAssignment(as.ID)
	}
	return s.store.DeleteAsset(assetID)
}
