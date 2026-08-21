package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

func (s *Service) CreateCustomer(input model.Customer) (*model.Customer, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	c := &model.Customer{
		ID:         idgen.Hex(),
		Name:       input.Name,
		IDCard:     input.IDCard,
		Phone:      input.Phone,
		Email:      input.Email,
		Gender:     input.Gender,
		BirthDate:  input.BirthDate,
		Address:    input.Address,
		Occupation: input.Occupation,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.store.CreateCustomer(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCustomer(id string) (*model.Customer, error) {
	return s.store.GetCustomer(id)
}

func (s *Service) ListCustomers(filter model.CustomerFilter, page, size int) ([]*model.Customer, int, error) {
	all := s.store.ListCustomers()
	matched := make([]*model.Customer, 0, len(all))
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
		return []*model.Customer{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCustomer(id string, input model.Customer) (*model.Customer, error) {
	c, err := s.store.GetCustomer(id)
	if err != nil {
		return nil, err
	}
	c.Name = input.Name
	c.IDCard = input.IDCard
	c.Phone = input.Phone
	c.Email = input.Email
	c.Gender = input.Gender
	c.BirthDate = input.BirthDate
	c.Address = input.Address
	c.Occupation = input.Occupation
	c.UpdatedAt = time.Now()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCustomer(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCustomer(id string) error {
	return s.store.DeleteCustomer(id)
}
