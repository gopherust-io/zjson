// Command zjson-bench runs comparative benchmarks and prints a short summary.
package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Println("zjson-bench: running go test benches in ./bench")
	fmt.Println("Tip: GOEXPERIMENT=simd GOTOOLCHAIN=go1.27.0 for SIMD path")
	cmd := exec.Command("go", "test", "-bench=.", "-benchmem", "-count=1")
	cmd.Dir = "bench"
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=go1.27.0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
