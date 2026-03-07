package lrucache

import (
	"container/list"
	"sync"
)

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

func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initIfNeededLocked()

	if elem, ok := c.cache[key]; ok {
		c.list.MoveToFront(elem)
		return elem.Value.(*entry[K, V]).value, true
	}
	var zero V
	return zero, false
}

func (c *LRUCache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initIfNeededLocked()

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

func (c *LRUCache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initIfNeededLocked()

	if elem, ok := c.cache[key]; ok {
		c.removeElement(elem)
		return true
	}
	return false
}

func (c *LRUCache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.list == nil {
		return 0
	}
	return c.list.Len()
}

func (c *LRUCache[K, V]) Cap() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.capacity <= 0 {
		return 1
	}
	return c.capacity
}

func (c *LRUCache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initIfNeededLocked()
	c.cache = make(map[K]*list.Element)
	c.list.Init()
}

func (c *LRUCache[K, V]) Keys() []K {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.list == nil {
		return []K{}
	}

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

func (c *LRUCache[K, V]) initIfNeededLocked() {
	if c.capacity <= 0 {
		c.capacity = 1
	}
	if c.cache == nil {
		c.cache = make(map[K]*list.Element)
	}
	if c.list == nil {
		c.list = list.New()
	}
}
