package main

import (
	"context"
	"time"
)

func RunScheduler(
	ctx context.Context,
	config Config,
) {

	ticker := time.NewTicker(
		5 * time.Minute,
	)

	defer ticker.Stop()

	for {

		runjob(config, ctx)

		select {

		case <-ticker.C:

			continue

		case <-ctx.Done():

			info("收到退出信号，程序停止")

			return

		}

	}

}
