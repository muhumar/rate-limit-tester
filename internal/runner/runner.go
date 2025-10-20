package runner

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Result struct {
	Code    int
	Latency time.Duration
	Error   error
	RPS     int
}

func RunTest(target string, maxRPS, ramp int, duration, timeout time.Duration, method string) []Result {
	intervals := maxRPS / ramp
	if intervals < 1 {
		intervals = 1
	}
	stepDuration := duration / time.Duration(intervals)
	results := make([]Result, 0, maxRPS*int(duration.Seconds()))

	client := &http.Client{Timeout: timeout}

	for step := 1; step <= intervals; step++ {
		currentRPS := step * ramp
		fmt.Printf("[STEP %d/%d] Testing at %d RPS for %s...\n", step, intervals, currentRPS, stepDuration)

		stepResults := runStep(client, target, method, currentRPS, stepDuration)
		results = append(results, stepResults...)
		fmt.Printf("Completed step %d (%d requests)\n\n", step, len(stepResults))
	}

	return results
}

func runStep(client *http.Client, target, method string, rps int, duration time.Duration) []Result {
	results := make([]Result, 0, rps*int(duration.Seconds()))
	limiter := rate.NewLimiter(rate.Limit(rps), rps)
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	var mu sync.Mutex
	var wg sync.WaitGroup

	start := time.Now()
	for time.Since(start) < duration {
		if err := limiter.Wait(ctx); err != nil {
			break
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			req, err := http.NewRequest(method, target, nil)
			if err != nil {
				mu.Lock()
				results = append(results, Result{Code: 0, Latency: 0, Error: err, RPS: rps})
				mu.Unlock()
				return
			}

			t0 := time.Now()
			resp, err := client.Do(req)
			lat := time.Since(t0)

			code := 0
			if resp != nil {
				code = resp.StatusCode
				resp.Body.Close()
			}

			mu.Lock()
			results = append(results, Result{Code: code, Latency: lat, Error: err, RPS: rps})
			mu.Unlock()
		}()
	}

	wg.Wait()
	return results
}
