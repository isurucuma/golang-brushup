// Package contextdemo demonstrates Go's context package:
// cancellation, timeouts, deadlines, and passing request-scoped values.
package contextdemo

import (
	"context"
	"fmt"
	"time"
)

// FetchData simulates a slow I/O call that respects context cancellation.
// Real code: replace time.After with an actual network/DB call.
func FetchData(ctx context.Context, id int) (string, error) {
	select {
	case <-time.After(50 * time.Millisecond):
		return fmt.Sprintf("data-%d", id), nil
	case <-ctx.Done():
		return "", fmt.Errorf("fetch %d: %w", id, ctx.Err())
	}
}

// ProcessAll chains FetchData calls. If the context is cancelled mid-flight
// the function returns early with the partial results and the cancellation error.
func ProcessAll(ctx context.Context, ids []int) ([]string, error) {
	results := make([]string, 0, len(ids))
	for _, id := range ids {
		data, err := FetchData(ctx, id)
		if err != nil {
			return results, err
		}
		results = append(results, data)
	}
	return results, nil
}

// ---- Context values ----
// Use typed keys to avoid collisions with other packages.
type contextKey string

const (
	RequestIDKey contextKey = "requestID"
	UserIDKey    contextKey = "userID"
)

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, RequestIDKey, id)
}

func GetRequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(RequestIDKey).(string)
	return id, ok
}

func WithUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, UserIDKey, id)
}

func GetUserID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(UserIDKey).(int)
	return id, ok
}

// ---- Timeout helper ----

// RunWithTimeout runs work in a goroutine with an explicit timeout.
// Returns context.DeadlineExceeded if work doesn't finish in time.
func RunWithTimeout(timeout time.Duration, work func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- work() }()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ---- Propagation example ----

// Server simulates request handling that propagates context through the call stack.
type Server struct {
	db DB
}

type DB interface {
	Query(ctx context.Context, query string) (string, error)
}

func NewServer(db DB) *Server { return &Server{db: db} }

func (s *Server) HandleRequest(ctx context.Context, userID int) (string, error) {
	// Enrich context with request metadata before passing downstream.
	ctx = WithUserID(ctx, userID)

	result, err := s.db.Query(ctx, fmt.Sprintf("SELECT * FROM users WHERE id = %d", userID))
	if err != nil {
		return "", fmt.Errorf("HandleRequest: %w", err)
	}
	return result, nil
}
