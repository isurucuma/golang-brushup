// Package syncprimitives demonstrates sync and sync/atomic primitives:
// Mutex, RWMutex, Once, Pool, Map, and atomic operations.
package syncprimitives

import (
	"sync"
	"sync/atomic"
)

// ---- Mutex: exclusive locking ----

// SafeMap wraps a regular map with a Mutex for concurrent access.
type SafeMap[K comparable, V any] struct {
	mu   sync.Mutex
	data map[K]V
}

func NewSafeMap[K comparable, V any]() *SafeMap[K, V] {
	return &SafeMap[K, V]{data: make(map[K]V)}
}

func (m *SafeMap[K, V]) Set(key K, val V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = val
}

func (m *SafeMap[K, V]) Get(key K) (V, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.data[key]
	return v, ok
}

func (m *SafeMap[K, V]) Delete(key K) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
}

// ---- RWMutex: concurrent reads, exclusive writes ----

// Cache uses RWMutex — many goroutines can read simultaneously,
// but writes get exclusive access.
type Cache[K comparable, V any] struct {
	mu    sync.RWMutex
	store map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{store: make(map[K]V)}
}

func (c *Cache[K, V]) Set(key K, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = val
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.store[key]
	return v, ok
}

// ---- sync.Once: run initialization exactly once ----

type Singleton struct {
	Value string
}

var (
	instance *Singleton
	once     sync.Once
)

// GetSingleton returns the single instance, creating it on the first call.
// Safe to call from multiple goroutines concurrently.
func GetSingleton() *Singleton {
	once.Do(func() {
		instance = &Singleton{Value: "initialized"}
	})
	return instance
}

// ---- sync.Pool: reuse temporary objects ----

// BufferPool reduces GC pressure by reusing byte slices.
var BufferPool = sync.Pool{
	New: func() any {
		buf := make([]byte, 0, 1024)
		return &buf
	},
}

func GetBuffer() *[]byte {
	return BufferPool.Get().(*[]byte)
}

func PutBuffer(buf *[]byte) {
	*buf = (*buf)[:0] // reset length, keep capacity
	BufferPool.Put(buf)
}

// ---- sync/atomic: lock-free primitives ----

// AtomicCounter demonstrates common atomic patterns.
type AtomicCounter struct {
	value int64
}

func (c *AtomicCounter) Inc()             { atomic.AddInt64(&c.value, 1) }
func (c *AtomicCounter) Add(n int64)      { atomic.AddInt64(&c.value, n) }
func (c *AtomicCounter) Load() int64      { return atomic.LoadInt64(&c.value) }
func (c *AtomicCounter) Store(n int64)    { atomic.StoreInt64(&c.value, n) }
func (c *AtomicCounter) Swap(n int64) int64 { return atomic.SwapInt64(&c.value, n) }

// CompareAndSet atomically sets value to new only if it equals old.
// Returns true if the swap happened.
func (c *AtomicCounter) CompareAndSet(old, new int64) bool {
	return atomic.CompareAndSwapInt64(&c.value, old, new)
}

// ---- sync.WaitGroup: barrier synchronization ----

// RunAll runs each fn concurrently and waits for all to finish.
func RunAll(fns []func()) {
	var wg sync.WaitGroup
	wg.Add(len(fns))
	for _, fn := range fns {
		go func(f func()) {
			defer wg.Done()
			f()
		}(fn)
	}
	wg.Wait()
}
