package audit

import "insurance/internal/customerscope/pool"

type Entry struct {
	Customer string
	Notes    []string
}
type Logger struct{ pending *pool.Scope }

func (l *Logger) Defer(s *pool.Scope) { l.pending = s }
func (l *Logger) Flush() Entry        { return Entry{Customer: l.pending.Customer, Notes: l.pending.Notes} }
