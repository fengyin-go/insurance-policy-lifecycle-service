package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreateCustomer(c *model.Customer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.customers {
		if exist.IDCard == c.IDCard {
			return ErrConflict
		}
	}
	s.customers[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCustomer(id string) (*model.Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.customers[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) GetCustomerByIDCard(idCard string) (*model.Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.customers {
		if c.IDCard == idCard {
			return c, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCustomers() []*model.Customer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Customer, 0, len(s.customers))
	for _, c := range s.customers {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateCustomer(c *model.Customer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.customers[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.customers {
		if exist.ID != c.ID && exist.IDCard == c.IDCard {
			return ErrConflict
		}
	}
	s.customers[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCustomer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.customers[id]; !ok {
		return ErrNotFound
	}
	delete(s.customers, id)
	return nil
}
