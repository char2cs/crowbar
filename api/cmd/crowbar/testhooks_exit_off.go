//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal/option"
)

func newHookExit() hookExit {
	return nil
}

func commitOptions(
	_ hookExit,
) []option.Option {
	return nil
}
