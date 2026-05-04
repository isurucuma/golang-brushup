package subtests

import (
	"fmt"
	"os"
	"testing"
)

// TestMain is the test harness entry point.
// Use it for package-level setup/teardown (DB connection, test server, etc.).
// Must call m.Run() and os.Exit with the result.
func TestMain(m *testing.M) {
	// Setup: runs before all tests in this package.
	fmt.Println("=== TestMain: setup")

	code := m.Run()

	// Teardown: runs after all tests complete, even if they fail.
	fmt.Println("=== TestMain: teardown")

	os.Exit(code)
}

// ---- t.Helper ----

// assertPopped is a test helper. Calling t.Helper() makes the failure point
// show the line of the CALLER, not inside this helper — much cleaner output.
func assertPopped[T comparable](t *testing.T, s *Stack[T], want T) {
	t.Helper()
	got, ok := s.Pop()
	if !ok {
		t.Fatalf("Pop() returned empty, want %v", want)
	}
	if got != want {
		t.Errorf("Pop() = %v, want %v", got, want)
	}
}

func TestStack_helpers(t *testing.T) {
	s := &Stack[int]{}
	s.Push(1)
	s.Push(2)
	s.Push(3)

	// t.Helper() in assertPopped means errors point here, not inside the helper.
	assertPopped(t, s, 3)
	assertPopped(t, s, 2)
	assertPopped(t, s, 1)

	if _, ok := s.Pop(); ok {
		t.Error("Pop on empty stack should return false")
	}
}

// ---- Parallel subtests ----

// TestTextProcessor_parallel runs subtests in parallel.
// t.Parallel() inside t.Run suspends the subtest until the parent calls t.Run
// on all children, then runs them concurrently.
func TestTextProcessor_parallel(t *testing.T) {
	tests := []struct {
		name      string
		prefix    string
		suffix    string
		uppercase bool
		input     string
		want      string
	}{
		{"basic", "[", "]", false, "hello", "[hello]"},
		{"uppercase", "", "", true, "hello", "HELLO"},
		{"prefix-suffix-upper", ">>", "<<", true, "go", ">>GO<<"},
		{"empty input", "(", ")", false, "", "()"},
	}

	for _, tt := range tests {
		tt := tt // capture range variable — required before Go 1.22 loop variable fix
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // this subtest runs in parallel with siblings
			p := NewTextProcessor(tt.prefix, tt.suffix, tt.uppercase)
			if got := p.Process(tt.input); got != tt.want {
				t.Errorf("Process(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// ---- Shared fixture via closure ----

func newTestStack(t *testing.T, vals ...int) *Stack[int] {
	t.Helper()
	s := &Stack[int]{}
	for _, v := range vals {
		s.Push(v)
	}
	return s
}

func TestStack_subtests(t *testing.T) {
	t.Run("empty stack", func(t *testing.T) {
		s := newTestStack(t)
		if !s.Empty() {
			t.Error("new stack should be empty")
		}
		if s.Len() != 0 {
			t.Errorf("Len() = %d, want 0", s.Len())
		}
	})

	t.Run("single element", func(t *testing.T) {
		s := newTestStack(t, 42)
		assertPopped(t, s, 42)
		if !s.Empty() {
			t.Error("stack should be empty after popping the only element")
		}
	})

	t.Run("lifo ordering", func(t *testing.T) {
		s := newTestStack(t, 1, 2, 3)
		for _, want := range []int{3, 2, 1} {
			assertPopped(t, s, want)
		}
	})
}

// ---- Benchmark with sub-benchmarks ----

func BenchmarkStack_Push(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				s := &Stack[int]{}
				for i := range n {
					s.Push(i)
				}
			}
		})
	}
}
