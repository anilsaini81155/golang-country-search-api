package cache

import "sync"

type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
}

type InMemoryCache struct {
	store map[string]interface{}
	mu    sync.RWMutex
}

func NewInMemoryCache() Cache {
	return &InMemoryCache{
		store: make(map[string]interface{}),
	}
}

func (c *InMemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.store[key]
	return val, ok
}

func (c *InMemoryCache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = value
}
