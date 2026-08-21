package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreatePolicy(p *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.policies {
		if exist.PolicyNo == p.PolicyNo {
			return ErrConflict
		}
	}
	s.policies[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPolicy(id string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.policies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) GetPolicyByPolicyNo(policyNo string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.policies {
		if p.PolicyNo == policyNo {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListPolicies() []*model.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Policy, 0, len(s.policies))
	for _, p := range s.policies {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) ListPoliciesByCustomer(customerID string) []*model.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Policy, 0)
	for _, p := range s.policies {
		if p.CustomerID == customerID {
			list = append(list, p)
		}
	}
	return list
}

func (s *MemoryStore) ListPoliciesByAgent(agentID string) []*model.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Policy, 0)
	for _, p := range s.policies {
		if p.AgentID == agentID {
			list = append(list, p)
		}
	}
	return list
}

func (s *MemoryStore) UpdatePolicy(p *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.policies {
		if exist.ID != p.ID && exist.PolicyNo == p.PolicyNo {
			return ErrConflict
		}
	}
	s.policies[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[id]; !ok {
		return ErrNotFound
	}
	delete(s.policies, id)
	return nil
}
