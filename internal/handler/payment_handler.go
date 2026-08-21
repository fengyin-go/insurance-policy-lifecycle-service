package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerPaymentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/payments", s.createPayment)
	mux.HandleFunc("GET /api/payments", s.listPayments)
	mux.HandleFunc("GET /api/payments/{id}", s.getPayment)
	mux.HandleFunc("PUT /api/payments/{id}", s.updatePayment)
	mux.HandleFunc("DELETE /api/payments/{id}", s.deletePayment)
}

type createPaymentRequest struct {
	PolicyID    string `json:"policy_id"`
	Amount      int64  `json:"amount"`
	PayDate     string `json:"pay_date"`
	Method      string `json:"method"`
	Transaction string `json:"transaction"`
	Status      string `json:"status"`
}

func (s *Server) createPayment(w http.ResponseWriter, r *http.Request) {
	var req createPaymentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePayment(model.Payment{
		PolicyID: req.PolicyID, Amount: req.Amount, PayDate: req.PayDate,
		Method: req.Method, Transaction: req.Transaction, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPayments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PaymentFilter{
		PolicyID:   r.URL.Query().Get("policy_id"),
		Status:     r.URL.Query().Get("status"),
		Method:     r.URL.Query().Get("method"),
		PayDateGte: r.URL.Query().Get("pay_date_gte"),
		PayDateLte: r.URL.Query().Get("pay_date_lte"),
	}
	items, total, err := s.svc.ListPayments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPayment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetPayment(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updatePaymentRequest struct {
	Amount      int64  `json:"amount"`
	PayDate     string `json:"pay_date"`
	Method      string `json:"method"`
	Transaction string `json:"transaction"`
	Status      string `json:"status"`
}

func (s *Server) updatePayment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePaymentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePayment(id, model.Payment{
		Amount: req.Amount, PayDate: req.PayDate, Method: req.Method,
		Transaction: req.Transaction, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePayment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePayment(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
