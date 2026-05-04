# Golang Advanced Concepts Brushup

A structured repository for brushing up on advanced Go concepts, testing patterns, profiling, and debugging.

## Structure

```
.
├── 01-advanced-concepts/
│   ├── interfaces/       # Interface design, composition, type assertions
│   ├── goroutines/       # Goroutine patterns, worker pools, fan-out
│   ├── channels/         # Channel patterns, select, semaphores
│   ├── contextdemo/      # Context cancellation, timeouts, values
│   ├── generics/         # Type parameters, constraints, generic data structures
│   ├── syncprimitives/   # Mutex, RWMutex, Once, Pool, atomic
│   ├── errorhandling/    # Custom errors, wrapping, sentinel errors
│   └── reflection/       # reflect package, struct tags, dynamic dispatch
├── 02-testing/
│   ├── unit/             # Basic unit tests
│   ├── table_driven/     # Table-driven test patterns
│   ├── benchmarks/       # Benchmark tests with -bench flag
│   ├── mocks/            # Mocking with testify/mock
│   ├── fuzzing/          # Fuzz testing (Go 1.18+)
│   └── subtests/         # t.Run, TestMain, test helpers
├── 03-profiling/
│   ├── cpu/              # CPU profiling with pprof
│   ├── memory/           # Memory/heap profiling with pprof
│   └── http_pprof/       # Live profiling via HTTP endpoint
├── 04-debugging/
│   └── examples/         # Delve debugger examples and patterns
└── .github/workflows/    # GitHub Actions CI/CD
```

## Quick Start

```bash
# Run all tests
make test

# Run tests with race detector
make test-race

# Run benchmarks
make bench

# Generate and view CPU profile
make pprof-cpu

# Generate and view memory profile
make pprof-mem

# Run coverage report
make cover
```

## Key Concepts Covered

### Advanced Concepts
- **Interfaces**: Composition, implicit implementation, type assertions, dependency injection
- **Goroutines**: Worker pools, fan-out/fan-in, pipeline patterns, `sync.WaitGroup`
- **Channels**: Buffered vs unbuffered, `select`, cancellation via done channels, semaphores
- **Context**: `WithCancel`, `WithTimeout`, `WithDeadline`, `WithValue`, propagation
- **Generics**: Type parameters, constraints, generic collections and algorithms
- **Sync Primitives**: `sync.Mutex`, `sync.RWMutex`, `sync.Once`, `sync.Pool`, `sync/atomic`
- **Error Handling**: `errors.Is`, `errors.As`, `%w` wrapping, sentinel errors, custom error types
- **Reflection**: `reflect.Type`, `reflect.Value`, struct tags, dynamic invocation

### Testing
- **Unit Tests**: Standard `testing` package patterns
- **Table-Driven Tests**: Idiomatic Go test structure with subtests
- **Benchmarks**: `testing.B`, `b.ResetTimer`, `b.ReportAllocs`
- **Mocking**: `testify/mock` for interface mocking
- **Fuzz Testing**: `testing.F`, corpus entries, fuzz targets
- **Test Helpers**: `t.Helper`, `TestMain`, shared fixtures

### Profiling
- **CPU Profiling**: `runtime/pprof`, `go tool pprof`, flame graphs
- **Memory Profiling**: Heap allocation analysis, `b.ReportAllocs`
- **HTTP pprof**: Live profiling via `net/http/pprof`

### Debugging
- **Delve**: Setting breakpoints, inspecting variables, goroutine inspection
- **Common Patterns**: `log/slog`, structured logging, error tracing

## Running Individual Sections

```bash
# Test a specific package
go test ./01-advanced-concepts/interfaces/... -v

# Benchmark a specific package
go test ./02-testing/benchmarks/... -bench=. -benchmem

# Run fuzzing (press Ctrl+C to stop)
go test ./02-testing/fuzzing/... -fuzz=FuzzReverse -fuzztime=10s

# CPU profile
cd 03-profiling/cpu && go run main.go
go tool pprof -http=:8080 cpu.prof

# Launch delve debugger
dlv debug ./04-debugging/examples/
```

## Tools

- [Delve](https://github.com/go-delve/delve) - Go debugger: `go install github.com/go-delve/delve/cmd/dlv@latest`
- [golangci-lint](https://golangci-lint.run/) - Linter: `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`
- [pprof](https://pkg.go.dev/net/http/pprof) - Built into Go standard library
