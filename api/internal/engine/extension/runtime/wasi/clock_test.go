package wasi

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/partite-ai/wacogo"
)

const (
	subscribeDuration = "subscribe-duration"
	pollableBlock     = "[method]pollable.block"
	nanosPerResolve   = 1
)

type subscribeCase struct {
	name        string
	wait        time.Duration
	deadline    time.Duration
	wantErr     error
	wantElapsed time.Duration
}

func newTestClock(
	ctx context.Context,
	t *testing.T,
) (
	ioLink *ioProvider,
	clock *clockProvider,
) {
	t.Helper()
	engine := newTestEngine(ctx, t)
	ioLink, err := newIoProvider(ctx, engine)
	if err != nil {
		t.Fatalf("newIoProvider: %v", err)
	}
	clock, err = newClockProvider(ctx, engine, ioLink)
	if err != nil {
		t.Fatalf("newClockProvider: %v", err)
	}
	t.Cleanup(func() { closeAll(ctx, t, clock, ioLink) })
	return ioLink, clock
}

func verifySubscribe(
	t *testing.T,
	tt subscribeCase,
) {
	t.Helper()
	ctx := context.Background()
	ioLink, clock := newTestClock(ctx, t)
	subscribe := clock.monotonic.Core().ExportedFunc(subscribeDuration)
	results, err := subscribe.Call(ctx, wacogo.ValU64(tt.wait.Nanoseconds()))
	if err != nil {
		t.Fatalf("subscribe-duration: %v", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, tt.deadline)
	defer cancel()
	start := time.Now()
	block := ioLink.poll.Core().ExportedFunc(pollableBlock)
	_, err = block.Call(callCtx, results[0])
	if !errors.Is(err, tt.wantErr) {
		t.Fatalf("block error = %v, want %v", err, tt.wantErr)
	}
	if elapsed := time.Since(start); elapsed != tt.wantElapsed {
		t.Fatalf("elapsed = %v, want %v", elapsed, tt.wantElapsed)
	}
}

func checkSubscribe(
	t *testing.T,
	tt subscribeCase,
) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) { verifySubscribe(t, tt) })
}

func TestWasiClockSubscribeDuration(t *testing.T) {
	tests := []subscribeCase{
		{
			name:        "blocks for the whole duration",
			wait:        150 * time.Millisecond,
			deadline:    time.Second,
			wantElapsed: 150 * time.Millisecond,
		},
		{
			name:        "call deadline ends the wait early",
			wait:        time.Minute,
			deadline:    50 * time.Millisecond,
			wantErr:     context.DeadlineExceeded,
			wantElapsed: 50 * time.Millisecond,
		},
		{
			name:     "zero duration is ready at once",
			deadline: time.Second,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkSubscribe(t, tt) })
	}
}

func TestWasiClockResolution(t *testing.T) {
	ctx := context.Background()
	_, clock := newTestClock(ctx, t)
	results, err := clock.monotonic.Core().ExportedFunc("resolution").Call(ctx)
	if err != nil {
		t.Fatalf("resolution: %v", err)
	}
	if got := firstResult[wacogo.ValU64](t, results); got != nanosPerResolve {
		t.Fatalf("resolution = %d, want %d", got, nanosPerResolve)
	}
	const wantImports = 1
	if got := len(clock.Imports()); got != wantImports {
		t.Fatalf("len(Imports) = %d, want %d", got, wantImports)
	}
}
