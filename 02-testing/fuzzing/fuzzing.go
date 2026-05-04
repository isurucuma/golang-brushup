// Package fuzzing demonstrates fuzz testing (Go 1.18+).
// Fuzzing auto-generates inputs to find panics and incorrect behavior.
package fuzzing

import (
	"encoding/base64"
	"strings"
	"unicode/utf8"
)

// Reverse reverses a UTF-8 string by rune.
func Reverse(s string) string {
	if !utf8.ValidString(s) {
		return s
	}
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ParseKeyValue parses "key=value" strings, returning ("", "", false) on bad input.
func ParseKeyValue(s string) (key, value string, ok bool) {
	idx := strings.IndexByte(s, '=')
	if idx < 0 {
		return "", "", false
	}
	return s[:idx], s[idx+1:], true
}

// EncodeDecodeBase64 roundtrip — fuzz to find encoding/decoding asymmetries.
func EncodeDecodeBase64(data []byte) ([]byte, error) {
	encoded := base64.StdEncoding.EncodeToString(data)
	return base64.StdEncoding.DecodeString(encoded)
}

// CountVowels counts vowels in a string — simple function for fuzz target demos.
func CountVowels(s string) int {
	count := 0
	for _, r := range strings.ToLower(s) {
		if strings.ContainsRune("aeiou", r) {
			count++
		}
	}
	return count
}
