package handler

import (
	"net/http"
	"strconv"

	"assetmgmt/pkg/httpx"
)

func (s *Server) registerReportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/reports/categories", s.categoryAssetReport)
	mux.HandleFunc("GET /api/reports/top-assets", s.topAssetsByAssignments)
	mux.HandleFunc("GET /api/reports/maintenance", s.maintenanceStats)
}

func (s *Server) categoryAssetReport(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetCategoryAssetReport())
}

func (s *Server) topAssetsByAssignments(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 10
	}
	httpx.OK(w, s.svc.GetTopAssetsByAssignments(limit))
}

func (s *Server) maintenanceStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetMaintenanceStats())
}
