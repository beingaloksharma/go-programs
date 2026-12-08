package lrucache

import (
	"errors"
	"slices"
	"strconv"
	"sync"
	"testing"
)

func TestNewInvalidCapacity(t *testing.T) {
	for _, capVal := range []int{0, -1, -100} {
		cache, err := New(capVal)
		if !errors.Is(err, ErrInvalidCapacity) {
			t.Fatalf("New(%d) error = %v, want %v", capVal, err, ErrInvalidCapacity)
		}
		if cache != nil {
			t.Fatalf("New(%d) cache = %v, want nil", capVal, cache)
		}
	}
}

func TestPutGetAndEviction(t *testing.T) {
	cache, err := New(2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cache.Capacity() != 2 {
		t.Fatalf("Capacity() = %d, want 2", cache.Capacity())
	}

	cache.Put("a", 1)
	cache.Put("b", 2)

	if got, ok := cache.Get("a"); !ok || got != 1 {
		t.Fatalf("Get(\"a\") = (%v, %v), want (1, true)", got, ok)
	}

	// "b" is now least recently used and should be evicted on inserting "c".
	cache.Put("c", 3)

	if _, ok := cache.Get("b"); ok {
		t.Fatal("expected key \"b\" to be evicted")
	}

	wantOrder := []string{"c", "a"}
	if gotOrder := cache.Keys(); !slices.Equal(gotOrder, wantOrder) {
		t.Fatalf("Keys() = %v, want %v", gotOrder, wantOrder)
	}
}

func TestUpdateExistingKeyPromotesToFront(t *testing.T) {
	cache, err := New(2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cache.Put("k1", "v1")
	cache.Put("k2", "v2")
	cache.Put("k1", "v1-updated")
	cache.Put("k3", "v3") // Should evict "k2", not "k1".

	if val, ok := cache.Get("k1"); !ok || val != "v1-updated" {
		t.Fatalf("Get(\"k1\") = (%v, %v), want (\"v1-updated\", true)", val, ok)
	}
	if _, ok := cache.Get("k2"); ok {
		t.Fatal("expected key \"k2\" to be evicted")
	}
}

func TestPeekDoesNotChangeOrder(t *testing.T) {
	cache, err := New(2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cache.Put("1", "one")
	cache.Put("2", "two")

	if val, ok := cache.Peek("1"); !ok || val != "one" {
		t.Fatalf("Peek(\"1\") = (%v, %v), want (\"one\", true)", val, ok)
	}

	// Key "1" should still be least recently used after Peek.
	cache.Put("3", "three")
	if _, ok := cache.Get("1"); ok {
		t.Fatal("expected key \"1\" to be evicted because Peek must not update recency")
	}
}

func TestDeleteAndClear(t *testing.T) {
	cache, err := New(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cache.Put("x", 10)
	cache.Put("y", 20)

	if !cache.Delete("x") {
		t.Fatal("Delete(\"x\") = false, want true")
	}
	if cache.Delete("x") {
		t.Fatal("Delete(\"x\") second time = true, want false")
	}
	if cache.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", cache.Len())
	}

	cache.Clear()
	if cache.Len() != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", cache.Len())
	}
	if keys := cache.Keys(); len(keys) != 0 {
		t.Fatalf("Keys() after Clear = %v, want empty", keys)
	}
}

func TestConcurrentAccess(t *testing.T) {
	cache, err := New(64)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var wg sync.WaitGroup
	const workers = 16
	const ops = 500

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < ops; i++ {
				key := strconv.Itoa((id*ops + i) % 100)
				cache.Put(key, i)
				cache.Get(key)
				cache.Peek(key)
				if i%10 == 0 {
					cache.Delete(key)
				}
			}
		}(w)
	}
	wg.Wait()

	if cache.Len() > cache.Capacity() {
		t.Fatalf("Len() = %d exceeded Capacity() = %d", cache.Len(), cache.Capacity())
	}
}

func BenchmarkLRUCachePutGet(b *testing.B) {
	cache, err := New(1024)
	if err != nil {
		b.Fatalf("unexpected error: %v", err)
	}

	keys := make([]string, 2048)
	for i := range keys {
		keys[i] = strconv.Itoa(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := keys[i%2048]
		cache.Put(key, i)
		cache.Get(key)
	}
}
