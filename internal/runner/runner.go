package runner

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/time/rate"
)

type Result struct {
	Code    int
	Latency time.Duration
	Error   error
	RPS     int
}

func RunTest(target string, maxRPS, ramp int, duration, timeout time.Duration, method string, headless bool) []Result {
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

		stepResults := runStep(client, target, method, currentRPS, stepDuration, headless)
		results = append(results, stepResults...)
		fmt.Printf("Completed step %d (%d requests)\n\n", step, len(stepResults))
	}

	return results
}

func runStep(client *http.Client, target, method string, rps int, duration time.Duration, headless bool) []Result {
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
			t0 := time.Now()

			var code int
			var err error

			if headless {
				code, err = fetchHeadless(target)
			} else {
				code, err = fetchHTTP(client, method, target)
			}

			mu.Lock()
			results = append(results, Result{
				Code:    code,
				Latency: time.Since(t0),
				Error:   err,
				RPS:     rps,
			})
			mu.Unlock()
		}()
	}

	wg.Wait()
	return results
}

func fetchHTTP(client *http.Client, method, target string) (int, error) {
	req, err := http.NewRequest(method, target, nil)
	if err != nil {
		return 0, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}

// fetchHeadless performs a request using headless Chrome
func fetchHeadless(target string) (int, error) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	var code int
	err := chromedp.Run(ctx,
		chromedp.Navigate(target),
		chromedp.WaitReady("body", chromedp.ByQuery),
	)

	if err != nil {
		return 0, err
	}
	code = 200

	return code, nil
}
