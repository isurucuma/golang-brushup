package reflection

import (
	"testing"
)

func TestTypeInfo(t *testing.T) {
	tests := []struct {
		input any
		want  string
	}{
		{42, "Kind=int Type=int"},
		{"hello", "Kind=string Type=string"},
		{3.14, "Kind=float64 Type=float64"},
		{nil, "nil"},
	}
	for _, tt := range tests {
		if got := TypeInfo(tt.input); got != tt.want {
			t.Errorf("TypeInfo(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestIsZero(t *testing.T) {
	if !IsZero(0) {
		t.Error("IsZero(0) should be true")
	}
	if !IsZero("") {
		t.Error(`IsZero("") should be true`)
	}
	if IsZero(42) {
		t.Error("IsZero(42) should be false")
	}
	if IsZero("hello") {
		t.Error(`IsZero("hello") should be false`)
	}
	if !IsZero(nil) {
		t.Error("IsZero(nil) should be true")
	}
}

func TestGetJSONFieldNames(t *testing.T) {
	names := GetJSONFieldNames(User{})
	if len(names) != 3 {
		t.Fatalf("expected 3 json fields, got %d: %v", len(names), names)
	}
	want := map[string]bool{"id": true, "name": true, "email": true}
	for _, n := range names {
		if !want[n] {
			t.Errorf("unexpected field name: %q", n)
		}
	}
}

func TestFieldMap(t *testing.T) {
	u := User{ID: 1, Name: "Alice", Email: "alice@example.com"}
	m := FieldMap(u)

	if m["ID"] != 1 {
		t.Errorf("ID = %v, want 1", m["ID"])
	}
	if m["Name"] != "Alice" {
		t.Errorf("Name = %v, want Alice", m["Name"])
	}
}

func TestCall(t *testing.T) {
	add := func(a, b int) int { return a + b }
	results := Call(add, 3, 4)
	if len(results) != 1 || results[0].(int) != 7 {
		t.Errorf("Call(add, 3, 4) = %v, want [7]", results)
	}
}

func TestDeepCopy(t *testing.T) {
	u := &User{ID: 1, Name: "Alice", Email: "alice@example.com"}
	cp := DeepCopy(u)

	if cp == u {
		t.Error("DeepCopy should return a different pointer")
	}
	if cp.ID != u.ID || cp.Name != u.Name {
		t.Error("DeepCopy fields don't match")
	}

	// Modifying copy should not affect original.
	cp.Name = "Bob"
	if u.Name != "Alice" {
		t.Error("modifying copy affected original")
	}
}
