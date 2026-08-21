package service_test

import (
	"insurance/internal/customerscope/audit"
	"insurance/internal/customerscope/middleware"
	"insurance/internal/customerscope/pool"
	"insurance/internal/customerscope/service"
	"reflect"
	"testing"
)

func TestReusedCustomerScopeStaysIsolated(t *testing.T) {
	p := &pool.Pool{}
	log := &audit.Logger{}
	binder := middleware.Binder{Pool: p}
	life := service.Lifecycle{Pool: p, Logger: log}
	a := binder.Begin("customer-a", "medical-a")
	life.End(a)
	b := binder.Begin("customer-b", "medical-b")
	if !reflect.DeepEqual(b.Notes, []string{"medical-b"}) {
		t.Errorf("customer-b inherited notes %v", b.Notes)
	}
	entry := log.Flush()
	if entry.Customer != "customer-a" || !reflect.DeepEqual(entry.Notes, []string{"medical-a"}) {
		t.Errorf("customer-a delayed audit became customer=%q notes=%v", entry.Customer, entry.Notes)
	}
}
