// Package benchmarks demonstrates benchmark tests with the testing.B harness.
package benchmarks

import "sort"

// BubbleSort is intentionally slow — used to contrast with stdlib sort.
func BubbleSort(s []int) {
	n := len(s)
	for i := range n {
		for j := 0; j < n-i-1; j++ {
			if s[j] > s[j+1] {
				s[j], s[j+1] = s[j+1], s[j]
			}
		}
	}
}

// StdSort wraps stdlib sort for a fair benchmark comparison.
func StdSort(s []int) {
	sort.Ints(s)
}

// StringConcat builds a string by naive concatenation (causes many allocations).
func StringConcat(parts []string) string {
	result := ""
	for _, p := range parts {
		result += p
	}
	return result
}

// StringBuilderConcat builds a string efficiently using strings.Builder.
func StringBuilderConcat(parts []string) string {
	var sb stringBuilder
	for _, p := range parts {
		sb.WriteString(p)
	}
	return sb.String()
}

// stringBuilder wraps strings.Builder for cleaner import in this file.
type stringBuilder struct {
	buf []byte
}

func (sb *stringBuilder) WriteString(s string) {
	sb.buf = append(sb.buf, s...)
}

func (sb *stringBuilder) String() string {
	return string(sb.buf)
}

// FibRecursive is the naive recursive fibonacci — exponential time.
func FibRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return FibRecursive(n-1) + FibRecursive(n-2)
}

// FibIterative is the O(n) iterative version.
func FibIterative(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for range n - 1 {
		a, b = b, a+b
	}
	return b
}
