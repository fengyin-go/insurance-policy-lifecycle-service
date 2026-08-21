package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/internal/store"
	"insurance/pkg/idgen"
)

func (s *Service) CreatePayment(input model.Payment) (*model.Payment, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	_, err := s.store.GetPolicy(input.PolicyID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("policy_id", "关联保单不存在")
		}
		return nil, err
	}
	now := time.Now()
	pay := &model.Payment{
		ID:          idgen.Hex(),
		PolicyID:    input.PolicyID,
		Amount:      input.Amount,
		PayDate:     input.PayDate,
		Method:      input.Method,
		Transaction: input.Transaction,
		Status:      input.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreatePayment(pay); err != nil {
		return nil, err
	}
	if pay.Status == model.PaymentStatusSuccess {
		s.tryActivatePolicy(pay.PolicyID)
	}
	return pay, nil
}

func (s *Service) tryActivatePolicy(policyID string) {
	policy, err := s.store.GetPolicy(policyID)
	if err != nil {
		return
	}
	paid := s.store.SumPaymentsByPolicy(policyID)
	policy.PaidAmount = paid
	if paid >= policy.Premium && policy.Status == model.PolicyStatusPending {
		policy.Status = model.PolicyStatusActive
	}
	policy.UpdatedAt = time.Now()
	_ = s.store.UpdatePolicy(policy)
}

func (s *Service) GetPayment(id string) (*model.Payment, error) {
	return s.store.GetPayment(id)
}

func (s *Service) ListPayments(filter model.PaymentFilter, page, size int) ([]*model.Payment, int, error) {
	all := s.store.ListPayments()
	matched := make([]*model.Payment, 0, len(all))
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
		return []*model.Payment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePayment(id string, input model.Payment) (*model.Payment, error) {
	p, err := s.store.GetPayment(id)
	if err != nil {
		return nil, err
	}
	p.Amount = input.Amount
	p.PayDate = input.PayDate
	p.Method = input.Method
	p.Transaction = input.Transaction
	p.Status = input.Status
	p.UpdatedAt = time.Now()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePayment(p); err != nil {
		return nil, err
	}
	if p.Status == model.PaymentStatusSuccess {
		s.tryActivatePolicy(p.PolicyID)
	}
	return p, nil
}

func (s *Service) DeletePayment(id string) error {
	return s.store.DeletePayment(id)
}
