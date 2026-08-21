package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

func (s *Service) CreateProduct(input model.Product) (*model.Product, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	p := &model.Product{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Code:        input.Code,
		Category:    input.Category,
		Description: input.Description,
		Premium:     input.Premium,
		Coverage:    input.Coverage,
		Period:      input.Period,
		Status:      input.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateProduct(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetProduct(id string) (*model.Product, error) {
	return s.store.GetProduct(id)
}

func (s *Service) ListProducts(filter model.ProductFilter, page, size int) ([]*model.Product, int, error) {
	all := s.store.ListProducts()
	matched := make([]*model.Product, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Product{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateProduct(id string, input model.Product) (*model.Product, error) {
	p, err := s.store.GetProduct(id)
	if err != nil {
		return nil, err
	}
	p.Name = input.Name
	p.Code = input.Code
	p.Category = input.Category
	p.Description = input.Description
	p.Premium = input.Premium
	p.Coverage = input.Coverage
	p.Period = input.Period
	p.Status = input.Status
	p.UpdatedAt = time.Now()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateProduct(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) DeleteProduct(id string) error {
	return s.store.DeleteProduct(id)
}
