package service_test

import (
	"insurance/internal/claimbatch/audit"
	"insurance/internal/claimbatch/repository"
	"insurance/internal/claimbatch/resource"
	"insurance/internal/claimbatch/service"
	"insurance/internal/claimbatch/tx"
	"testing"
)

func TestClaimDocumentBatchCompletesBeforeSuccess(t *testing.T) {
	transaction := &tx.Transaction{}
	log := &audit.Log{}
	p := service.Processor{Repo: &repository.Repository{Pool: resource.New(2), Tx: transaction}, Audit: log}
	err := p.Process([]string{"identity", "invoice", "report"})
	if err != nil {
		t.Fatalf("claim batch returned error: %v", err)
	}
	if p.Repo.Processed != 3 {
		t.Errorf("success response covered only %d of 3 claim documents", p.Repo.Processed)
	}
	if !transaction.Committed() || log.Status != "success" || p.Repo.Processed != 3 {
		t.Errorf("audit=%q committed=%v processed=%d", log.Status, transaction.Committed(), p.Repo.Processed)
	}
}
