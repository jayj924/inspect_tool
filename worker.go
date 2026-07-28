package main

import (
	"context"
	"fmt"
	"sync"
)

func worker(ctx context.Context, id int, jobs <-chan server,
	results chan<- inspectResutls, thresholds Thresholds, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case server, ok := <-jobs:
			if !ok {
				return
			}
			info(fmt.Sprintf("worker %d 开始巡检服务器%s", id, server.Name))
			result := inspectserver(ctx, server, thresholds)
			results <- result
		case <-ctx.Done():
			info(fmt.Sprintf("worker %d 完成服务器%s的巡检,耗时：%v", id))
			return
		}

	}

}
