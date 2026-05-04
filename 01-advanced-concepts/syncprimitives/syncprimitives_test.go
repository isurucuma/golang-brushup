package syncprimitives

import (
	"sync"
	"testing"
)

func TestSafeMapConcurrent(t *testing.T) {
	m := NewSafeMap[string, int]()
	var wg sync.WaitGroup

	for i := range 100 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			m.Set("key", n)
		}(i)
	}
	wg.Wait()

	// We can't assert a specific value since writes race, but there should be no panic.
	if _, ok := m.Get("key"); !ok {
		t.Error("key should exist after 100 concurrent writes")
	}
}

func TestCacheConcurrentReadWrite(t *testing.T) {
	c := NewCache[string, string]()
	c.Set("hello", "world")

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, ok := c.Get("hello")
			if !ok || v != "world" {
				t.Errorf("Get = (%q, %v), want (world, true)", v, ok)
			}
		}()
	}
	wg.Wait()
}

func TestSingleton(t *testing.T) {
	var wg sync.WaitGroup
	results := make([]*Singleton, 100)

	for i := range 100 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = GetSingleton()
		}(i)
	}
	wg.Wait()

	first := results[0]
	for _, s := range results {
		if s != first {
			t.Error("singleton returned different instances")
		}
	}
	if first.Value != "initialized" {
		t.Errorf("Value = %q, want initialized", first.Value)
	}
}

func TestAtomicCounter(t *testing.T) {
	c := &AtomicCounter{}
	var wg sync.WaitGroup

	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()

	if got := c.Load(); got != 1000 {
		t.Errorf("Load() = %d, want 1000", got)
	}
}

func TestAtomicCAS(t *testing.T) {
	c := &AtomicCounter{}
	c.Store(10)

	if ok := c.CompareAndSet(10, 20); !ok {
		t.Error("CAS should succeed when old value matches")
	}
	if ok := c.CompareAndSet(10, 30); ok {
		t.Error("CAS should fail when old value doesn't match")
	}
	if got := c.Load(); got != 20 {
		t.Errorf("Load() = %d, want 20", got)
	}
}

func TestBufferPool(t *testing.T) {
	buf := GetBuffer()
	*buf = append(*buf, []byte("hello")...)
	if len(*buf) != 5 {
		t.Errorf("len = %d, want 5", len(*buf))
	}

	PutBuffer(buf) // returns reset buffer to pool

	buf2 := GetBuffer()
	if len(*buf2) != 0 {
		t.Errorf("pooled buffer should have len 0, got %d", len(*buf2))
	}
	PutBuffer(buf2)
}

func TestRunAll(t *testing.T) {
	results := make([]int, 5)
	fns := make([]func(), 5)
	for i := range 5 {
		idx := i
		fns[idx] = func() { results[idx] = idx * 2 }
	}
	RunAll(fns)

	for i, v := range results {
		if v != i*2 {
			t.Errorf("results[%d] = %d, want %d", i, v, i*2)
		}
	}
}
