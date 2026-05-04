// Debugging examples — demonstrates patterns for understanding program behavior.
//
// Delve quick reference:
//
//	Install:  go install github.com/go-delve/delve/cmd/dlv@latest
//
//	Launch:   dlv debug ./04-debugging/examples/
//	Attach:   dlv attach <pid>
//	Test:     dlv test ./some/package/
//
//	Commands inside dlv:
//	  break main.main          set breakpoint at function
//	  break main.go:42         set breakpoint at file:line
//	  continue (c)             run until next breakpoint
//	  next (n)                 step over
//	  step (s)                 step into
//	  stepout (so)             step out of current function
//	  print <expr> (p)         evaluate and print expression
//	  locals                   print all local variables
//	  args                     print function arguments
//	  goroutines               list all goroutines
//	  goroutine <id>           switch to goroutine
//	  stack                    print call stack
//	  watch -w <expr>          set watchpoint on variable
//	  condition <bp> <expr>    make breakpoint conditional
//	  clear <bp>               delete breakpoint
//	  exit (q)                 quit
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
)

func main() {
	// Use structured logging — much easier to search/filter than fmt.Println.
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	logger.Info("starting application", "version", "1.0.0")

	// Run examples — set breakpoints here in delve to inspect step by step.
	demonstrateErrorChain(logger)
	demonstrateStackTrace()
	demonstrateGoroutineLeak(logger)
}

// demonstrateErrorChain shows how to trace errors back to their origin.
func demonstrateErrorChain(logger *slog.Logger) {
	err := fetchUser(99)
	if err != nil {
		// Log the full chain — errors.Is/As let you inspect without string parsing.
		logger.Error("operation failed",
			"error", err,
			"is_not_found", errors.Is(err, ErrUserNotFound),
		)

		var dbErr *DatabaseError
		if errors.As(err, &dbErr) {
			logger.Debug("database error detail",
				"query", dbErr.Query,
				"table", dbErr.Table,
			)
		}
	}
}

var ErrUserNotFound = errors.New("user not found")

type DatabaseError struct {
	Query string
	Table string
	Err   error
}

func (e *DatabaseError) Error() string {
	return fmt.Sprintf("db error on table %s (query: %s): %v", e.Table, e.Query, e.Err)
}

func (e *DatabaseError) Unwrap() error { return e.Err }

func fetchUser(id int) error {
	err := queryDB("SELECT * FROM users WHERE id = ?", "users", id)
	if err != nil {
		return fmt.Errorf("fetchUser(%d): %w", id, err)
	}
	return nil
}

func queryDB(query, table string, id int) error {
	_ = id
	// Simulate a not-found condition.
	return &DatabaseError{
		Query: query,
		Table: table,
		Err:   ErrUserNotFound,
	}
}

// demonstrateStackTrace shows how to capture a stack trace for debugging.
func demonstrateStackTrace() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "panic recovered: %v\n", r)
			// debug.Stack() gives the full goroutine stack — invaluable for crashes.
			fmt.Fprintf(os.Stderr, "%s\n", debug.Stack())
		}
	}()

	// Uncomment to trigger a panic and see the stack trace:
	// triggerPanic()
	fmt.Println("Stack trace demo: uncomment triggerPanic() to see a recovered panic")
}

func triggerPanic() { //nolint:unused
	var s []int
	_ = s[0] // index out of range panic
}

// demonstrateGoroutineLeak shows how to detect goroutine leaks.
// In production: use goleak (go.uber.org/goleak) in tests.
func demonstrateGoroutineLeak(logger *slog.Logger) {
	// Correct: always provide a way to stop the goroutine.
	done := make(chan struct{})
	results := make(chan int, 1)

	go func() {
		defer close(results)
		select {
		case results <- compute():
		case <-done:
			logger.Debug("goroutine stopped cleanly")
		}
	}()

	// Simulate consuming the result.
	result := <-results
	close(done)
	logger.Info("goroutine completed", "result", result)
}

func compute() int {
	sum := 0
	for i := range 1000 {
		sum += i
	}
	return sum
}
