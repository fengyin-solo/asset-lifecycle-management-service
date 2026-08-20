package handler

import (
	"net/http"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/httpx"
)

func (s *Server) registerAssignmentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/assignments", s.createAssignment)
	mux.HandleFunc("GET /api/assignments", s.listAssignments)
	mux.HandleFunc("GET /api/assignments/{id}", s.getAssignment)
	mux.HandleFunc("DELETE /api/assignments/{id}", s.deleteAssignment)
}

type createAssignmentRequest struct {
	AssetID  string `json:"asset_id"`
	Assignee string `json:"assignee"`
	Type     string `json:"type"`
	Remark   string `json:"remark"`
}

func (s *Server) createAssignment(w http.ResponseWriter, r *http.Request) {
	var req createAssignmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAssignment(model.Assignment{AssetID: req.AssetID, Assignee: req.Assignee, Type: req.Type, Remark: req.Remark})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAssignments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	items, total, err := s.svc.ListAssignments(pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAssignment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAssignment(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAssignment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAssignment(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
