package service_test

import (
	"insurance/internal/premiumimport/cache"
	"insurance/internal/premiumimport/exporter"
	"insurance/internal/premiumimport/parser"
	"insurance/internal/premiumimport/service"
	"testing"
)

func TestQueuedPremiumImportOwnsPayload(t *testing.T) {
	c := cache.New()
	e := exporter.New()
	i := service.Importer{Parser: &parser.Parser{}, Cache: c, Exporter: e}
	i.Submit("policy-a", "12000")
	i.Submit("policy-b", "09000")
	if got := string(c.Get("policy-a")); got != "12000" {
		t.Errorf("first premium import became %q", got)
	}
	if got := string(e.Flush("policy-a")); got != "12000" {
		t.Errorf("exported first premium import became %q", got)
	}
}
