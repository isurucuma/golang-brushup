// Package goroutines demonstrates goroutine patterns:
// worker pools, pipelines, fan-out/fan-in, and safe concurrency.
package goroutines

import (
	"sync"
	"sync/atomic"
)

// WorkerPool spawns numWorkers goroutines that consume jobs and send results.
// The caller must close jobs when done; results is closed automatically.
func WorkerPool(jobs <-chan int, results chan<- int, numWorkers int) {
	var wg sync.WaitGroup
	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				results <- job * job
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
}

// SafeCounter wraps an int64 with atomic operations — no mutex needed for
// simple increment/read use cases.
type SafeCounter struct {
	count int64
}

func (c *SafeCounter) Increment() { atomic.AddInt64(&c.count, 1) }
func (c *SafeCounter) Value() int64 { return atomic.LoadInt64(&c.count) }
func (c *SafeCounter) Reset() { atomic.StoreInt64(&c.count, 0) }

// Generate is the first stage of a pipeline — emits nums and closes the channel.
func Generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// Square is a pipeline stage that squares each value it receives.
func Square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

// Collect drains a channel and returns all values.
func Collect(in <-chan int) []int {
	var results []int
	for v := range in {
		results = append(results, v)
	}
	return results
}

// FanIn merges multiple input channels into a single output channel.
// All inputs are drained concurrently; output is closed when all are done.
func FanIn(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	merged := make(chan int)

	wg.Add(len(channels))
	for _, c := range channels {
		go func(ch <-chan int) {
			defer wg.Done()
			for v := range ch {
				merged <- v
			}
		}(c)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()
	return merged
}

// ConcurrentMap applies f to each element concurrently, preserving order.
func ConcurrentMap(inputs []int, f func(int) int) []int {
	results := make([]int, len(inputs))
	var wg sync.WaitGroup
	wg.Add(len(inputs))
	for i, v := range inputs {
		go func(idx, val int) {
			defer wg.Done()
			results[idx] = f(val)
		}(i, v)
	}
	wg.Wait()
	return results
}
