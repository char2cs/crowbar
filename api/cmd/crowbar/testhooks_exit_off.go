//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal"
)

func newHookExit() hookExit {
	return nil
}

func commitOptions(
	_ hookExit,
) []internal.Option {
	return nil
}
