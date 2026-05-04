// Package interfaces demonstrates Go interface patterns:
// composition, implicit implementation, type assertions, and dependency injection.
package interfaces

import (
	"fmt"
	"math"
)

// Shape is the core interface — any type with these methods qualifies.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Stringer mirrors fmt.Stringer for demonstration.
type Stringer interface {
	String() string
}

// ShapeStringer composes two interfaces — Go's way of extending behavior.
type ShapeStringer interface {
	Shape
	Stringer
}

// Circle implements Shape and Stringer via value receivers.
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }
func (c Circle) String() string     { return fmt.Sprintf("Circle(r=%.2f)", c.Radius) }

// Rectangle also implements both interfaces.
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }
func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle(w=%.2f, h=%.2f)", r.Width, r.Height)
}

// TotalArea uses polymorphism — callers pass any []Shape mix.
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

// PrintAll uses the composed interface — only types satisfying both Shape and
// Stringer can be passed here.
func PrintAll(shapes []ShapeStringer) {
	for _, s := range shapes {
		fmt.Printf("%s: area=%.2f perimeter=%.2f\n", s.String(), s.Area(), s.Perimeter())
	}
}

// Describe uses a type switch to handle multiple concrete types from an interface{}.
// Use sparingly — prefer interface methods when possible.
func Describe(i interface{}) string {
	switch v := i.(type) {
	case Circle:
		return fmt.Sprintf("Circle with radius %.2f", v.Radius)
	case Rectangle:
		return fmt.Sprintf("Rectangle %.0fx%.0f", v.Width, v.Height)
	case string:
		return fmt.Sprintf("String: %q", v)
	case int:
		return fmt.Sprintf("Integer: %d", v)
	default:
		return fmt.Sprintf("Unknown: %T", v)
	}
}

// Writer is a small interface for demonstrating dependency injection.
// Accepting an interface instead of a concrete type makes code testable.
type Writer interface {
	Write(data string) error
}

// Logger depends on Writer, not on a concrete output sink.
// Swap the writer in tests without changing Logger at all.
type Logger struct {
	writer Writer
	prefix string
}

func NewLogger(w Writer, prefix string) *Logger {
	return &Logger{writer: w, prefix: prefix}
}

func (l *Logger) Log(msg string) error {
	return l.writer.Write(fmt.Sprintf("[%s] %s", l.prefix, msg))
}

// InMemoryWriter captures writes in memory — useful in tests.
type InMemoryWriter struct {
	Written []string
}

func (w *InMemoryWriter) Write(data string) error {
	w.Written = append(w.Written, data)
	return nil
}
