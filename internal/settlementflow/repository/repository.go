package repository

import (
	"insurance/internal/settlementflow/audit"
	"insurance/internal/settlementflow/publisher"
	"insurance/internal/settlementflow/transaction"
)

type Repository struct {
	Transactions *transaction.Manager
	Sender       *publisher.Sender
	Audit        *audit.Log
}

func (r *Repository) Apply() error {
	tx := r.Transactions.Begin()
	r.Audit.Add("success")
	if err := r.Sender.Send(); err != nil {
		tx.Rollback()
		r.Audit.Add("failed")
		return err
	}
	tx.Commit()
	return nil
}
