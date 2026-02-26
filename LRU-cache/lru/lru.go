package lru

import (
	"container/list"
	"sync"
)

// Cache is an LRU (least-recently-used) cache with O(1) Get/Put.
//
// It is safe for concurrent use.
type Cache[K comparable, V any] struct {
	mu       sync.RWMutex
	capacity int
	ll       *list.List
	items    map[K]*list.Element
}

type entry[K comparable, V any] struct {
	key   K
	value V
}

// New creates an LRU cache with the given capacity.
// Capacity must be >= 0. Capacity 0 means the cache never stores anything.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	if capacity < 0 {
		panic("lru: capacity must be >= 0")
	}
	return &Cache[K, V]{
		capacity: capacity,
		ll:       list.New(),
		items:    make(map[K]*list.Element, capacity),
	}
}

// Cap returns the cache capacity.
func (c *Cache[K, V]) Cap() int {
	c.mu.RLock()

	defer c.mu.RUnlock()
	return c.capacity
}

// Len returns the number of items currently in the cache.
func (c *Cache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ll.Len()
}

// Get looks up a key, marks it as most-recently-used, and returns the value.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ele, ok := c.items[key]; ok {
		c.ll.MoveToFront(ele)
		return ele.Value.(entry[K, V]).value, true
	}
	var zero V
	return zero, false
}

// Peek looks up a key without updating its recency.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if ele, ok := c.items[key]; ok {
		return ele.Value.(entry[K, V]).value, true
	}
	var zero V
	return zero, false
}

// Contains returns whether key is present. It does not update recency.
func (c *Cache[K, V]) Contains(key K) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.items[key]
	return ok
}

// Put inserts or updates a key. The key becomes most-recently-used.
//
// If an eviction occurs, it returns (true, evictedKey, evictedValue).
func (c *Cache[K, V]) Put(key K, value V) (evicted bool, evictedKey K, evictedValue V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Update existing.
	if ele, ok := c.items[key]; ok {
		ele.Value = entry[K, V]{key: key, value: value}
		c.ll.MoveToFront(ele)
		return false, evictedKey, evictedValue
	}

	// Capacity 0: never store.
	if c.capacity == 0 {
		return true, key, value
	}

	// Insert new.
	ele := c.ll.PushFront(entry[K, V]{key: key, value: value})
	c.items[key] = ele

	// Evict if needed.
	if c.ll.Len() > c.capacity {
		back := c.ll.Back()
		if back != nil {
			ent := back.Value.(entry[K, V])
			delete(c.items, ent.key)
			c.ll.Remove(back)
			return true, ent.key, ent.value
		}
	}

	return false, evictedKey, evictedValue
}

// Remove deletes a key if present and returns its value.
func (c *Cache[K, V]) Remove(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ele, ok := c.items[key]; ok {

		ent := ele.Value.(entry[K, V])
		delete(c.items, key)
		c.ll.Remove(ele)
		return ent.value, true
	}
	var zero V
	return zero, false
}

// Purge clears the cache.
func (c *Cache[K, V]) Purge() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ll.Init()
	clear(c.items)
}
