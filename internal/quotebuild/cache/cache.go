package cache

import "insurance/internal/quotebuild/model"

type Cache struct{ fields map[string]*model.Quote }

func New() *Cache                                    { return &Cache{fields: map[string]*model.Quote{}} }
func (c *Cache) Put(key string, value *model.Quote)  { c.fields[key] = value }
func (c *Cache) Get(key string) (*model.Quote, bool) { value, ok := c.fields[key]; return value, ok }
