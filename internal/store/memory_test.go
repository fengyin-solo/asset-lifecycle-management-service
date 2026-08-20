package store

import (
	"testing"
	"time"

	"assetmgmt/internal/model"
)

func TestAssetStore(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Asset{ID: "a1", AssetNo: "NO001", Name: "电脑", CategoryID: "c1", Status: model.AssetStatusIdle, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.CreateAsset(a); err != nil {
		t.Fatalf("create asset: %v", err)
	}
	if err := s.CreateAsset(&model.Asset{ID: "a2", AssetNo: "NO001"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	got, err := s.GetAsset("a1")
	if err != nil {
		t.Fatalf("get asset: %v", err)
	}
	if got.AssetNo != "NO001" {
		t.Fatalf("asset no mismatch")
	}
	byNo, err := s.GetAssetByNo("NO001")
	if err != nil || byNo.ID != "a1" {
		t.Fatalf("get by no failed")
	}
	if _, err := s.GetAssetByNo("NO999"); err != ErrNotFound {
		t.Fatalf("expect not found by no, got %v", err)
	}
	if _, err := s.GetAsset("not-exist"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	list := s.ListAssets()
	if len(list) != 1 {
		t.Fatalf("list len want 1, got %d", len(list))
	}
	a.Name = "笔记本"
	if err := s.UpdateAsset(a); err != nil {
		t.Fatalf("update asset: %v", err)
	}
	if err := s.UpdateAsset(&model.Asset{ID: "not-exist"}); err != ErrNotFound {
		t.Fatalf("expect not found on update, got %v", err)
	}
	a2 := &model.Asset{ID: "a2", AssetNo: "NO002", Name: "显示器", CategoryID: "c1", Status: model.AssetStatusInUse, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	_ = s.CreateAsset(a2)
	if err := s.UpdateAsset(&model.Asset{ID: "a1", AssetNo: "NO002"}); err != ErrConflict {
		t.Fatalf("expect conflict on update, got %v", err)
	}
	if err := s.DeleteAsset("a1"); err != nil {
		t.Fatalf("delete asset: %v", err)
	}
	if err := s.DeleteAsset("a1"); err != ErrNotFound {
		t.Fatalf("expect not found on delete, got %v", err)
	}
	stats := s.CountAssetsByStatus()
	if stats[model.AssetStatusInUse] != 1 {
		t.Fatalf("stats mismatch")
	}
	catStats := s.CountAssetsByCategory()
	if catStats["c1"] != 1 {
		t.Fatalf("category stats mismatch")
	}
}

func TestCategoryStore(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Category{ID: "c1", Name: "电子设备", Description: "desc"}
	if err := s.CreateCategory(c); err != nil {
		t.Fatalf("create category: %v", err)
	}
	if err := s.CreateCategory(&model.Category{ID: "c2", Name: "电子设备"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	if err := s.CreateCategory(&model.Category{ID: "c3", Name: "  电子设备  "}); err != ErrConflict {
		t.Fatalf("expect case-insensitive conflict, got %v", err)
	}
	got, err := s.GetCategory("c1")
	if err != nil {
		t.Fatalf("get category: %v", err)
	}
	if got.Name != "电子设备" {
		t.Fatalf("name mismatch")
	}
	byName, err := s.GetCategoryByName("电子设备")
	if err != nil || byName.ID != "c1" {
		t.Fatalf("get by name failed")
	}
	if _, err := s.GetCategoryByName("不存在的"); err != ErrNotFound {
		t.Fatalf("expect not found by name, got %v", err)
	}
	if _, err := s.GetCategory("not-exist"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	list := s.ListCategories()
	if len(list) != 1 {
		t.Fatalf("list len want 1, got %d", len(list))
	}
	c.Name = "IT设备"
	if err := s.UpdateCategory(c); err != nil {
		t.Fatalf("update category: %v", err)
	}
	if err := s.UpdateCategory(&model.Category{ID: "not-exist"}); err != ErrNotFound {
		t.Fatalf("expect not found on update, got %v", err)
	}
	c2 := &model.Category{ID: "c2", Name: "办公家具"}
	_ = s.CreateCategory(c2)
	c.Name = "办公家具"
	if err := s.UpdateCategory(c); err != ErrConflict {
		t.Fatalf("expect conflict on update, got %v", err)
	}
	if err := s.DeleteCategory("c1"); err != nil {
		t.Fatalf("delete category: %v", err)
	}
	if err := s.DeleteCategory("c1"); err != ErrNotFound {
		t.Fatalf("expect not found on delete, got %v", err)
	}
}

func TestAssignmentStore(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Assignment{ID: "as1", AssetID: "a1", Assignee: "张三", Type: model.AssignmentTypeAssign, CreatedAt: time.Now()}
	if err := s.CreateAssignment(a); err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	got, err := s.GetAssignment("as1")
	if err != nil {
		t.Fatalf("get assignment: %v", err)
	}
	if got.Assignee != "张三" {
		t.Fatalf("assignee mismatch")
	}
	if _, err := s.GetAssignment("not-exist"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	list := s.ListAssignments()
	if len(list) != 1 {
		t.Fatalf("list len want 1, got %d", len(list))
	}
	byAsset := s.ListAssignmentsByAsset("a1")
	if len(byAsset) != 1 {
		t.Fatalf("by asset len want 1, got %d", len(byAsset))
	}
	if err := s.DeleteAssignment("as1"); err != nil {
		t.Fatalf("delete assignment: %v", err)
	}
	if err := s.DeleteAssignment("as1"); err != ErrNotFound {
		t.Fatalf("expect not found on delete, got %v", err)
	}
}

func TestAssignmentStateMachine(t *testing.T) {
	s := NewMemoryStore()
	cat := &model.Category{ID: "c1", Name: "设备"}
	_ = s.CreateCategory(cat)
	asset := &model.Asset{ID: "a1", AssetNo: "N001", Name: "主机", CategoryID: "c1", Status: model.AssetStatusIdle, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	_ = s.CreateAsset(asset)

	assign := &model.Assignment{ID: "as1", AssetID: "a1", Assignee: "李四", Type: model.AssignmentTypeAssign, CreatedAt: time.Now()}
	_ = s.CreateAssignment(assign)
	asset.Status = model.AssetStatusInUse
	_ = s.UpdateAsset(asset)

	ret, _ := s.GetAsset("a1")
	if ret.Status != model.AssetStatusInUse {
		t.Fatalf("after assign, asset status want in_use, got %s", ret.Status)
	}

	retAssign := &model.Assignment{ID: "as2", AssetID: "a1", Assignee: "李四", Type: model.AssignmentTypeReturn, CreatedAt: time.Now()}
	_ = s.CreateAssignment(retAssign)
	asset.Status = model.AssetStatusIdle
	_ = s.UpdateAsset(asset)

	ret, _ = s.GetAsset("a1")
	if ret.Status != model.AssetStatusIdle {
		t.Fatalf("after return, asset status want idle, got %s", ret.Status)
	}

	asset.Status = model.AssetStatusRetired
	_ = s.UpdateAsset(asset)
	ret, _ = s.GetAsset("a1")
	if ret.Status != model.AssetStatusRetired {
		t.Fatalf("retired asset status mismatch")
	}
}
