package lru

import (
	"sync"
	"testing"
)

func TestLRUBasicPutGet(t *testing.T) {
	c := New[string, int](2)

	if _, ok := c.Get("a"); ok {
		t.Fatalf("expected miss")
	}

	if evicted, _, _ := c.Put("a", 1); evicted {
		t.Fatalf("did not expect eviction")
	}
	if evicted, _, _ := c.Put("b", 2); evicted {
		t.Fatalf("did not expect eviction")
	}

	if got, ok := c.Get("a"); !ok || got != 1 {
		t.Fatalf("Get(a) = (%v,%v), want (1,true)", got, ok)
	}
	if got, ok := c.Get("b"); !ok || got != 2 {
		t.Fatalf("Get(b) = (%v,%v), want (2,true)", got, ok)
	}

	if c.Len() != 2 {
		t.Fatalf("Len=%d, want 2", c.Len())
	}
}

func TestLRUEvictionOrder(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)

	// Touch a, so b is LRU.
	if got, ok := c.Get("a"); !ok || got != 1 {
		t.Fatalf("Get(a) = (%v,%v), want (1,true)", got, ok)
	}

	evicted, k, v := c.Put("c", 3)
	if !evicted || k != "b" || v != 2 {
		t.Fatalf("evicted=(%v,%v,%v), want (true,b,2)", evicted, k, v)
	}

	if _, ok := c.Get("b"); ok {
		t.Fatalf("expected b to be evicted")
	}
	if got, ok := c.Get("a"); !ok || got != 1 {
		t.Fatalf("expected a present")
	}
	if got, ok := c.Get("c"); !ok || got != 3 {
		t.Fatalf("expected c present")
	}
}

func TestLRUUpdateMovesToFront(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)

	// Update a; should become MRU, so b should be evicted next.
	c.Put("a", 10)

	evicted, k, v := c.Put("c", 3)
	if !evicted || k != "b" || v != 2 {
		t.Fatalf("evicted=(%v,%v,%v), want (true,b,2)", evicted, k, v)
	}
	if got, ok := c.Get("a"); !ok || got != 10 {
		t.Fatalf("Get(a) = (%v,%v), want (10,true)", got, ok)
	}
}

func TestLRUPeekDoesNotAffectRecency(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)

	// Peek a; b should still be MRU? Actually insertion order makes b MRU, a LRU.
	// Peek should not change that, so inserting c should evict a.
	if got, ok := c.Peek("a"); !ok || got != 1 {
		t.Fatalf("Peek(a) = (%v,%v), want (1,true)", got, ok)
	}

	evicted, k, v := c.Put("c", 3)
	if !evicted || k != "a" || v != 1 {
		t.Fatalf("evicted=(%v,%v,%v), want (true,a,1)", evicted, k, v)
	}
}

func TestLRURemoveAndPurge(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)

	if got, ok := c.Remove("a"); !ok || got != 1 {
		t.Fatalf("Remove(a)=(%v,%v), want (1,true)", got, ok)
	}
	if c.Contains("a") {
		t.Fatalf("expected a to be removed")
	}

	c.Purge()
	if c.Len() != 0 {
		t.Fatalf("Len=%d, want 0 after purge", c.Len())
	}
	if c.Contains("b") {
		t.Fatalf("expected b to be removed after purge")
	}
}

func TestLRUCapacityZeroStoresNothing(t *testing.T) {
	c := New[string, int](0)
	evicted, k, v := c.Put("a", 1)
	if !evicted || k != "a" || v != 1 {
		t.Fatalf("Put on cap=0: evicted=(%v,%v,%v), want (true,a,1)", evicted, k, v)
	}
	if c.Len() != 0 {
		t.Fatalf("Len=%d, want 0", c.Len())
	}
	if _, ok := c.Get("a"); ok {
		t.Fatalf("expected miss")
	}
}

func TestLRUConcurrentAccess(t *testing.T) {
	c := New[int, int](64)

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for i := 0; i < 5000; i++ {
				k := base*100000 + i%128
				c.Put(k, i)
				c.Get(k)
				if i%50 == 0 {
					c.Peek(k)
				}
			}
		}(g)
	}
	wg.Wait()
}
