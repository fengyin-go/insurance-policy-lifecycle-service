package service

import (
	"insurance/internal/customerscope/audit"
	"insurance/internal/customerscope/pool"
)

type Lifecycle struct {
	Pool   *pool.Pool
	Logger *audit.Logger
}

func (l *Lifecycle) End(s *pool.Scope) { l.Logger.Defer(s); l.Pool.Release(s) }
