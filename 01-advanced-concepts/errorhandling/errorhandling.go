// Package errorhandling demonstrates idiomatic Go error handling:
// sentinel errors, custom error types, wrapping/unwrapping, and errors.Is/As.
package errorhandling

import (
	"errors"
	"fmt"
)

// ---- Sentinel errors ----
// Exported sentinel errors let callers use errors.Is for comparison.

var (
	ErrNotFound   = errors.New("not found")
	ErrPermission = errors.New("permission denied")
	ErrTimeout    = errors.New("operation timed out")
)

// ---- Custom error types ----

// ValidationError carries field-level detail. Callers can use errors.As to
// extract the structured data.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: field %q: %s", e.Field, e.Message)
}

// DatabaseError wraps a lower-level error with context about the operation.
type DatabaseError struct {
	Operation string
	Err       error
}

func (e *DatabaseError) Error() string {
	return fmt.Sprintf("database error during %s: %v", e.Operation, e.Err)
}

// Unwrap makes DatabaseError work with errors.Is/As for the wrapped error.
func (e *DatabaseError) Unwrap() error { return e.Err }

// ---- Functions demonstrating wrapping ----

// FindUser demonstrates error wrapping with %w.
// Each layer adds context without losing the original error for Is/As checks.
func FindUser(id int) (string, error) {
	if id <= 0 {
		return "", &ValidationError{Field: "id", Message: "must be positive"}
	}
	if id > 100 {
		// Wrap a sentinel with context.
		return "", fmt.Errorf("FindUser id=%d: %w", id, ErrNotFound)
	}
	return fmt.Sprintf("user-%d", id), nil
}

// GetUserPermission wraps database-level errors and sentinel errors.
func GetUserPermission(userID, resourceID int) error {
	if userID == 0 {
		return &DatabaseError{
			Operation: "select",
			Err:       ErrTimeout,
		}
	}
	if resourceID > 50 {
		return fmt.Errorf("user %d accessing resource %d: %w", userID, resourceID, ErrPermission)
	}
	return nil
}

// ---- Error inspection helpers ----

// IsNotFound reports whether any error in the chain is ErrNotFound.
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// AsValidationError extracts a *ValidationError from the chain, if present.
func AsValidationError(err error) (*ValidationError, bool) {
	var ve *ValidationError
	return ve, errors.As(err, &ve)
}

// ---- Multiple errors ----

// ValidateUser runs multiple checks and collects all errors.
// Using errors.Join (Go 1.20+) instead of a custom multi-error type.
func ValidateUser(name string, age int) error {
	var errs []error

	if name == "" {
		errs = append(errs, &ValidationError{Field: "name", Message: "cannot be empty"})
	}
	if age < 0 {
		errs = append(errs, &ValidationError{Field: "age", Message: "cannot be negative"})
	}
	if age > 150 {
		errs = append(errs, &ValidationError{Field: "age", Message: "unrealistic value"})
	}

	return errors.Join(errs...)
}
