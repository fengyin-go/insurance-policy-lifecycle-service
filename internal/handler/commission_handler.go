package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerCommissionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/commissions", s.createCommission)
	mux.HandleFunc("GET /api/commissions", s.listCommissions)
	mux.HandleFunc("GET /api/commissions/{id}", s.getCommission)
	mux.HandleFunc("POST /api/commissions/{id}/settle", s.settleCommission)
	mux.HandleFunc("POST /api/commissions/{id}/cancel", s.cancelCommission)
	mux.HandleFunc("DELETE /api/commissions/{id}", s.deleteCommission)
}

type createCommissionRequest struct {
	AgentID  string `json:"agent_id"`
	PolicyID string `json:"policy_id"`
	Amount   int64  `json:"amount"`
}

func (s *Server) createCommission(w http.ResponseWriter, r *http.Request) {
	var req createCommissionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCommission(model.Commission{
		AgentID: req.AgentID, PolicyID: req.PolicyID, Amount: req.Amount,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCommissions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CommissionFilter{
		AgentID:  r.URL.Query().Get("agent_id"),
		PolicyID: r.URL.Query().Get("policy_id"),
		Status:   r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCommissions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCommission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCommission(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) settleCommission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.SettleCommission(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) cancelCommission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.CancelCommission(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCommission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCommission(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
