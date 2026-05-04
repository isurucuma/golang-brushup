// Package table_driven demonstrates the table-driven test pattern —
// Go's idiomatic way to test many input/output combinations.
package table_driven

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrEmptyEmail    = errors.New("email cannot be empty")
	ErrInvalidEmail  = errors.New("invalid email format")
	ErrShortPassword = errors.New("password must be at least 8 characters")
	ErrWeakPassword  = errors.New("password must contain uppercase, lowercase, and digit")
)

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// ValidateEmail validates an email address.
func ValidateEmail(email string) error {
	if email == "" {
		return ErrEmptyEmail
	}
	if !emailRe.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

// ValidatePassword checks password strength.
func ValidatePassword(pw string) error {
	if len(pw) < 8 {
		return ErrShortPassword
	}
	hasUpper := strings.ContainsAny(pw, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	hasLower := strings.ContainsAny(pw, "abcdefghijklmnopqrstuvwxyz")
	hasDigit := strings.ContainsAny(pw, "0123456789")
	if !hasUpper || !hasLower || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}

// Reverse returns the UTF-8 string reversed by rune.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ParseCSVLine splits a CSV line respecting quoted fields.
// Minimal implementation for demonstration.
func ParseCSVLine(line string) []string {
	var fields []string
	var cur strings.Builder
	inQuote := false

	for _, ch := range line {
		switch {
		case ch == '"':
			inQuote = !inQuote
		case ch == ',' && !inQuote:
			fields = append(fields, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(ch)
		}
	}
	fields = append(fields, cur.String())
	return fields
}
