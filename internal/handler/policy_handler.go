package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerPolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/policies", s.createPolicy)
	mux.HandleFunc("GET /api/policies", s.listPolicies)
	mux.HandleFunc("GET /api/policies/{id}", s.getPolicy)
	mux.HandleFunc("PUT /api/policies/{id}", s.updatePolicy)
	mux.HandleFunc("PATCH /api/policies/{id}/status", s.updatePolicyStatus)
	mux.HandleFunc("DELETE /api/policies/{id}", s.deletePolicy)
}

type createPolicyRequest struct {
	PolicyNo    string `json:"policy_no"`
	ProductID   string `json:"product_id"`
	CustomerID  string `json:"customer_id"`
	AgentID     string `json:"agent_id"`
	Beneficiary string `json:"beneficiary"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Premium     int64  `json:"premium"`
}

func (s *Server) createPolicy(w http.ResponseWriter, r *http.Request) {
	var req createPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePolicy(model.Policy{
		PolicyNo: req.PolicyNo, ProductID: req.ProductID, CustomerID: req.CustomerID,
		AgentID: req.AgentID, Beneficiary: req.Beneficiary,
		StartDate: req.StartDate, EndDate: req.EndDate, Premium: req.Premium,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPolicies(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PolicyFilter{
		ProductID:    r.URL.Query().Get("product_id"),
		CustomerID:   r.URL.Query().Get("customer_id"),
		AgentID:      r.URL.Query().Get("agent_id"),
		Status:       r.URL.Query().Get("status"),
		Keyword:      r.URL.Query().Get("keyword"),
		StartDateGte: r.URL.Query().Get("start_date_gte"),
		StartDateLte: r.URL.Query().Get("start_date_lte"),
	}
	items, total, err := s.svc.ListPolicies(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetPolicy(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updatePolicyRequest struct {
	Beneficiary string `json:"beneficiary"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Premium     int64  `json:"premium"`
}

func (s *Server) updatePolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePolicy(id, model.Policy{
		Beneficiary: req.Beneficiary, StartDate: req.StartDate, EndDate: req.EndDate, Premium: req.Premium,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updatePolicyStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) updatePolicyStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePolicyStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePolicyStatus(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePolicy(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
