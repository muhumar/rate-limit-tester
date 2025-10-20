package reporter

import (
	"fmt"
	"sort"
	"time"

	"github.com/muhumar/rate-limit-tester/internal/runner"
)

func Summarize(results []runner.Result) {
	if len(results) == 0 {
		fmt.Println("No results recorded.")
		return
	}

	stepStats := map[int][]runner.Result{}
	for _, r := range results {
		stepStats[r.RPS] = append(stepStats[r.RPS], r)
	}

	rpsKeys := make([]int, 0, len(stepStats))
	for k := range stepStats {
		rpsKeys = append(rpsKeys, k)
	}
	sort.Ints(rpsKeys)

	fmt.Println("===============================================")
	fmt.Println("RPS | Avg Latency | 2xx | 4xx | 5xx | Errors")
	fmt.Println("----|--------------|-----|-----|-----|--------")

	for _, rps := range rpsKeys {
		stats := stepStats[rps]
		var totalLat time.Duration
		count2xx, count4xx, count5xx, errCount := 0, 0, 0, 0

		for _, r := range stats {
			totalLat += r.Latency
			if r.Error != nil {
				errCount++
				continue
			}
			if r.Code >= 200 && r.Code < 300 {
				count2xx++
			} else if r.Code >= 400 && r.Code < 500 {
				count4xx++
			} else if r.Code >= 500 {
				count5xx++
			}
		}

		avgLat := totalLat / time.Duration(len(stats))
		fmt.Printf("%3d | %10v | %3d | %3d | %3d | %3d\n",
			rps, avgLat, count2xx, count4xx, count5xx, errCount)
	}

	fmt.Println("===============================================")
	fmt.Println("Test complete.")
}
