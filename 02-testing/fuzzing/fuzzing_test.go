package fuzzing

import (
	"testing"
	"unicode/utf8"
)

// ---- Standard tests (corpus entries become fuzz seed corpus) ----

func TestReverse(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"hello", "olleh"},
		{"", ""},
		{"a", "a"},
		{"Hello, 世界", "界世 ,olleH"},
	}
	for _, tt := range tests {
		if got := Reverse(tt.input); got != tt.want {
			t.Errorf("Reverse(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// FuzzReverse is a fuzz target. The fuzzer will generate random byte sequences
// and call this function looking for panics or invariant violations.
//
// Run: go test -fuzz=FuzzReverse -fuzztime=30s
// The invariant: reversing twice must produce the original string.
func FuzzReverse(f *testing.F) {
	// Seed corpus — the fuzzer starts here then mutates.
	f.Add("hello")
	f.Add("")
	f.Add("a")
	f.Add("Hello, 世界")
	f.Add("1234567890")

	f.Fuzz(func(t *testing.T, s string) {
		// Skip invalid UTF-8 — our Reverse only handles valid strings.
		if !utf8.ValidString(s) {
			t.Skip()
		}

		// Invariant 1: double reverse equals original.
		doubled := Reverse(Reverse(s))
		if doubled != s {
			t.Errorf("Reverse(Reverse(%q)) = %q, want original", s, doubled)
		}

		// Invariant 2: reversed string has the same rune count.
		if utf8.RuneCountInString(Reverse(s)) != utf8.RuneCountInString(s) {
			t.Errorf("Reverse changed rune count for %q", s)
		}

		// Invariant 3: reversed string is valid UTF-8.
		if !utf8.ValidString(Reverse(s)) {
			t.Errorf("Reverse(%q) produced invalid UTF-8", s)
		}
	})
}

// FuzzParseKeyValue verifies ParseKeyValue never panics and is consistent.
//
// Run: go test -fuzz=FuzzParseKeyValue -fuzztime=10s
func FuzzParseKeyValue(f *testing.F) {
	f.Add("key=value")
	f.Add("=empty-key")
	f.Add("no-equals")
	f.Add("")
	f.Add("k=v=extra")

	f.Fuzz(func(t *testing.T, s string) {
		key, value, ok := ParseKeyValue(s)
		if !ok {
			return
		}
		// Invariant: reconstructing key=value should parse back to the same pair.
		reconstructed := key + "=" + value
		k2, v2, ok2 := ParseKeyValue(reconstructed)
		if !ok2 || k2 != key {
			t.Errorf("roundtrip failed: ParseKeyValue(%q) → key=%q, but ParseKeyValue(%q) → key=%q",
				s, key, reconstructed, k2)
		}
		_ = v2
	})
}

func TestParseKeyValue(t *testing.T) {
	tests := []struct {
		input     string
		key, val  string
		ok        bool
	}{
		{"key=value", "key", "value", true},
		{"=val", "", "val", true},
		{"key=", "key", "", true},
		{"noequals", "", "", false},
		{"", "", "", false},
	}
	for _, tt := range tests {
		k, v, ok := ParseKeyValue(tt.input)
		if ok != tt.ok || k != tt.key || v != tt.val {
			t.Errorf("ParseKeyValue(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tt.input, k, v, ok, tt.key, tt.val, tt.ok)
		}
	}
}
