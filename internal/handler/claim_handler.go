package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerClaimRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/claims", s.createClaim)
	mux.HandleFunc("GET /api/claims", s.listClaims)
	mux.HandleFunc("GET /api/claims/{id}", s.getClaim)
	mux.HandleFunc("PATCH /api/claims/{id}/status", s.updateClaimStatus)
	mux.HandleFunc("DELETE /api/claims/{id}", s.deleteClaim)
}

type createClaimRequest struct {
	ClaimNo    string `json:"claim_no"`
	PolicyID   string `json:"policy_id"`
	CustomerID string `json:"customer_id"`
	Amount     int64  `json:"amount"`
	Reason     string `json:"reason"`
}

func (s *Server) createClaim(w http.ResponseWriter, r *http.Request) {
	var req createClaimRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateClaim(model.Claim{
		ClaimNo: req.ClaimNo, PolicyID: req.PolicyID, CustomerID: req.CustomerID,
		Amount: req.Amount, Reason: req.Reason,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listClaims(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ClaimFilter{
		PolicyID:   r.URL.Query().Get("policy_id"),
		CustomerID: r.URL.Query().Get("customer_id"),
		Status:     r.URL.Query().Get("status"),
		Keyword:    r.URL.Query().Get("keyword"),
		AmountGte:  parseInt64(r.URL.Query().Get("amount_gte")),
		AmountLte:  parseInt64(r.URL.Query().Get("amount_lte")),
	}
	items, total, err := s.svc.ListClaims(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getClaim(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetClaim(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateClaimStatusRequest struct {
	Status       string `json:"status"`
	ReviewRemark string `json:"review_remark"`
	ReviewerID   string `json:"reviewer_id"`
}

func (s *Server) updateClaimStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateClaimStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateClaimStatus(id, req.Status, req.ReviewRemark, req.ReviewerID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteClaim(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteClaim(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
