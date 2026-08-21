package service_test

import (
	"insurance/internal/settlementflow/audit"
	"insurance/internal/settlementflow/publisher"
	"insurance/internal/settlementflow/repository"
	"insurance/internal/settlementflow/service"
	"insurance/internal/settlementflow/transaction"
	"reflect"
	"testing"
)

func TestSettlementRetrySendsOneReceipt(t *testing.T) {
	m := &transaction.Manager{}
	p := &publisher.Sender{}
	a := &audit.Log{}
	r := service.Settler{Repository: &repository.Repository{Transactions: m, Sender: p, Audit: a}}
	if err := r.Settle(); err != nil {
		t.Fatalf("settlement failed: %v", err)
	}
	if m.Commits != 1 || p.Receipts != 1 {
		t.Errorf("commits=%d success events=%d", m.Commits, p.Receipts)
	}
	if !reflect.DeepEqual(a.Entries, []string{"success"}) {
		t.Errorf("audit entries=%v", a.Entries)
	}
}
