package main

import (
	"context"
	"fmt"
	"sync"
)

func run(ctx context.Context, servers []server, thresholds Thresholds) []inspectResutls {
	var wg sync.WaitGroup

	jobs := make(chan server, len(servers))
	results := make(chan inspectResutls, len(servers))

	workerCount := 3
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, thresholds, &wg)
	}

	for _, server := range servers {
		jobs <- server
	}

	close(jobs)
	go func() {
		wg.Wait()
		close(results)
	}()
	allReuslts := make([]inspectResutls, 0, len(servers))
	for result := range results {
		allReuslts = append(allReuslts, result)

		if result.Error != "" {
			Error(fmt.Sprintf("错误:%s", result.Error))
			continue
		}

	}
	return allReuslts
}
