package lrucache

import (
	"fmt"
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	t.Run("positive capacity", func(t *testing.T) {
		c := New[string, int](10)
		if c.Cap() != 10 {
			t.Errorf("expected capacity 10, got %d", c.Cap())
		}
		if c.Len() != 0 {
			t.Errorf("expected length 0, got %d", c.Len())
		}
	})

	t.Run("zero capacity defaults to 1", func(t *testing.T) {
		c := New[string, int](0)
		if c.Cap() != 1 {
			t.Errorf("expected capacity 1, got %d", c.Cap())
		}
	})

	t.Run("negative capacity defaults to 1", func(t *testing.T) {
		c := New[string, int](-5)
		if c.Cap() != 1 {
			t.Errorf("expected capacity 1, got %d", c.Cap())
		}
	})
}

func TestPutAndGet(t *testing.T) {
	t.Run("put and get single item", func(t *testing.T) {
		c := New[string, int](5)
		c.Put("a", 1)
		val, ok := c.Get("a")
		if !ok {
			t.Error("expected key 'a' to exist")
		}
		if val != 1 {
			t.Errorf("expected value 1, got %d", val)
		}
	})

	t.Run("get non-existent key", func(t *testing.T) {
		c := New[string, int](5)
		val, ok := c.Get("missing")
		if ok {
			t.Error("expected key 'missing' to not exist")
		}
		if val != 0 {
			t.Errorf("expected zero value, got %d", val)
		}
	})

	t.Run("put updates existing key", func(t *testing.T) {
		c := New[string, int](5)
		c.Put("a", 1)
		c.Put("a", 2)
		val, ok := c.Get("a")
		if !ok {
			t.Error("expected key 'a' to exist")
		}
		if val != 2 {
			t.Errorf("expected updated value 2, got %d", val)
		}
		if c.Len() != 1 {
			t.Errorf("expected length 1 after update, got %d", c.Len())
		}
	})

	t.Run("put multiple items", func(t *testing.T) {
		c := New[string, int](5)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		if c.Len() != 3 {
			t.Errorf("expected length 3, got %d", c.Len())
		}
		for _, tc := range []struct {
			key string
			val int
		}{{"a", 1}, {"b", 2}, {"c", 3}} {
			v, ok := c.Get(tc.key)
			if !ok || v != tc.val {
				t.Errorf("Get(%q) = (%d, %v), want (%d, true)", tc.key, v, ok, tc.val)
			}
		}
	})
}

func TestEviction(t *testing.T) {
	t.Run("evicts LRU item when at capacity", func(t *testing.T) {
		c := New[string, int](3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Put("d", 4) // should evict "a"

		if _, ok := c.Get("a"); ok {
			t.Error("expected key 'a' to be evicted")
		}
		if c.Len() != 3 {
			t.Errorf("expected length 3, got %d", c.Len())
		}
		for _, key := range []string{"b", "c", "d"} {
			if _, ok := c.Get(key); !ok {
				t.Errorf("expected key %q to exist", key)
			}
		}
	})

	t.Run("Get refreshes item so it is not evicted", func(t *testing.T) {
		c := New[string, int](3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)

		c.Get("a") // refresh "a", now "b" is LRU

		c.Put("d", 4) // should evict "b"

		if _, ok := c.Get("b"); ok {
			t.Error("expected key 'b' to be evicted (was LRU)")
		}
		if _, ok := c.Get("a"); !ok {
			t.Error("expected key 'a' to survive (was refreshed by Get)")
		}
	})

	t.Run("Put update refreshes item so it is not evicted", func(t *testing.T) {
		c := New[string, int](3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)

		c.Put("a", 10) // refresh "a", now "b" is LRU

		c.Put("d", 4) // should evict "b"

		if _, ok := c.Get("b"); ok {
			t.Error("expected key 'b' to be evicted (was LRU)")
		}
		val, ok := c.Get("a")
		if !ok {
			t.Error("expected key 'a' to survive (was refreshed by Put)")
		}
		if val != 10 {
			t.Errorf("expected updated value 10, got %d", val)
		}
	})

	t.Run("capacity 1 always has only most recent item", func(t *testing.T) {
		c := New[string, int](1)
		c.Put("a", 1)
		c.Put("b", 2) // evicts "a"

		if _, ok := c.Get("a"); ok {
			t.Error("expected 'a' to be evicted")
		}
		val, ok := c.Get("b")
		if !ok || val != 2 {
			t.Errorf("expected ('b', 2), got (%d, %v)", val, ok)
		}
	})

	t.Run("sequential evictions", func(t *testing.T) {
		c := New[string, int](2)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3) // evicts "a"
		c.Put("d", 4) // evicts "b"

		if _, ok := c.Get("a"); ok {
			t.Error("'a' should be evicted")
		}
		if _, ok := c.Get("b"); ok {
			t.Error("'b' should be evicted")
		}
		if _, ok := c.Get("c"); !ok {
			t.Error("'c' should exist")
		}
		if _, ok := c.Get("d"); !ok {
			t.Error("'d' should exist")
		}
	})
}

func TestPeek(t *testing.T) {
	t.Run("peek returns value without refreshing", func(t *testing.T) {
		c := New[string, int](3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)

		val, ok := c.Peek("a")
		if !ok || val != 1 {
			t.Errorf("Peek('a') = (%d, %v), want (1, true)", val, ok)
		}

		// "a" should still be LRU since Peek doesn't refresh
		c.Put("d", 4) // should evict "a", NOT "b"

		if _, ok := c.Get("a"); ok {
			t.Error("expected 'a' to be evicted (Peek should not refresh)")
		}
		if _, ok := c.Get("b"); !ok {
			t.Error("expected 'b' to survive (Peek on 'a' should not have changed LRU order)")
		}
	})

	t.Run("peek non-existent key", func(t *testing.T) {
		c := New[string, int](5)
		val, ok := c.Peek("missing")
		if ok {
			t.Error("expected Peek to return false for non-existent key")
		}
		if val != 0 {
			t.Errorf("expected zero value, got %d", val)
		}
	})
}

func TestContains(t *testing.T) {
	t.Run("contains existing key", func(t *testing.T) {
		c := New[string, int](5)
		c.Put("a", 1)
		if !c.Contains("a") {
			t.Error("expected Contains('a') to be true")
		}
	})

	t.Run("contains non-existent key", func(t *testing.T) {
		c := New[string, int](5)
		if c.Contains("missing") {
			t.Error("expected Contains('missing') to be false")
		}
	})

	t.Run("contains does not refresh item", func(t *testing.T) {
		c := New[string, int](3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)

		c.Contains("a") // should NOT refresh "a"

		c.Put("d", 4) // should evict "a"

		if c.Contains("a") {
			t.Error("expected 'a' evicted (Contains should not refresh)")
		}
		if !c.Contains("b") {
			t.Error("expected 'b' to survive")
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("delete existing key", func(t *testing.T) {
		c := New[string, int](5)
		c.Put("a", 1)
		ok := c.Delete("a")
		if !ok {
			t.Error("expected Delete to return true for existing key")
		}
		if _, exists := c.Get("a"); exists {
			t.Error("expected key 'a' to be gone after Delete")
		}
		if c.Len() != 0 {
			t.Errorf("expected length 0, got %d", c.Len())
		}
	})

	t.Run("delete non-existent key", func(t *testing.T) {
		c := New[string, int](5)
		ok := c.Delete("missing")
		if ok {
			t.Error("expected Delete to return false for non-existent key")
		}
	})

	t.Run("delete frees up capacity", func(t *testing.T) {
		c := New[string, int](2)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Delete("a")
		c.Put("c", 3) // should NOT evict "b" since we deleted "a"

		if _, ok := c.Get("b"); !ok {
			t.Error("expected 'b' to still exist after deleting 'a' freed capacity")
		}
		if _, ok := c.Get("c"); !ok {
			t.Error("expected 'c' to exist")
		}
	})
}

func TestClear(t *testing.T) {
	c := New[string, int](5)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)

	c.Clear()

	if c.Len() != 0 {
		t.Errorf("expected length 0 after Clear, got %d", c.Len())
	}
	if c.Cap() != 5 {
		t.Errorf("expected capacity 5 preserved after Clear, got %d", c.Cap())
	}
	for _, key := range []string{"a", "b", "c"} {
		if _, ok := c.Get(key); ok {
			t.Errorf("expected key %q to be gone after Clear", key)
		}
	}
}

func TestClearThenReuse(t *testing.T) {
	c := New[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Clear()

	c.Put("x", 10)
	c.Put("y", 20)
	c.Put("z", 30)

	if c.Len() != 3 {
		t.Errorf("expected length 3, got %d", c.Len())
	}

	c.Put("w", 40) // should evict "x"
	if _, ok := c.Get("x"); ok {
		t.Error("expected 'x' evicted after reaching capacity post-Clear")
	}
	if c.Len() != 3 {
		t.Errorf("expected length 3, got %d", c.Len())
	}
}

func TestKeys(t *testing.T) {
	t.Run("keys in MRU order", func(t *testing.T) {
		c := New[string, int](5)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)

		keys := c.Keys()
		expected := []string{"c", "b", "a"} // most recent first
		if len(keys) != len(expected) {
			t.Fatalf("expected %d keys, got %d", len(expected), len(keys))
		}
		for i, k := range expected {
			if keys[i] != k {
				t.Errorf("keys[%d] = %q, want %q", i, keys[i], k)
			}
		}
	})

	t.Run("keys order after Get refresh", func(t *testing.T) {
		c := New[string, int](5)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Get("a") // move "a" to front

		keys := c.Keys()
		expected := []string{"a", "c", "b"} // "a" refreshed to front
		if len(keys) != len(expected) {
			t.Fatalf("expected %d keys, got %d", len(expected), len(keys))
		}
		for i, k := range expected {
			if keys[i] != k {
				t.Errorf("keys[%d] = %q, want %q", i, keys[i], k)
			}
		}
	})

	t.Run("empty cache returns empty keys", func(t *testing.T) {
		c := New[string, int](5)
		keys := c.Keys()
		if len(keys) != 0 {
			t.Errorf("expected 0 keys, got %d", len(keys))
		}
	})
}

func TestLen(t *testing.T) {
	c := New[string, int](5)
	if c.Len() != 0 {
		t.Errorf("new cache Len() = %d, want 0", c.Len())
	}
	c.Put("a", 1)
	if c.Len() != 1 {
		t.Errorf("Len() = %d, want 1", c.Len())
	}
	c.Put("b", 2)
	if c.Len() != 2 {
		t.Errorf("Len() = %d, want 2", c.Len())
	}
	c.Delete("a")
	if c.Len() != 1 {
		t.Errorf("Len() = %d after delete, want 1", c.Len())
	}
}

func TestConcurrency(t *testing.T) {
	c := New[int, int](100)
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		base := i
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Put(base*100+j, j)
			}
		}()
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		base := i
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Get(base*100 + j)
			}
		}()
	}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		base := i
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Delete(base*100 + j)
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			c.Len()
			c.Cap()
			c.Keys()
			c.Contains(i)
			c.Peek(i)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			c.Clear()
		}
	}()

	wg.Wait()
}

func TestIntKeys(t *testing.T) {
	c := New[int, string](3)
	c.Put(1, "one")
	c.Put(2, "two")
	c.Put(3, "three")

	val, ok := c.Get(2)
	if !ok || val != "two" {
		t.Errorf("Get(2) = (%q, %v), want (\"two\", true)", val, ok)
	}

	c.Put(4, "four") // evicts 1
	if _, ok := c.Get(1); ok {
		t.Error("expected key 1 to be evicted")
	}
}

func TestStructValues(t *testing.T) {
	type User struct {
		Name string
		Age  int
	}
	c := New[string, User](2)
	c.Put("alice", User{"Alice", 30})
	c.Put("bob", User{"Bob", 25})

	val, ok := c.Get("alice")
	if !ok || val.Name != "Alice" || val.Age != 30 {
		t.Errorf("unexpected value for 'alice': %+v", val)
	}
}

func TestMapAndListConsistency(t *testing.T) {
	c := New[string, int](3)

	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)

	if c.Len() != len(c.cache) {
		t.Errorf("list length %d != map length %d", c.Len(), len(c.cache))
	}

	c.Put("d", 4) // evict "a"

	if c.Len() != len(c.cache) {
		t.Errorf("after eviction: list length %d != map length %d", c.Len(), len(c.cache))
	}

	c.Delete("b")

	if c.list.Len() != len(c.cache) {
		t.Errorf("after delete: list length %d != map length %d", c.list.Len(), len(c.cache))
	}

	c.Clear()
	if c.list.Len() != 0 || len(c.cache) != 0 {
		t.Errorf("after clear: list length %d, map length %d", c.list.Len(), len(c.cache))
	}
}

func TestEvictionOrder(t *testing.T) {
	c := New[string, int](5)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	c.Put("d", 4)
	c.Put("e", 5)

	// Access in specific order to rearrange: get c, get a
	c.Get("c")
	c.Get("a")
	// Order should now be: a, c, e, d, b (front to back)

	c.Put("f", 6) // evicts "b"
	if _, ok := c.Get("b"); ok {
		t.Error("expected 'b' to be evicted first")
	}

	c.Put("g", 7) // evicts "d"
	if _, ok := c.Get("d"); ok {
		t.Error("expected 'd' to be evicted second")
	}

	c.Put("h", 8) // evicts "e"
	if _, ok := c.Get("e"); ok {
		t.Error("expected 'e' to be evicted third")
	}

	if _, ok := c.Get("a"); !ok {
		t.Error("expected 'a' to still exist")
	}
	if _, ok := c.Get("c"); !ok {
		t.Error("expected 'c' to still exist")
	}
}

func TestRaceDetector(t *testing.T) {
	c := New[string, int](10)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(7)
		key := fmt.Sprintf("key-%d", i%10)
		val := i
		go func() {
			defer wg.Done()
			c.Put(key, val)
		}()
		go func() {
			defer wg.Done()
			c.Get(key)
		}()
		go func() {
			defer wg.Done()
			c.Peek(key)
		}()
		go func() {
			defer wg.Done()
			c.Contains(key)
		}()
		go func() {
			defer wg.Done()
			c.Keys()
		}()
		go func() {
			defer wg.Done()
			c.Len()
		}()
		go func() {
			defer wg.Done()
			c.Cap()
		}()
	}
	wg.Wait()
}
