package unit

import (
	"errors"
	"testing"
)

// TestAdd is a simple unit test demonstrating the standard pattern.
func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %d, want 5", got)
	}
}

// TestDivide demonstrates testing both the happy path and error case.
func TestDivide(t *testing.T) {
	result, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 5.0 {
		t.Errorf("Divide(10, 2) = %f, want 5.0", result)
	}
}

func TestDivide_byZero(t *testing.T) {
	_, err := Divide(10, 0)
	if !errors.Is(err, ErrDivisionByZero) {
		t.Errorf("expected ErrDivisionByZero, got: %v", err)
	}
}

// TestFactorial uses t.Run to group related cases as subtests.
// Run a single subtest: go test -run TestFactorial/n=5
func TestFactorial(t *testing.T) {
	t.Run("n=0", func(t *testing.T) {
		got, err := Factorial(0)
		if err != nil || got != 1 {
			t.Errorf("Factorial(0) = (%d, %v), want (1, nil)", got, err)
		}
	})
	t.Run("n=5", func(t *testing.T) {
		got, err := Factorial(5)
		if err != nil || got != 120 {
			t.Errorf("Factorial(5) = (%d, %v), want (120, nil)", got, err)
		}
	})
	t.Run("negative", func(t *testing.T) {
		_, err := Factorial(-1)
		if err == nil {
			t.Error("expected error for negative input")
		}
	})
}

// TestFibonacci exercises edge cases.
func TestFibonacci(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0}, {1, 1}, {2, 1}, {3, 2}, {10, 55},
	}
	for _, c := range cases {
		if got := Fibonacci(c.n); got != c.want {
			t.Errorf("Fibonacci(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestIsPrime(t *testing.T) {
	primes := []int{2, 3, 5, 7, 11, 13, 97}
	for _, n := range primes {
		if !IsPrime(n) {
			t.Errorf("IsPrime(%d) = false, want true", n)
		}
	}

	notPrimes := []int{0, 1, 4, 6, 9, 15, 100}
	for _, n := range notPrimes {
		if IsPrime(n) {
			t.Errorf("IsPrime(%d) = true, want false", n)
		}
	}
}
