// Package channels demonstrates channel patterns:
// select, timeouts, done-channel cancellation, semaphores, and batching.
package channels

import (
	"time"
)

// OrDone wraps a channel so ranging over it also stops on context done signal.
// This is the idiomatic way to cancel a range loop without leaking goroutines.
func OrDone(done <-chan struct{}, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}

// Timeout receives one value from ch within d, returning (value, true) or (0, false).
func Timeout(ch <-chan int, d time.Duration) (int, bool) {
	select {
	case v := <-ch:
		return v, true
	case <-time.After(d):
		return 0, false
	}
}

// Merge fans two channels into one. Either channel closing does not stop the
// other — both are drained until both close.
func Merge(ch1, ch2 <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for ch1 != nil || ch2 != nil {
			select {
			case v, ok := <-ch1:
				if !ok {
					ch1 = nil
					continue
				}
				out <- v
			case v, ok := <-ch2:
				if !ok {
					ch2 = nil
					continue
				}
				out <- v
			}
		}
	}()
	return out
}

// Producer emits incrementing integers until done is closed.
// The done channel is the idiomatic cancellation pattern — no context needed
// for simple cases.
func Producer(done <-chan struct{}) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; ; i++ {
			select {
			case <-done:
				return
			case ch <- i:
			}
		}
	}()
	return ch
}

// Semaphore limits concurrent access using a buffered channel.
// Acquire blocks when n goroutines are already inside; Release frees a slot.
type Semaphore chan struct{}

func NewSemaphore(n int) Semaphore { return make(Semaphore, n) }
func (s Semaphore) Acquire()       { s <- struct{}{} }
func (s Semaphore) Release()       { <-s }

// Batch groups stream items into slices of up to size elements.
// The last batch may be smaller than size.
func Batch(in <-chan int, size int) <-chan []int {
	out := make(chan []int)
	go func() {
		defer close(out)
		batch := make([]int, 0, size)
		for v := range in {
			batch = append(batch, v)
			if len(batch) == size {
				out <- batch
				batch = make([]int, 0, size)
			}
		}
		if len(batch) > 0 {
			out <- batch
		}
	}()
	return out
}

// RateLimit throttles a channel to at most one value per interval.
func RateLimit(in <-chan int, interval time.Duration) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for v := range in {
			<-ticker.C
			out <- v
		}
	}()
	return out
}
