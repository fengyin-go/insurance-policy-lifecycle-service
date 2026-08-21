package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerProductRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/products", s.createProduct)
	mux.HandleFunc("GET /api/products", s.listProducts)
	mux.HandleFunc("GET /api/products/{id}", s.getProduct)
	mux.HandleFunc("PUT /api/products/{id}", s.updateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", s.deleteProduct)
}

type createProductRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Premium     int64  `json:"premium"`
	Coverage    int64  `json:"coverage"`
	Period      int    `json:"period"`
	Status      string `json:"status"`
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateProduct(model.Product{
		Name: req.Name, Code: req.Code, Category: req.Category, Description: req.Description,
		Premium: req.Premium, Coverage: req.Coverage, Period: req.Period, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ProductFilter{
		Category:   r.URL.Query().Get("category"),
		Status:     r.URL.Query().Get("status"),
		Keyword:    r.URL.Query().Get("keyword"),
		MinPremium: parseInt64(r.URL.Query().Get("min_premium")),
		MaxPremium: parseInt64(r.URL.Query().Get("max_premium")),
	}
	items, total, err := s.svc.ListProducts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetProduct(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updateProductRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Premium     int64  `json:"premium"`
	Coverage    int64  `json:"coverage"`
	Period      int    `json:"period"`
	Status      string `json:"status"`
}

func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateProductRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateProduct(id, model.Product{
		Name: req.Name, Code: req.Code, Category: req.Category, Description: req.Description,
		Premium: req.Premium, Coverage: req.Coverage, Period: req.Period, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteProduct(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
