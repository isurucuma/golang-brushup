package benchmarks

import (
	"math/rand/v2"
	"testing"
)

// ---- Correctness tests ----

func TestBubbleSort(t *testing.T) {
	s := []int{5, 3, 1, 4, 2}
	BubbleSort(s)
	for i := 1; i < len(s); i++ {
		if s[i] < s[i-1] {
			t.Errorf("not sorted at index %d: %v", i, s)
		}
	}
}

func TestFibEquivalence(t *testing.T) {
	for n := range 20 {
		if r := FibRecursive(n); r != FibIterative(n) {
			t.Errorf("Fib(%d): recursive=%d iterative=%d", n, r, FibIterative(n))
		}
	}
}

// ---- Benchmarks ----
// Run: go test ./02-testing/benchmarks/... -bench=. -benchmem
// Run specific: go test -bench=BenchmarkSort -benchmem

func makeSlice(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = rand.Int()
	}
	return s
}

func BenchmarkBubbleSort_100(b *testing.B) {
	s := makeSlice(100)
	b.ResetTimer() // exclude setup from measurement
	for range b.N {
		tmp := make([]int, len(s))
		copy(tmp, s)
		BubbleSort(tmp)
	}
}

func BenchmarkStdSort_100(b *testing.B) {
	s := makeSlice(100)
	b.ResetTimer()
	for range b.N {
		tmp := make([]int, len(s))
		copy(tmp, s)
		StdSort(tmp)
	}
}

func BenchmarkBubbleSort_1000(b *testing.B) {
	s := makeSlice(1000)
	b.ResetTimer()
	for range b.N {
		tmp := make([]int, len(s))
		copy(tmp, s)
		BubbleSort(tmp)
	}
}

func BenchmarkStdSort_1000(b *testing.B) {
	s := makeSlice(1000)
	b.ResetTimer()
	for range b.N {
		tmp := make([]int, len(s))
		copy(tmp, s)
		StdSort(tmp)
	}
}

// BenchmarkStringConcat vs BenchmarkStringBuilder demonstrates the allocation
// difference — use b.ReportAllocs() or -benchmem to see alloc counts.
func BenchmarkStringConcat_100(b *testing.B) {
	parts := make([]string, 100)
	for i := range parts {
		parts[i] = "hello"
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = StringConcat(parts)
	}
}

func BenchmarkStringBuilderConcat_100(b *testing.B) {
	parts := make([]string, 100)
	for i := range parts {
		parts[i] = "hello"
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = StringBuilderConcat(parts)
	}
}

func BenchmarkFibRecursive_30(b *testing.B) {
	for range b.N {
		FibRecursive(30)
	}
}

func BenchmarkFibIterative_30(b *testing.B) {
	for range b.N {
		FibIterative(30)
	}
}
