package channels

import (
	"sort"
	"testing"
	"time"
)

func TestTimeout_receives(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 42
	v, ok := Timeout(ch, 100*time.Millisecond)
	if !ok || v != 42 {
		t.Errorf("got (%d, %v), want (42, true)", v, ok)
	}
}

func TestTimeout_expires(t *testing.T) {
	ch := make(chan int)
	_, ok := Timeout(ch, 10*time.Millisecond)
	if ok {
		t.Error("expected timeout, got value")
	}
}

func TestMerge(t *testing.T) {
	ch1 := make(chan int, 3)
	ch2 := make(chan int, 3)
	ch1 <- 1
	ch1 <- 3
	ch1 <- 5
	close(ch1)
	ch2 <- 2
	ch2 <- 4
	ch2 <- 6
	close(ch2)

	var got []int
	for v := range Merge(ch1, ch2) {
		got = append(got, v)
	}
	sort.Ints(got)

	want := []int{1, 2, 3, 4, 5, 6}
	for i, v := range want {
		if got[i] != v {
			t.Errorf("got[%d] = %d, want %d", i, got[i], v)
		}
	}
}

func TestProducerCancellation(t *testing.T) {
	done := make(chan struct{})
	ch := Producer(done)

	// consume a few values
	for range 5 {
		<-ch
	}
	close(done)

	// drain any buffered values — channel should close quickly
	timeout := time.After(500 * time.Millisecond)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return // channel closed as expected
			}
		case <-timeout:
			t.Fatal("producer goroutine did not stop after done was closed")
		}
	}
}

func TestBatch(t *testing.T) {
	in := make(chan int, 10)
	for i := 1; i <= 7; i++ {
		in <- i
	}
	close(in)

	var got [][]int
	for b := range Batch(in, 3) {
		got = append(got, b)
	}

	if len(got) != 3 {
		t.Fatalf("expected 3 batches, got %d", len(got))
	}
	if len(got[0]) != 3 || len(got[1]) != 3 || len(got[2]) != 1 {
		t.Errorf("unexpected batch sizes: %v %v %v", len(got[0]), len(got[1]), len(got[2]))
	}
}

func TestSemaphore(t *testing.T) {
	sem := NewSemaphore(2)
	sem.Acquire()
	sem.Acquire()

	// Third acquire should block — use a goroutine and a timeout to detect.
	acquired := make(chan struct{})
	go func() {
		sem.Acquire()
		close(acquired)
	}()

	select {
	case <-acquired:
		t.Fatal("semaphore allowed more than 2 concurrent acquires")
	case <-time.After(50 * time.Millisecond):
		// Expected: blocked
	}

	sem.Release()
	select {
	case <-acquired:
		// Expected: released
	case <-time.After(200 * time.Millisecond):
		t.Fatal("semaphore did not unblock after Release")
	}
	sem.Release() // cleanup
}
