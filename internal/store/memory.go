package store

import (
	"sync"

	"insurance/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	products    map[string]*model.Product
	customers   map[string]*model.Customer
	agents      map[string]*model.Agent
	policies    map[string]*model.Policy
	payments    map[string]*model.Payment
	claims      map[string]*model.Claim
	commissions map[string]*model.Commission
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		products:    make(map[string]*model.Product),
		customers:   make(map[string]*model.Customer),
		agents:      make(map[string]*model.Agent),
		policies:    make(map[string]*model.Policy),
		payments:    make(map[string]*model.Payment),
		claims:      make(map[string]*model.Claim),
		commissions: make(map[string]*model.Commission),
	}
}

var _ Store = (*MemoryStore)(nil)
