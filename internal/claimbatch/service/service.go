package service

import (
	"insurance/internal/claimbatch/audit"
	"insurance/internal/claimbatch/repository"
)

type Processor struct {
	Repo  *repository.Repository
	Audit *audit.Log
}

func (p *Processor) Process(items []string) error {
	p.Audit.Success()
	err := p.Repo.Store(items)
	if err != nil {
		p.Audit.Failure()
	}
	return err
}
