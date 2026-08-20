package handler

import (
	"net/http"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/httpx"
)

func (s *Server) registerAssetRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/assets", s.createAsset)
	mux.HandleFunc("GET /api/assets", s.listAssets)
	mux.HandleFunc("GET /api/assets/stats", s.getAssetStats)
	mux.HandleFunc("GET /api/assets/{id}", s.getAsset)
	mux.HandleFunc("GET /api/assets/{id}/history", s.getAssetHistory)
	mux.HandleFunc("PUT /api/assets/{id}", s.updateAsset)
	mux.HandleFunc("DELETE /api/assets/{id}", s.deleteAsset)
}

type createAssetRequest struct {
	AssetNo    string `json:"asset_no"`
	Name       string `json:"name"`
	CategoryID string `json:"category_id"`
	PurchaseAt string `json:"purchase_at"`
}

func (s *Server) createAsset(w http.ResponseWriter, r *http.Request) {
	var req createAssetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAsset(model.Asset{AssetNo: req.AssetNo, Name: req.Name, CategoryID: req.CategoryID, PurchaseAt: req.PurchaseAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AssetFilter{
		CategoryID: r.URL.Query().Get("category"),
		Status:     r.URL.Query().Get("status"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListAssets(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAsset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAsset(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) getAssetStats(w http.ResponseWriter, r *http.Request) {
	stats := s.svc.GetAssetStats()
	httpx.OK(w, stats)
}

func (s *Server) getAssetHistory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	items, err := s.svc.AssetAssignmentsHistory(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

type updateAssetRequest struct {
	AssetNo    string `json:"asset_no"`
	Name       string `json:"name"`
	CategoryID string `json:"category_id"`
	PurchaseAt string `json:"purchase_at"`
}

func (s *Server) updateAsset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateAssetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateAsset(id, model.Asset{AssetNo: req.AssetNo, Name: req.Name, CategoryID: req.CategoryID, PurchaseAt: req.PurchaseAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAsset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAsset(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
