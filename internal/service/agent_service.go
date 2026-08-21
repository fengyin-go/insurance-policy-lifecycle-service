package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

func (s *Service) CreateAgent(input model.Agent) (*model.Agent, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	a := &model.Agent{
		ID:             idgen.Hex(),
		Name:           input.Name,
		Code:           input.Code,
		Phone:          input.Phone,
		Email:          input.Email,
		CommissionRate: input.CommissionRate,
		Level:          input.Level,
		Status:         input.Status,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateAgent(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAgent(id string) (*model.Agent, error) {
	return s.store.GetAgent(id)
}

func (s *Service) ListAgents(filter model.AgentFilter, page, size int) ([]*model.Agent, int, error) {
	all := s.store.ListAgents()
	matched := make([]*model.Agent, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Agent{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAgent(id string, input model.Agent) (*model.Agent, error) {
	a, err := s.store.GetAgent(id)
	if err != nil {
		return nil, err
	}
	a.Name = input.Name
	a.Code = input.Code
	a.Phone = input.Phone
	a.Email = input.Email
	a.CommissionRate = input.CommissionRate
	a.Level = input.Level
	a.Status = input.Status
	a.UpdatedAt = time.Now()
	if err := a.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateAgent(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeleteAgent(id string) error {
	return s.store.DeleteAgent(id)
}
