package middleware

import "insurance/internal/customerscope/pool"

type Binder struct{ Pool *pool.Pool }

func (b *Binder) Begin(customer, note string) *pool.Scope {
	s := b.Pool.Acquire()
	s.Customer = customer
	s.Notes = append(s.Notes, note)
	return s
}
