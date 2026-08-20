package handler

import (
	"net/http"

	"assetmgmt/pkg/httpx"
)

func (s *Server) registerBatchRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/assets/batch-retire", s.batchRetireIdleAssets)
	mux.HandleFunc("POST /api/assets/batch-delete-idle", s.batchDeleteIdleAssets)
}

func (s *Server) batchRetireIdleAssets(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.BatchRetireIdleAssets())
}

func (s *Server) batchDeleteIdleAssets(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.BatchDeleteIdleAssets())
}
