package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreateCommission(c *model.Commission) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commissions[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCommission(id string) (*model.Commission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.commissions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCommissions() []*model.Commission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Commission, 0, len(s.commissions))
	for _, c := range s.commissions {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) ListCommissionsByAgent(agentID string) []*model.Commission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Commission, 0)
	for _, c := range s.commissions {
		if c.AgentID == agentID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) ListCommissionsByPolicy(policyID string) []*model.Commission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Commission, 0)
	for _, c := range s.commissions {
		if c.PolicyID == policyID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) SumCommissionsByAgent(agentID string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var total int64
	for _, c := range s.commissions {
		if c.AgentID == agentID && c.Status == model.CommissionStatusSettled {
			total += c.Amount
		}
	}
	return total
}

func (s *MemoryStore) UpdateCommission(c *model.Commission) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.commissions[c.ID]; !ok {
		return ErrNotFound
	}
	s.commissions[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCommission(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.commissions[id]; !ok {
		return ErrNotFound
	}
	delete(s.commissions, id)
	return nil
}
