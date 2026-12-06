package main

import (
	"context"
	"time"
)

type Sleeper func(
	ctx context.Context,
	ms int,
)

func Sleep(
	ctx context.Context,
	ms int,
) {
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}
