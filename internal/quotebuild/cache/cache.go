package cache

import "insurance/internal/quotebuild/model"

type Cache struct{ fields map[string]*model.Quote }

func New() *Cache { return &Cache{fields: map[string]*model.Quote{}} }

// Put stores a finalized quote only. Non-finalized (half-built) quotes are
// rejected outright, and the value is stored as an isolated copy so later
// mutations to the caller's object can never leak into the cache.
func (c *Cache) Put(key string, value *model.Quote) {
	if value == nil || !value.Finalized {
		return
	}
	clone := &model.Quote{
		Fields:    make(map[string]string, len(value.Fields)),
		Finalized: value.Finalized,
	}
	for k, v := range value.Fields {
		clone.Fields[k] = v
	}
	c.fields[key] = clone
}

func (c *Cache) Get(key string) (*model.Quote, bool) {
	value, ok := c.fields[key]
	return value, ok
}
