.PHONY: all test test-race bench vet fmt lint clean build cover pprof-cpu pprof-mem

all: test

test:
	go test ./... -v

test-race:
	go test ./... -race -v

bench:
	go test ./... -bench=. -benchmem -run=^$

vet:
	go vet ./...

fmt:
	gofmt -l -w .

lint:
	golangci-lint run ./...

clean:
	go clean ./...
	rm -f cpu.prof mem.prof trace.out coverage.out coverage.html

build:
	go build ./...

cover:
	go test ./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

pprof-cpu:
	@echo "Running CPU profiler..."
	cd 03-profiling/cpu && go run main.go -cpuprofile=cpu.prof
	@echo "Opening pprof UI at http://localhost:8080"
	go tool pprof -http=:8080 03-profiling/cpu/cpu.prof

pprof-mem:
	@echo "Running memory profiler..."
	cd 03-profiling/memory && go run main.go -memprofile=mem.prof
	@echo "Opening pprof UI at http://localhost:8081"
	go tool pprof -http=:8081 03-profiling/memory/mem.prof

fuzz:
	go test ./02-testing/fuzzing/... -fuzz=FuzzReverse -fuzztime=10s

deps:
	go mod download
	go mod verify

tidy:
	go mod tidy
