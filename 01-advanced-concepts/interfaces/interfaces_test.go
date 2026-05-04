package interfaces

import (
	"math"
	"testing"
)

func TestCircleArea(t *testing.T) {
	c := Circle{Radius: 5}
	want := math.Pi * 25
	if got := c.Area(); math.Abs(got-want) > 1e-9 {
		t.Errorf("Area() = %v, want %v", got, want)
	}
}

func TestRectangleArea(t *testing.T) {
	r := Rectangle{Width: 4, Height: 6}
	if got := r.Area(); got != 24 {
		t.Errorf("Area() = %v, want 24", got)
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{
		Circle{Radius: 1},
		Rectangle{Width: 2, Height: 3},
	}
	want := math.Pi + 6
	if got := TotalArea(shapes); math.Abs(got-want) > 1e-9 {
		t.Errorf("TotalArea() = %v, want %v", got, want)
	}
}

func TestDescribeTypeSwitch(t *testing.T) {
	tests := []struct {
		input interface{}
		want  string
	}{
		{Circle{Radius: 3}, "Circle with radius 3.00"},
		{Rectangle{Width: 4, Height: 5}, "Rectangle 4x5"},
		{"hello", `String: "hello"`},
		{42, "Integer: 42"},
		{3.14, "Unknown: float64"},
	}
	for _, tt := range tests {
		if got := Describe(tt.input); got != tt.want {
			t.Errorf("Describe(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestLoggerDependencyInjection(t *testing.T) {
	w := &InMemoryWriter{}
	logger := NewLogger(w, "TEST")

	if err := logger.Log("hello world"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(w.Written) != 1 {
		t.Fatalf("expected 1 write, got %d", len(w.Written))
	}
	if w.Written[0] != "[TEST] hello world" {
		t.Errorf("got %q, want %q", w.Written[0], "[TEST] hello world")
	}
}

// Compile-time check: Circle satisfies ShapeStringer.
var _ ShapeStringer = Circle{}
var _ ShapeStringer = Rectangle{}
