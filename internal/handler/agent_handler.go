package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerAgentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/agents", s.createAgent)
	mux.HandleFunc("GET /api/agents", s.listAgents)
	mux.HandleFunc("GET /api/agents/{id}", s.getAgent)
	mux.HandleFunc("PUT /api/agents/{id}", s.updateAgent)
	mux.HandleFunc("DELETE /api/agents/{id}", s.deleteAgent)
}

type createAgentRequest struct {
	Name           string `json:"name"`
	Code           string `json:"code"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	CommissionRate int    `json:"commission_rate"`
	Level          string `json:"level"`
	Status         string `json:"status"`
}

func (s *Server) createAgent(w http.ResponseWriter, r *http.Request) {
	var req createAgentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAgent(model.Agent{
		Name: req.Name, Code: req.Code, Phone: req.Phone, Email: req.Email,
		CommissionRate: req.CommissionRate, Level: req.Level, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAgents(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AgentFilter{
		Keyword: r.URL.Query().Get("keyword"),
		Status:  r.URL.Query().Get("status"),
		Level:   r.URL.Query().Get("level"),
	}
	items, total, err := s.svc.ListAgents(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAgent(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

type updateAgentRequest struct {
	Name           string `json:"name"`
	Code           string `json:"code"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	CommissionRate int    `json:"commission_rate"`
	Level          string `json:"level"`
	Status         string `json:"status"`
}

func (s *Server) updateAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateAgentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateAgent(id, model.Agent{
		Name: req.Name, Code: req.Code, Phone: req.Phone, Email: req.Email,
		CommissionRate: req.CommissionRate, Level: req.Level, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAgent(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
