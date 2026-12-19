//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal"
)

func newHookStats() hookStats {
	return nil
}

func statsOptions(
	_ hookStats,
) []internal.Option {
	return nil
}
