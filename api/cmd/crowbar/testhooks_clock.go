//go:build testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal/option"
)

func newHookClock() hookClock {
	return newManualClock()
}

func clockOptions(
	clock hookClock,
) []option.Option {
	return []option.Option{option.WithClock(clock, clock)}
}
