package service

import (
	"sort"
)

// CategoryAssetCount 分类资产数量统计。
type CategoryAssetCount struct {
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	AssetCount   int    `json:"asset_count"`
}

// GetCategoryAssetReport 按分类统计资产数量（含分类名称）。
func (s *Service) GetCategoryAssetReport() []CategoryAssetCount {
	nameByID := make(map[string]string)
	for _, c := range s.store.ListCategories() {
		nameByID[c.ID] = c.Name
	}
	count := s.store.CountAssetsByCategory()
	result := make([]CategoryAssetCount, 0, len(count))
	for id, n := range count {
		result = append(result, CategoryAssetCount{
			CategoryID:   id,
			CategoryName: nameByID[id],
			AssetCount:   n,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].AssetCount > result[j].AssetCount
	})
	return result
}

// AssetAssignmentCount 资产领用次数统计。
type AssetAssignmentCount struct {
	AssetID   string `json:"asset_id"`
	AssetName string `json:"asset_name"`
	AssetNo   string `json:"asset_no"`
	Times     int    `json:"times"`
}

// GetTopAssetsByAssignments 按领用次数统计资产 TOP N。
func (s *Service) GetTopAssetsByAssignments(limit int) []AssetAssignmentCount {
	nameByID := make(map[string]string)
	noByID := make(map[string]string)
	for _, a := range s.store.ListAssets() {
		nameByID[a.ID] = a.Name
		noByID[a.ID] = a.AssetNo
	}
	times := make(map[string]int)
	for _, as := range s.store.ListAssignments() {
		times[as.AssetID]++
	}
	result := make([]AssetAssignmentCount, 0, len(times))
	for id, n := range times {
		result = append(result, AssetAssignmentCount{
			AssetID:   id,
			AssetName: nameByID[id],
			AssetNo:   noByID[id],
			Times:     n,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Times != result[j].Times {
			return result[i].Times > result[j].Times
		}
		return result[i].AssetID < result[j].AssetID
	})
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result
}

// MaintenanceStats 维修统计。
type MaintenanceStats struct {
	Total      int            `json:"total"`
	ByStatus   map[string]int `json:"by_status"`
	TotalCost  int64          `json:"total_cost"`
	AssetCount int            `json:"asset_count"`
}

// GetMaintenanceStats 统计维修记录的状态分布与总费用。
func (s *Service) GetMaintenanceStats() *MaintenanceStats {
	ms := &MaintenanceStats{ByStatus: make(map[string]int)}
	assetSet := make(map[string]bool)
	for _, m := range s.store.ListMaintenances() {
		ms.Total++
		ms.ByStatus[m.Status]++
		ms.TotalCost += m.Cost
		assetSet[m.AssetID] = true
	}
	ms.AssetCount = len(assetSet)
	return ms
}
