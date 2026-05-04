// Memory profiling example.
//
// Usage:
//
//	go run main.go -memprofile=mem.prof
//	go tool pprof -http=:8081 mem.prof
//
// In pprof UI: use "alloc_space" to see total allocated bytes over time,
// or "inuse_space" to see live heap at the snapshot moment.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
)

var memprofile = flag.String("memprofile", "mem.prof", "write memory profile to file")

func main() {
	flag.Parse()

	fmt.Println("Running memory-intensive workload...")

	// Demonstrate different allocation patterns.
	_ = manySmallAllocs(100_000)
	_ = fewLargeAllocs(100)
	_ = stringAllocs(10_000)

	// Force GC before taking the snapshot so the profile reflects heap clearly.
	runtime.GC()

	f, err := os.Create(*memprofile)
	if err != nil {
		log.Fatal("could not create memory profile:", err)
	}
	defer f.Close()

	if err := pprof.WriteHeapProfile(f); err != nil {
		log.Fatal("could not write memory profile:", err)
	}
	fmt.Printf("Memory profile written to %s\n", *memprofile)
}

// manySmallAllocs creates many small heap objects — common in high-throughput paths.
func manySmallAllocs(n int) [][]byte {
	slices := make([][]byte, n)
	for i := range n {
		slices[i] = make([]byte, 64)
		slices[i][0] = byte(i)
	}
	return slices
}

// fewLargeAllocs creates a small number of large heap objects.
func fewLargeAllocs(n int) [][]byte {
	slices := make([][]byte, n)
	for i := range n {
		slices[i] = make([]byte, 1<<16) // 64 KB each
	}
	return slices
}

// stringAllocs demonstrates the cost of naive string concatenation.
func stringAllocs(n int) string {
	result := ""
	for range n {
		result += "x" // allocates a new string each iteration
	}
	return result
}

// stringBuilderAllocs is the efficient alternative — compare in profiles.
func stringBuilderAllocs(n int) string { //nolint:unused
	var sb strings.Builder
	sb.Grow(n)
	for range n {
		sb.WriteByte('x')
	}
	return sb.String()
}
