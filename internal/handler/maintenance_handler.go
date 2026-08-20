package handler

import (
	"net/http"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/httpx"
)

func (s *Server) registerMaintenanceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/maintenances", s.createMaintenance)
	mux.HandleFunc("GET /api/maintenances", s.listMaintenances)
	mux.HandleFunc("GET /api/maintenances/{id}", s.getMaintenance)
	mux.HandleFunc("POST /api/maintenances/{id}/transition", s.transitionMaintenance)
	mux.HandleFunc("DELETE /api/maintenances/{id}", s.deleteMaintenance)
}

type createMaintenanceRequest struct {
	AssetID    string `json:"asset_id"`
	SupplierID string `json:"supplier_id"`
	Reason     string `json:"reason"`
	Cost       int64  `json:"cost"`
	Status     string `json:"status"`
}

func (s *Server) createMaintenance(w http.ResponseWriter, r *http.Request) {
	var req createMaintenanceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateMaintenance(model.MaintenanceRecord{
		AssetID:    req.AssetID,
		SupplierID: req.SupplierID,
		Reason:     req.Reason,
		Cost:       req.Cost,
		Status:     req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listMaintenances(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.MaintenanceFilter{
		AssetID: r.URL.Query().Get("asset_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListMaintenances(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getMaintenance(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetMaintenance(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type transitionMaintenanceRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionMaintenance(w http.ResponseWriter, r *http.Request) {
	var req transitionMaintenanceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.TransitionMaintenance(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteMaintenance(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteMaintenance(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
