//go:build testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal"
)

func newHookClock() hookClock {
	return newManualClock()
}

func clockOptions(
	clock hookClock,
) []internal.Option {
	return []internal.Option{internal.WithClock(clock, clock)}
}
