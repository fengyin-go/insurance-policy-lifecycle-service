package service_test

import (
	"insurance/internal/commissionretry/cache"
	"insurance/internal/commissionretry/model"
	"insurance/internal/commissionretry/service"
	"insurance/internal/commissionretry/worker"
	"testing"
)

func TestCommissionRetryKeepsOnePayoutAndMonotonicSuccess(t *testing.T) {
	effects := service.NewEffects()
	effects.Trigger("commission-7", 1)
	effects.Trigger("commission-7", 2)
	if effects.Total() != 1 {
		t.Errorf("commission payout executed %d times", effects.Total())
	}
	job := &model.Job{ID: "commission-7", State: "failed", Version: 1}
	worker.Complete(job, 2)
	worker.LateCallback(job, 1)
	if job.State != "success" || job.Version != 2 {
		t.Errorf("late callback changed job to state=%s version=%d", job.State, job.Version)
	}
	c := cache.New()
	c.Save(model.Job{ID: job.ID, State: "success", Version: 2})
	c.Save(model.Job{ID: job.ID, State: "running", Version: 1})
	view, _ := c.Get(job.ID)
	if view.State != "success" || view.Version != 2 {
		t.Errorf("cached list regressed to state=%s version=%d", view.State, view.Version)
	}
}
