package table_driven

import (
	"errors"
	"testing"
)

// TestValidateEmail is the canonical table-driven test pattern.
// Each row is a named test case; t.Run gives each its own scope and name.
// Run a single row: go test -run TestValidateEmail/valid_email
func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "valid email", input: "user@example.com", wantErr: nil},
		{name: "valid with subdomain", input: "user@mail.example.com", wantErr: nil},
		{name: "valid with plus", input: "user+tag@example.com", wantErr: nil},
		{name: "empty", input: "", wantErr: ErrEmptyEmail},
		{name: "no at sign", input: "notanemail", wantErr: ErrInvalidEmail},
		{name: "no domain", input: "user@", wantErr: ErrInvalidEmail},
		{name: "no tld", input: "user@domain", wantErr: ErrInvalidEmail},
		{name: "spaces", input: "us er@example.com", wantErr: ErrInvalidEmail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEmail(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateEmail(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "strong password", input: "Passw0rd!", wantErr: nil},
		{name: "too short", input: "Ab1", wantErr: ErrShortPassword},
		{name: "no uppercase", input: "passw0rd", wantErr: ErrWeakPassword},
		{name: "no lowercase", input: "PASSW0RD", wantErr: ErrWeakPassword},
		{name: "no digit", input: "Password", wantErr: ErrWeakPassword},
		{name: "exactly 8 chars", input: "Passw0rd", wantErr: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidatePassword(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestReverse(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"hello", "olleh"},
		{"", ""},
		{"a", "a"},
		{"ab", "ba"},
		{"Hello, 世界", "界世 ,olleH"}, // UTF-8 rune-aware
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := Reverse(tt.input); got != tt.want {
				t.Errorf("Reverse(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseCSVLine(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "simple",
			input: "a,b,c",
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "quoted field with comma",
			input: `a,"b,c",d`,
			want:  []string{"a", "b,c", "d"},
		},
		{
			name:  "empty fields",
			input: "a,,c",
			want:  []string{"a", "", "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCSVLine(tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("len = %d, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}
