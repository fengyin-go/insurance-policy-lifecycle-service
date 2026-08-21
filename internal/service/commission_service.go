package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/internal/store"
	"insurance/pkg/idgen"
)

func (s *Service) CreateCommission(input model.Commission) (*model.Commission, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetAgent(input.AgentID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("agent_id", "关联代理人不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetPolicy(input.PolicyID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("policy_id", "关联保单不存在")
		}
		return nil, err
	}
	now := time.Now()
	c := &model.Commission{
		ID:        idgen.Hex(),
		AgentID:   input.AgentID,
		PolicyID:  input.PolicyID,
		Amount:    input.Amount,
		Status:    model.CommissionStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateCommission(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GenerateCommissionForPolicy(policyID string) (*model.Commission, error) {
	policy, err := s.store.GetPolicy(policyID)
	if err != nil {
		return nil, err
	}
	agent, err := s.store.GetAgent(policy.AgentID)
	if err != nil {
		return nil, err
	}
	amount := agent.CommissionAmount(policy.Premium)
	if amount < 0 {
		amount = 0
	}
	return s.CreateCommission(model.Commission{
		AgentID:  agent.ID,
		PolicyID: policy.ID,
		Amount:   amount,
	})
}

func (s *Service) GetCommission(id string) (*model.Commission, error) {
	return s.store.GetCommission(id)
}

func (s *Service) ListCommissions(filter model.CommissionFilter, page, size int) ([]*model.Commission, int, error) {
	all := s.store.ListCommissions()
	matched := make([]*model.Commission, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Commission{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) SettleCommission(id string) (*model.Commission, error) {
	c, err := s.store.GetCommission(id)
	if err != nil {
		return nil, err
	}
	if c.Status != model.CommissionStatusPending {
		return nil, model.NewValidationError("status", "只有待结算佣金可以结算")
	}
	now := time.Now()
	c.Status = model.CommissionStatusSettled
	c.SettledAt = &now
	c.UpdatedAt = now
	if err := s.store.UpdateCommission(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) CancelCommission(id string) (*model.Commission, error) {
	c, err := s.store.GetCommission(id)
	if err != nil {
		return nil, err
	}
	if c.Status == model.CommissionStatusSettled {
		return nil, model.NewValidationError("status", "已结算佣金不能取消")
	}
	c.Status = model.CommissionStatusCancelled
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCommission(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCommission(id string) error {
	return s.store.DeleteCommission(id)
}
