// HTTP pprof server — attach a live profiler to a running Go service.
//
// Usage:
//
//	go run main.go
//
// Then in another terminal (or browser):
//
//	# View available profiles
//	curl http://localhost:6060/debug/pprof/
//
//	# 30-second CPU profile (downloads prof file)
//	go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
//
//	# Heap snapshot
//	go tool pprof http://localhost:6060/debug/pprof/heap
//
//	# Goroutine dump (great for detecting goroutine leaks)
//	curl http://localhost:6060/debug/pprof/goroutine?debug=2
//
//	# Open interactive UI (requires Graphviz for graph view)
//	go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile?seconds=5
package main

import (
	"fmt"
	"log"
	"math"
	"net/http"
	_ "net/http/pprof" // registers /debug/pprof/* routes as a side effect
	"time"
)

func main() {
	// Expose pprof endpoints on a separate port — never expose port 6060 in production.
	go func() {
		log.Println("pprof listening on http://localhost:6060/debug/pprof/")
		log.Fatal(http.ListenAndServe("localhost:6060", nil))
	}()

	// Simulate an application that does ongoing work.
	http.HandleFunc("/work", workHandler)
	http.HandleFunc("/leak", leakHandler)
	http.HandleFunc("/alloc", allocHandler)

	fmt.Println("Application listening on http://localhost:8080")
	fmt.Println("pprof UI: http://localhost:6060/debug/pprof/")
	fmt.Println("")
	fmt.Println("Endpoints:")
	fmt.Println("  GET /work  — CPU-intensive computation")
	fmt.Println("  GET /alloc — heap allocations")
	fmt.Println("  GET /leak  — intentional goroutine leak (for demo)")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func workHandler(w http.ResponseWriter, _ *http.Request) {
	// Simulate CPU-bound work.
	sum := 0.0
	for i := range 1_000_000 {
		sum += math.Sin(float64(i)) * math.Cos(float64(i))
	}
	fmt.Fprintf(w, "sum=%.4f\n", sum)
}

func allocHandler(w http.ResponseWriter, _ *http.Request) {
	// Allocate and discard — shows up in alloc_space profile.
	total := 0
	for range 10_000 {
		s := make([]byte, 1024)
		total += len(s)
	}
	fmt.Fprintf(w, "allocated %d bytes\n", total)
}

// leakHandler intentionally leaks a goroutine — visible in /debug/pprof/goroutine.
// Each request adds one more goroutine that never exits.
func leakHandler(w http.ResponseWriter, _ *http.Request) {
	go func() {
		// This goroutine blocks forever, leaking it.
		select {
		case <-time.After(24 * time.Hour):
		}
	}()
	fmt.Fprintln(w, "goroutine leaked — check /debug/pprof/goroutine?debug=2")
}
