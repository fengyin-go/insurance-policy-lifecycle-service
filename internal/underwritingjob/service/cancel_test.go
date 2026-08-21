package service_test

import (
	"context"
	"insurance/internal/underwritingjob/client"
	"insurance/internal/underwritingjob/dispatcher"
	"insurance/internal/underwritingjob/scheduler"
	"insurance/internal/underwritingjob/service"
	"insurance/internal/underwritingjob/worker"
	"testing"
	"time"
)

func TestCancelledUnderwritingStopsRetriesAndShutdown(t *testing.T) {
	gate := make(chan struct{}, 3)
	riskEngine := client.New()
	underwriting := &service.Service{Dispatcher: &dispatcher.Dispatcher{Scheduler: &scheduler.Scheduler{Worker: &worker.Worker{Client: riskEngine}, Gate: gate}}}
	ctx, cancel := context.WithCancel(context.Background())
	underwriting.Start(ctx)
	gate <- struct{}{}
	<-riskEngine.Called
	cancel()
	if underwriting.Shutdown(20*time.Millisecond) != true {
		t.Error("shutdown waited on a cancelled underwriting")
	}
	gate <- struct{}{}
	gate <- struct{}{}
	time.Sleep(10 * time.Millisecond)
	if riskEngine.Calls != 1 {
		t.Errorf("riskEngine calls grew to %d after cancellation", riskEngine.Calls)
	}
}
