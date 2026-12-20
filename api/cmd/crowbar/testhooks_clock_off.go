//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal/option"
)

func newHookClock() hookClock {
	return nil
}

func clockOptions(
	_ hookClock,
) []option.Option {
	return nil
}
