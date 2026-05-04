package errorhandling

import (
	"errors"
	"testing"
)

func TestFindUser_success(t *testing.T) {
	got, err := FindUser(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "user-1" {
		t.Errorf("got %q, want user-1", got)
	}
}

func TestFindUser_notFound(t *testing.T) {
	_, err := FindUser(999)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// errors.Is unwraps the chain to find ErrNotFound.
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound in chain, got: %v", err)
	}
}

func TestFindUser_validationError(t *testing.T) {
	_, err := FindUser(-1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	ve, ok := AsValidationError(err)
	if !ok {
		t.Fatalf("expected *ValidationError, got: %T", err)
	}
	if ve.Field != "id" {
		t.Errorf("Field = %q, want id", ve.Field)
	}
}

func TestGetUserPermission_timeout(t *testing.T) {
	err := GetUserPermission(0, 1)
	// DatabaseError wraps ErrTimeout — errors.Is traverses Unwrap().
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("expected ErrTimeout in chain, got: %v", err)
	}

	var dbErr *DatabaseError
	if !errors.As(err, &dbErr) {
		t.Fatal("expected *DatabaseError in chain")
	}
	if dbErr.Operation != "select" {
		t.Errorf("Operation = %q, want select", dbErr.Operation)
	}
}

func TestGetUserPermission_denied(t *testing.T) {
	err := GetUserPermission(1, 99)
	if !errors.Is(err, ErrPermission) {
		t.Errorf("expected ErrPermission, got: %v", err)
	}
}

func TestValidateUser_multipleErrors(t *testing.T) {
	err := ValidateUser("", -5)
	if err == nil {
		t.Fatal("expected errors, got nil")
	}

	// errors.Join returns an error whose Unwrap() []error lets errors.Is/As
	// search all wrapped errors.
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Error("expected at least one *ValidationError")
	}
}

func TestValidateUser_valid(t *testing.T) {
	if err := ValidateUser("Alice", 30); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
