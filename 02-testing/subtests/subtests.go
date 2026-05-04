// Package subtests demonstrates advanced testing patterns:
// TestMain for setup/teardown, t.Helper, shared fixtures, and parallel subtests.
package subtests

import (
	"fmt"
	"strings"
)

// Stack is the type under test in this package.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T)     { s.items = append(s.items, v) }
func (s *Stack[T]) Len() int     { return len(s.items) }
func (s *Stack[T]) Empty() bool  { return len(s.items) == 0 }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if s.Empty() {
		return zero, false
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top, true
}

// TextProcessor is used to demonstrate fixture-based tests.
type TextProcessor struct {
	prefix    string
	suffix    string
	uppercase bool
}

func NewTextProcessor(prefix, suffix string, uppercase bool) *TextProcessor {
	return &TextProcessor{prefix: prefix, suffix: suffix, uppercase: uppercase}
}

func (p *TextProcessor) Process(s string) string {
	if p.uppercase {
		s = strings.ToUpper(s)
	}
	return fmt.Sprintf("%s%s%s", p.prefix, s, p.suffix)
}
