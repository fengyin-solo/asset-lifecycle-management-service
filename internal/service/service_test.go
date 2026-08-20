package service

import (
	"testing"

	"assetmgmt/internal/config"
	"assetmgmt/internal/model"
	"assetmgmt/internal/store"
	"assetmgmt/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestCreateAssetValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateAsset(model.Asset{AssetNo: "", Name: "电脑"})
	if !model.IsValidationError(err) {
		t.Fatalf("expect validation error, got %v", err)
	}
	_, err = svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "电脑", CategoryID: ""})
	if !model.IsValidationError(err) {
		t.Fatalf("expect validation error for category, got %v", err)
	}
}

func TestAssetCRUD(t *testing.T) {
	svc := newTestService()
	cat, _ := svc.CreateCategory(model.Category{Name: "IT设备"})
	a, err := svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "笔记本", CategoryID: cat.ID})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	if a.Status != model.AssetStatusIdle {
		t.Fatalf("default status want idle, got %s", a.Status)
	}
	got, err := svc.GetAsset(a.ID)
	if err != nil || got.Name != "笔记本" {
		t.Fatalf("get asset failed")
	}
	items, total, err := svc.ListAssets(model.AssetFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list assets failed")
	}
	up, err := svc.UpdateAsset(a.ID, model.Asset{Name: "游戏本"})
	if err != nil || up.Name != "游戏本" {
		t.Fatalf("update asset failed")
	}
	if err := svc.DeleteAsset(a.ID); err != nil {
		t.Fatalf("delete asset: %v", err)
	}
	if _, err := svc.GetAsset(a.ID); err == nil {
		t.Fatalf("expect not found after delete")
	}
}

func TestAssetFilterAndPagination(t *testing.T) {
	svc := newTestService()
	cat, _ := svc.CreateCategory(model.Category{Name: "IT设备"})
	for i := 0; i < 5; i++ {
		status := model.AssetStatusIdle
		if i%2 == 0 {
			status = model.AssetStatusInUse
		}
		svc.CreateAsset(model.Asset{AssetNo: "A00" + string(rune('1'+i)), Name: "设备" + string(rune('1'+i)), CategoryID: cat.ID, Status: status})
	}
	items, total, _ := svc.ListAssets(model.AssetFilter{Status: model.AssetStatusInUse}, 1, 10)
	if total != 3 {
		t.Fatalf("filter by status want 3, got %d", total)
	}
	items, total, _ = svc.ListAssets(model.AssetFilter{Keyword: "设备1"}, 1, 10)
	if total != 1 || len(items) != 1 {
		t.Fatalf("filter by keyword failed")
	}
	items, total, _ = svc.ListAssets(model.AssetFilter{}, 1, 2)
	if len(items) != 2 {
		t.Fatalf("pagination failed")
	}
	items, total, _ = svc.ListAssets(model.AssetFilter{}, 10, 10)
	if len(items) != 0 {
		t.Fatalf("out of range pagination failed")
	}
}

func TestAssignmentStateMachine(t *testing.T) {
	svc := newTestService()
	cat, _ := svc.CreateCategory(model.Category{Name: "设备"})
	asset, _ := svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "主机", CategoryID: cat.ID})

	_, err := svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeAssign})
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	asset, _ = svc.GetAsset(asset.ID)
	if asset.Status != model.AssetStatusInUse {
		t.Fatalf("after assign want in_use, got %s", asset.Status)
	}

	_, err = svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeAssign})
	if !model.IsValidationError(err) {
		t.Fatalf("re-assign expect validation error, got %v", err)
	}

	_, err = svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeReturn})
	if err != nil {
		t.Fatalf("return: %v", err)
	}
	asset, _ = svc.GetAsset(asset.ID)
	if asset.Status != model.AssetStatusIdle {
		t.Fatalf("after return want idle, got %s", asset.Status)
	}

	asset.Status = model.AssetStatusRetired
	_ = svc.store.UpdateAsset(asset)
	_, err = svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeAssign})
	if !model.IsValidationError(err) {
		t.Fatalf("assign retired expect validation error, got %v", err)
	}

	_, err = svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeReturn})
	if !model.IsValidationError(err) {
		t.Fatalf("return retired expect validation error, got %v", err)
	}
}

func TestAssetStatsAndHistory(t *testing.T) {
	svc := newTestService()
	cat, _ := svc.CreateCategory(model.Category{Name: "设备"})
	asset, _ := svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "主机", CategoryID: cat.ID})
	stats := svc.GetAssetStats()
	if stats[model.AssetStatusIdle] != 1 {
		t.Fatalf("stats mismatch")
	}
	_, _ = svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeAssign})
	_, _ = svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeReturn})
	hist, err := svc.AssetAssignmentsHistory(asset.ID)
	if err != nil || len(hist) != 2 {
		t.Fatalf("history mismatch")
	}
	_, err = svc.AssetAssignmentsHistory("not-exist")
	if err == nil {
		t.Fatalf("expect error for non-exist asset")
	}
}

func TestCategoryCRUD(t *testing.T) {
	svc := newTestService()
	c, err := svc.CreateCategory(model.Category{Name: "办公设备"})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	got, err := svc.GetCategory(c.ID)
	if err != nil || got.Name != "办公设备" {
		t.Fatalf("get category failed")
	}
	up, err := svc.UpdateCategory(c.ID, model.Category{Name: "办公家具"})
	if err != nil || up.Name != "办公家具" {
		t.Fatalf("update category failed")
	}
	if err := svc.DeleteCategory(c.ID); err != nil {
		t.Fatalf("delete category: %v", err)
	}
}

func TestCategoryNameConflict(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateCategory(model.Category{Name: "IT"})
	_, err := svc.CreateCategory(model.Category{Name: "it"})
	if err == nil {
		t.Fatalf("expect conflict for same name different case")
	}
}

func TestAssetNoConflict(t *testing.T) {
	svc := newTestService()
	cat, _ := svc.CreateCategory(model.Category{Name: "设备"})
	_, _ = svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "主机", CategoryID: cat.ID})
	_, err := svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "显示器", CategoryID: cat.ID})
	if err == nil {
		t.Fatalf("expect conflict for same asset_no")
	}
}

func TestCreateAssetWithNonExistCategory(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "主机", CategoryID: "not-exist"})
	if !model.IsValidationError(err) {
		t.Fatalf("expect validation error for non-exist category, got %v", err)
	}
}

func TestAssignmentList(t *testing.T) {
	svc := newTestService()
	cat, _ := svc.CreateCategory(model.Category{Name: "设备"})
	asset, _ := svc.CreateAsset(model.Asset{AssetNo: "A001", Name: "主机", CategoryID: cat.ID})
	_, _ = svc.CreateAssignment(model.Assignment{AssetID: asset.ID, Assignee: "张三", Type: model.AssignmentTypeAssign})
	items, total, err := svc.ListAssignments(1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list assignments failed")
	}
}
