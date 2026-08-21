package handler_test

import (
	"errors"
	"insurance/internal/quotebuild/builder"
	"insurance/internal/quotebuild/cache"
	"insurance/internal/quotebuild/handler"
	"insurance/internal/quotebuild/model"
	"insurance/internal/quotebuild/recovery"
	"reflect"
	"testing"
)

func TestRecoveredQuoteBuildNeverPublishesPartialQuote(t *testing.T) {
	recoverer := recovery.Recoverer{Builder: builder.Builder{}}
	target := &model.Quote{Fields: map[string]string{"premium": "1200"}, Finalized: true}
	result, err := recoverer.Capture(target, true)
	if err == nil || result != nil {
		t.Errorf("recovery returned result=%v err=%v", result, err)
	}
	if !reflect.DeepEqual(target.Fields, map[string]string{"premium": "1200"}) {
		t.Errorf("existing quote was changed to %v", target.Fields)
	}
	c := cache.New()
	c.Put("draft_rate", &model.Quote{Fields: map[string]string{"draft_rate": "0.92"}})
	if _, ok := c.Get("draft_rate"); ok {
		t.Error("cache accepted an infinalized quote")
	}
	h := handler.Handler{Recoverer: recoverer, Cache: cache.New()}
	if err := h.Load("broken", &model.Quote{Fields: map[string]string{}}, true); err == nil {
		t.Error("handler hid build failure")
	}
	if value, ok := h.Read("broken"); ok {
		t.Errorf("later read exposed partial quote %+v", value)
	}
	finalized := &model.Quote{Fields: map[string]string{"premium": "1200"}, Finalized: true}
	if err := h.Publish("errored", finalized, errors.New("pricing source failed")); err == nil {
		t.Error("handler hid source failure")
	}
	if value, ok := h.Read("errored"); ok {
		t.Errorf("handler cached an errored result %+v", value)
	}
}
