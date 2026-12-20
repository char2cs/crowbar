//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal/option"
)

func newHookStats() hookStats {
	return nil
}

func statsOptions(
	_ hookStats,
) []option.Option {
	return nil
}
