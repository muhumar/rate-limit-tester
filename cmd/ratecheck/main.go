package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/muhumar/rate-limit-tester/internal/reporter"
	"github.com/muhumar/rate-limit-tester/internal/runner"
)

func main() {
	target := flag.String("target", "", "Target URL to test (required)")
	maxRPS := flag.Int("max-rps", 50, "Maximum requests per second")
	duration := flag.Duration("duration", 60*time.Second, "Total duration of test")
	ramp := flag.Int("ramp", 5, "RPS increment per step")
	timeout := flag.Duration("timeout", 5*time.Second, "Per-request timeout")
	method := flag.String("method", "GET", "HTTP method (GET/POST/HEAD etc.)")
	headless := flag.Bool("headless", false, "Use headless Chrome for requests (recommended for Google)")
	flag.Parse()

	if *target == "" {
		log.Fatal("Error: --target is required")
	}

	fmt.Printf("Starting rate limit test for %s\n", *target)
	fmt.Printf("Max RPS: %d | Duration: %s | Ramp: %d | Method: %s | Headless: %v\n\n",
		*maxRPS, *duration, *ramp, *method, *headless)

	results := runner.RunTest(*target, *maxRPS, *ramp, *duration, *timeout, *method, *headless)
	reporter.Summarize(results)
}
