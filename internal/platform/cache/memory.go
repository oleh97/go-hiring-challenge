package cache

import (
	"context"
	"sync"
	"time"
)

type item struct {
	val      []byte
	expireAt time.Time
}

type MemoryCache struct {
	mu   sync.RWMutex
	data map[string]item
}

func NewMemory() *MemoryCache { return &MemoryCache{data: make(map[string]item)} }

func (c *MemoryCache) Get(ctx context.Context, key string) ([]byte, bool) {
	c.mu.RLock()
	it, ok := c.data[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if !it.expireAt.IsZero() && time.Now().After(it.expireAt) {
		c.mu.Lock()
		delete(c.data, key)
		c.mu.Unlock()
		return nil, false
	}
	return it.val, true
}

func (c *MemoryCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) {
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	c.mu.Lock()
	c.data[key] = item{val: value, expireAt: exp}
	c.mu.Unlock()
}

func (c *MemoryCache) Delete(ctx context.Context, key string) {
	c.mu.Lock()
	delete(c.data, key)
	c.mu.Unlock()
}
