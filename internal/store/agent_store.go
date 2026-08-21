package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreateAgent(a *model.Agent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.agents {
		if exist.Code == a.Code {
			return ErrConflict
		}
	}
	s.agents[a.ID] = a
	return nil
}

func (s *MemoryStore) GetAgent(id string) (*model.Agent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.agents[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) GetAgentByCode(code string) (*model.Agent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.agents {
		if a.Code == code {
			return a, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListAgents() []*model.Agent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Agent, 0, len(s.agents))
	for _, a := range s.agents {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) UpdateAgent(a *model.Agent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.agents[a.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.agents {
		if exist.ID != a.ID && exist.Code == a.Code {
			return ErrConflict
		}
	}
	s.agents[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteAgent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.agents[id]; !ok {
		return ErrNotFound
	}
	delete(s.agents, id)
	return nil
}
