package cache

import (
	"sync"
	"time"
)

// Item represents a cached value with an expiration time.
type Item[T any] struct {
	Value      T
	ExpiresAt  time.Time
	NeverEvict bool
}

// TTLCache is a simple generic in-memory TTL cache.
type TTLCache[K comparable, V any] struct {
	mu      sync.RWMutex
	store   map[K]Item[V]
	ttl     time.Duration
	enabled bool
}

func NewTTLCache[K comparable, V any](ttl time.Duration, enabled bool) *TTLCache[K, V] {
	return &TTLCache[K, V]{
		store:   make(map[K]Item[V]),
		ttl:     ttl,
		enabled: enabled,
	}
}

func (c *TTLCache[K, V]) Get(key K) (V, bool) {
	var zero V
	if !c.enabled {
		return zero, false
	}
	c.mu.RLock()
	item, ok := c.store[key]
	c.mu.RUnlock()
	if !ok {
		return zero, false
	}
	if !item.NeverEvict && time.Now().After(item.ExpiresAt) {
		c.mu.Lock()
		delete(c.store, key)
		c.mu.Unlock()
		return zero, false
	}
	return item.Value, true
}

func (c *TTLCache[K, V]) Set(key K, value V, neverEvict bool) {
	if !c.enabled {
		return
	}
	expires := time.Now().Add(c.ttl)
	c.mu.Lock()
	c.store[key] = Item[V]{Value: value, ExpiresAt: expires, NeverEvict: neverEvict}
	c.mu.Unlock()
}

func (c *TTLCache[K, V]) Delete(key K) {
	c.mu.Lock()
	delete(c.store, key)
	c.mu.Unlock()
}

func (c *TTLCache[K, V]) Clear() {
	c.mu.Lock()
	c.store = make(map[K]Item[V])
	c.mu.Unlock()
}
