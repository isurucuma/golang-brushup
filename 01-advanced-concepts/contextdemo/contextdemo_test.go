package contextdemo

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFetchData_success(t *testing.T) {
	ctx := context.Background()
	got, err := FetchData(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "data-1" {
		t.Errorf("got %q, want %q", got, "data-1")
	}
}

func TestFetchData_cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := FetchData(ctx, 1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error should wrap context.Canceled, got: %v", err)
	}
}

func TestFetchData_timeout(t *testing.T) {
	// FetchData takes 50ms; give it only 10ms.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := FetchData(ctx, 1)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected DeadlineExceeded, got: %v", err)
	}
}

func TestContextValues(t *testing.T) {
	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-123")
	ctx = WithUserID(ctx, 42)

	if id, ok := GetRequestID(ctx); !ok || id != "req-123" {
		t.Errorf("GetRequestID = (%q, %v), want (req-123, true)", id, ok)
	}
	if uid, ok := GetUserID(ctx); !ok || uid != 42 {
		t.Errorf("GetUserID = (%d, %v), want (42, true)", uid, ok)
	}
}

func TestRunWithTimeout_completes(t *testing.T) {
	err := RunWithTimeout(200*time.Millisecond, func() error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunWithTimeout_exceeds(t *testing.T) {
	err := RunWithTimeout(10*time.Millisecond, func() error {
		time.Sleep(200 * time.Millisecond)
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected DeadlineExceeded, got: %v", err)
	}
}

// ---- Server tests using a stub DB ----

type stubDB struct {
	result string
	err    error
}

func (s *stubDB) Query(_ context.Context, _ string) (string, error) {
	return s.result, s.err
}

func TestServer_HandleRequest(t *testing.T) {
	db := &stubDB{result: "user-data"}
	srv := NewServer(db)

	got, err := srv.HandleRequest(context.Background(), 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "user-data" {
		t.Errorf("got %q, want %q", got, "user-data")
	}
}
