package main

import (
	"context"
	"testing"
)

func TestSleepReturnsWhenCancelled(t *testing.T) {
	tests := []struct {
		name string
		ms   int
	}{
		{name: "long sleep is cut short", ms: 3600000},
		{name: "zero", ms: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			Sleep(ctx, tc.ms)
		})
	}
}
