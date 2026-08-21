package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/internal/store"
	"insurance/pkg/idgen"
)

func (s *Service) CreatePolicy(input model.Policy) (*model.Policy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetProduct(input.ProductID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("product_id", "关联险种不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetCustomer(input.CustomerID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("customer_id", "关联投保人不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetAgent(input.AgentID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("agent_id", "关联代理人不存在")
		}
		return nil, err
	}
	product, _ := s.store.GetProduct(input.ProductID)
	if product.Status != model.ProductStatusOnSale {
		return nil, model.NewValidationError("product_id", "险种已下架，无法投保")
	}
	now := time.Now()
	p := &model.Policy{
		ID:          idgen.Hex(),
		PolicyNo:    input.PolicyNo,
		ProductID:   input.ProductID,
		CustomerID:  input.CustomerID,
		AgentID:     input.AgentID,
		Beneficiary: input.Beneficiary,
		StartDate:   input.StartDate,
		EndDate:     input.EndDate,
		Premium:     input.Premium,
		PaidAmount:  0,
		Status:      model.PolicyStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreatePolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetPolicy(id string) (*model.Policy, error) {
	return s.store.GetPolicy(id)
}

func (s *Service) ListPolicies(filter model.PolicyFilter, page, size int) ([]*model.Policy, int, error) {
	all := s.store.ListPolicies()
	matched := make([]*model.Policy, 0, len(all))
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
		return []*model.Policy{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePolicy(id string, input model.Policy) (*model.Policy, error) {
	p, err := s.store.GetPolicy(id)
	if err != nil {
		return nil, err
	}
	p.Beneficiary = input.Beneficiary
	p.StartDate = input.StartDate
	p.EndDate = input.EndDate
	p.Premium = input.Premium
	p.UpdatedAt = time.Now()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) UpdatePolicyStatus(id string, newStatus string) (*model.Policy, error) {
	p, err := s.store.GetPolicy(id)
	if err != nil {
		return nil, err
	}
	if !model.PolicyCanTransition(p.Status, newStatus) {
		return nil, model.NewValidationError("status", "保单状态不允许从 "+p.Status+" 变更为 "+newStatus)
	}
	p.Status = newStatus
	p.UpdatedAt = time.Now()
	if err := s.store.UpdatePolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) DeletePolicy(id string) error {
	return s.store.DeletePolicy(id)
}
