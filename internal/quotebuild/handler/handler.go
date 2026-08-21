package handler

import (
	"insurance/internal/quotebuild/cache"
	"insurance/internal/quotebuild/model"
	"insurance/internal/quotebuild/recovery"
)

type Handler struct {
	Recoverer recovery.Recoverer
	Cache     *cache.Cache
}

func (h Handler) Load(key string, target *model.Quote, fail bool) error {
	result, err := h.Recoverer.Capture(target, fail)
	return h.Publish(key, result, err)
}
func (h Handler) Publish(key string, result *model.Quote, err error) error {
	h.Cache.Put(key, result)
	return err
}
func (h Handler) Read(key string) (*model.Quote, bool) { return h.Cache.Get(key) }
