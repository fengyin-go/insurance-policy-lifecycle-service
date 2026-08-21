package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreateClaim(c *model.Claim) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.claims {
		if exist.ClaimNo == c.ClaimNo {
			return ErrConflict
		}
	}
	s.claims[c.ID] = c
	return nil
}

func (s *MemoryStore) GetClaim(id string) (*model.Claim, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.claims[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) GetClaimByClaimNo(claimNo string) (*model.Claim, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.claims {
		if c.ClaimNo == claimNo {
			return c, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListClaims() []*model.Claim {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Claim, 0, len(s.claims))
	for _, c := range s.claims {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) ListClaimsByPolicy(policyID string) []*model.Claim {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Claim, 0)
	for _, c := range s.claims {
		if c.PolicyID == policyID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) ListClaimsByCustomer(customerID string) []*model.Claim {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Claim, 0)
	for _, c := range s.claims {
		if c.CustomerID == customerID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) UpdateClaim(c *model.Claim) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.claims[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.claims {
		if exist.ID != c.ID && exist.ClaimNo == c.ClaimNo {
			return ErrConflict
		}
	}
	s.claims[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteClaim(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.claims[id]; !ok {
		return ErrNotFound
	}
	delete(s.claims, id)
	return nil
}
