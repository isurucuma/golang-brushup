package goroutines

import (
	"sort"
	"sync"
	"testing"
)

func TestWorkerPool(t *testing.T) {
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	WorkerPool(jobs, results, 3)

	for i := 1; i <= 5; i++ {
		jobs <- i
	}
	close(jobs)

	got := Collect(results)
	sort.Ints(got)

	want := []int{1, 4, 9, 16, 25}
	for i, v := range want {
		if got[i] != v {
			t.Errorf("got[%d] = %d, want %d", i, got[i], v)
		}
	}
}

func TestSafeCounterConcurrency(t *testing.T) {
	c := &SafeCounter{}
	var wg sync.WaitGroup

	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Increment()
		}()
	}
	wg.Wait()

	if got := c.Value(); got != 1000 {
		t.Errorf("Value() = %d, want 1000", got)
	}
}

func TestPipeline(t *testing.T) {
	// Generate → Square → Collect demonstrates a two-stage pipeline.
	in := Generate(2, 3, 4)
	out := Square(in)
	got := Collect(out)

	want := []int{4, 9, 16}
	for i, v := range want {
		if got[i] != v {
			t.Errorf("got[%d] = %d, want %d", i, got[i], v)
		}
	}
}

func TestFanIn(t *testing.T) {
	ch1 := Generate(1, 2, 3)
	ch2 := Generate(4, 5, 6)
	merged := FanIn(ch1, ch2)

	got := Collect(merged)
	sort.Ints(got)

	want := []int{1, 2, 3, 4, 5, 6}
	for i, v := range want {
		if got[i] != v {
			t.Errorf("got[%d] = %d, want %d", i, got[i], v)
		}
	}
}

func TestConcurrentMap(t *testing.T) {
	inputs := []int{1, 2, 3, 4, 5}
	got := ConcurrentMap(inputs, func(n int) int { return n * 2 })

	want := []int{2, 4, 6, 8, 10}
	for i, v := range want {
		if got[i] != v {
			t.Errorf("got[%d] = %d, want %d", i, got[i], v)
		}
	}
}
