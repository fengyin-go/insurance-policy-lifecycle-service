package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerCustomerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/customers", s.createCustomer)
	mux.HandleFunc("GET /api/customers", s.listCustomers)
	mux.HandleFunc("GET /api/customers/{id}", s.getCustomer)
	mux.HandleFunc("PUT /api/customers/{id}", s.updateCustomer)
	mux.HandleFunc("DELETE /api/customers/{id}", s.deleteCustomer)
}

type createCustomerRequest struct {
	Name       string `json:"name"`
	IDCard     string `json:"id_card"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Gender     string `json:"gender"`
	BirthDate  string `json:"birth_date"`
	Address    string `json:"address"`
	Occupation string `json:"occupation"`
}

func (s *Server) createCustomer(w http.ResponseWriter, r *http.Request) {
	var req createCustomerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCustomer(model.Customer{
		Name: req.Name, IDCard: req.IDCard, Phone: req.Phone, Email: req.Email,
		Gender: req.Gender, BirthDate: req.BirthDate, Address: req.Address, Occupation: req.Occupation,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCustomers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CustomerFilter{
		Keyword: r.URL.Query().Get("keyword"),
		Gender:  r.URL.Query().Get("gender"),
		Phone:   r.URL.Query().Get("phone"),
	}
	items, total, err := s.svc.ListCustomers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCustomer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCustomer(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCustomerRequest struct {
	Name       string `json:"name"`
	IDCard     string `json:"id_card"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Gender     string `json:"gender"`
	BirthDate  string `json:"birth_date"`
	Address    string `json:"address"`
	Occupation string `json:"occupation"`
}

func (s *Server) updateCustomer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCustomerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCustomer(id, model.Customer{
		Name: req.Name, IDCard: req.IDCard, Phone: req.Phone, Email: req.Email,
		Gender: req.Gender, BirthDate: req.BirthDate, Address: req.Address, Occupation: req.Occupation,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCustomer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCustomer(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
