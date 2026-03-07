// Package lrucache provides a generic, thread-safe LRU (Least Recently Used) cache.
//
// The cache uses a hash map combined with a doubly linked list to achieve O(1)
// time complexity for Get, Put, and Delete operations. Eviction of the least
// recently used entry happens automatically when the cache reaches capacity.
package lrucache

import (
	"container/list"
	"sync"
)

// LRUCache is a thread-safe cache that evicts the least recently used entry
// when the capacity is reached. K must be comparable (usable as a map key),
// and V can be any type.
type LRUCache[K comparable, V any] struct {
	capacity int
	cache    map[K]*list.Element
	list     *list.List
	mu       sync.RWMutex
}

type entry[K comparable, V any] struct {
	key   K
	value V
}

// New creates a new LRU cache with the given capacity.
// If capacity is less than or equal to zero, it defaults to 1.
func New[K comparable, V any](capacity int) *LRUCache[K, V] {
	if capacity <= 0 {
		capacity = 1
	}
	return &LRUCache[K, V]{
		capacity: capacity,
		cache:    make(map[K]*list.Element),
		list:     list.New(),
	}
}

// Get retrieves the value associated with the key and marks it as recently used.
// It returns the value and true if the key exists, or the zero value and false otherwise.
func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.cache[key]; ok {
		c.list.MoveToFront(elem)
		return elem.Value.(*entry[K, V]).value, true
	}
	var zero V
	return zero, false
}

// Peek retrieves the value associated with the key without marking it as
// recently used. It returns the value and true if the key exists, or the
// zero value and false otherwise.
func (c *LRUCache[K, V]) Peek(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if elem, ok := c.cache[key]; ok {
		return elem.Value.(*entry[K, V]).value, true
	}
	var zero V
	return zero, false
}

// Contains reports whether the key exists in the cache without marking it as
// recently used.
func (c *LRUCache[K, V]) Contains(key K) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	_, ok := c.cache[key]
	return ok
}

// Put adds or updates an entry in the cache. If the key already exists, its
// value is updated and it is marked as recently used. If the cache is at
// capacity and a new key is inserted, the least recently used entry is evicted.
func (c *LRUCache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.cache[key]; ok {
		c.list.MoveToFront(elem)
		elem.Value.(*entry[K, V]).value = value
		return
	}

	if c.list.Len() >= c.capacity {
		c.evict()
	}

	elem := c.list.PushFront(&entry[K, V]{key, value})
	c.cache[key] = elem
}

// Delete removes the entry with the given key from the cache.
// It returns true if the key was present, false otherwise.
func (c *LRUCache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.cache[key]; ok {
		c.removeElement(elem)
		return true
	}
	return false
}

// Len returns the number of entries currently in the cache.
func (c *LRUCache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.list.Len()
}

// Cap returns the maximum number of entries the cache can hold.
func (c *LRUCache[K, V]) Cap() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.capacity
}

// Clear removes all entries from the cache. The capacity is unchanged.
func (c *LRUCache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[K]*list.Element)
	c.list.Init()
}

// Keys returns all keys in the cache ordered from most recently used to least
// recently used.
func (c *LRUCache[K, V]) Keys() []K {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys := make([]K, 0, c.list.Len())
	for elem := c.list.Front(); elem != nil; elem = elem.Next() {
		keys = append(keys, elem.Value.(*entry[K, V]).key)
	}
	return keys
}

func (c *LRUCache[K, V]) evict() {
	elem := c.list.Back()
	if elem != nil {
		c.removeElement(elem)
	}
}

func (c *LRUCache[K, V]) removeElement(elem *list.Element) {
	c.list.Remove(elem)
	e := elem.Value.(*entry[K, V])
	delete(c.cache, e.key)
}
