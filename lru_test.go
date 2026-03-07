package lrucache

import (
	"strconv"
	"sync"
	"testing"
)

func TestEvictionAndRecencyOrder(t *testing.T) {
	c := New[string, int](2)

	c.Put("a", 1)
	c.Put("b", 2)

	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%v, %v), want (1, true)", v, ok)
	}

	// "a" was recently accessed, so inserting "c" should evict "b".
	c.Put("c", 3)

	if _, ok := c.Get("b"); ok {
		t.Fatalf("expected b to be evicted")
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Fatalf("Get(c) = (%v, %v), want (3, true)", v, ok)
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%v, %v), want (1, true)", v, ok)
	}
}

func TestDeleteClearAndKeys(t *testing.T) {
	c := New[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)

	keys := c.Keys()
	if len(keys) != 3 || keys[0] != "c" || keys[1] != "b" || keys[2] != "a" {
		t.Fatalf("unexpected keys order: %v", keys)
	}

	if ok := c.Delete("b"); !ok {
		t.Fatalf("Delete(b) = false, want true")
	}
	if ok := c.Delete("b"); ok {
		t.Fatalf("Delete(b) second call = true, want false")
	}
	if got := c.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}

	c.Clear()
	if got := c.Len(); got != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", got)
	}
	if got := c.Keys(); len(got) != 0 {
		t.Fatalf("Keys() after Clear = %v, want []", got)
	}
}

func TestInvalidCapacityFallsBackToOne(t *testing.T) {
	c := New[int, string](0)
	if got := c.Cap(); got != 1 {
		t.Fatalf("Cap() = %d, want 1", got)
	}

	c.Put(1, "a")
	c.Put(2, "b")

	if got := c.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
	if _, ok := c.Get(1); ok {
		t.Fatalf("expected key 1 to be evicted")
	}
	if v, ok := c.Get(2); !ok || v != "b" {
		t.Fatalf("Get(2) = (%q, %v), want (\"b\", true)", v, ok)
	}
}

func TestZeroValueCacheIsUsable(t *testing.T) {
	var c LRUCache[string, int]

	c.Put("x", 10)
	if v, ok := c.Get("x"); !ok || v != 10 {
		t.Fatalf("Get(x) = (%v, %v), want (10, true)", v, ok)
	}
	if got := c.Cap(); got != 1 {
		t.Fatalf("Cap() = %d, want 1 for zero-value cache", got)
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := New[string, int](64)
	const workers = 8
	const opsPerWorker = 400

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < opsPerWorker; i++ {
				key := "k" + strconv.Itoa((id*opsPerWorker+i)%100)
				c.Put(key, i)
				c.Get(key)
				if i%17 == 0 {
					c.Delete(key)
				}
			}
		}(w)
	}
	wg.Wait()

	if got := c.Len(); got > c.Cap() {
		t.Fatalf("Len() = %d exceeds Cap() = %d", got, c.Cap())
	}
}
