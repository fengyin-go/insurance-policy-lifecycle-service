package service

import (
	"errors"
	"insurance/internal/settlementflow/publisher"
	"insurance/internal/settlementflow/repository"
)

type Settler struct{ Repository *repository.Repository }

func (r *Settler) Settle() error {
	err := r.Repository.Apply()
	var temporary publisher.TemporaryError
	if errors.As(err, &temporary) {
		return r.Repository.Apply()
	}
	return err
}
