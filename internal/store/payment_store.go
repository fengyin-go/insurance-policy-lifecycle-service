package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreatePayment(p *model.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.payments[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPayment(id string) (*model.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.payments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPayments() []*model.Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Payment, 0, len(s.payments))
	for _, p := range s.payments {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) ListPaymentsByPolicy(policyID string) []*model.Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Payment, 0)
	for _, p := range s.payments {
		if p.PolicyID == policyID {
			list = append(list, p)
		}
	}
	return list
}

func (s *MemoryStore) CountPaymentsByPolicy(policyID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, p := range s.payments {
		if p.PolicyID == policyID {
			count++
		}
	}
	return count
}

func (s *MemoryStore) SumPaymentsByPolicy(policyID string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var total int64
	for _, p := range s.payments {
		if p.PolicyID == policyID && p.Status == model.PaymentStatusSuccess {
			total += p.Amount
		}
	}
	return total
}

func (s *MemoryStore) UpdatePayment(p *model.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.payments[p.ID]; !ok {
		return ErrNotFound
	}
	s.payments[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePayment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.payments[id]; !ok {
		return ErrNotFound
	}
	delete(s.payments, id)
	return nil
}
