// CPU profiling example.
//
// Usage:
//
//	go run main.go -cpuprofile=cpu.prof
//	go tool pprof -http=:8080 cpu.prof
//
// In pprof UI: look at the flame graph to see which functions consume the most CPU.
// Top view shows cumulative vs flat time per function.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"runtime/pprof"
)

var cpuprofile = flag.String("cpuprofile", "cpu.prof", "write cpu profile to file")

func main() {
	flag.Parse()

	f, err := os.Create(*cpuprofile)
	if err != nil {
		log.Fatal("could not create CPU profile:", err)
	}
	defer f.Close()

	if err := pprof.StartCPUProfile(f); err != nil {
		log.Fatal("could not start CPU profile:", err)
	}
	defer pprof.StopCPUProfile()

	// Run CPU-intensive work under the profiler.
	fmt.Println("Running CPU-intensive workload...")
	result := cpuIntensiveWork(1_000_000)
	fmt.Printf("Result: %f\n", result)
	fmt.Printf("Profile written to %s\n", *cpuprofile)
}

// cpuIntensiveWork does repeated math to generate a meaningful CPU profile.
func cpuIntensiveWork(n int) float64 {
	sum := 0.0
	for i := range n {
		// Mix of operations to see different call sites in the profile.
		sum += expensiveA(float64(i))
		sum += expensiveB(float64(i))
	}
	return sum
}

func expensiveA(x float64) float64 {
	return math.Sin(x) * math.Cos(x) * math.Sqrt(x+1)
}

func expensiveB(x float64) float64 {
	result := 0.0
	for j := range 10 {
		result += math.Log(x + float64(j) + 1)
	}
	return result
}
