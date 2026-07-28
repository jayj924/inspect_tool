package main

import (
	"context"
)

func runjob(config Config, ctx context.Context) {
	servers := config.Servers
	thresholds := config.Thresholds

	allReuslts := run(ctx, servers, thresholds)

	handresult(allReuslts, config.Notification)

}
