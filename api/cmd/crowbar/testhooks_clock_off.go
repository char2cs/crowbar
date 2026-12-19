//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal"
)

func newHookClock() hookClock {
	return nil
}

func clockOptions(
	_ hookClock,
) []internal.Option {
	return nil
}
