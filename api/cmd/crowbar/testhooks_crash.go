//go:build testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal/option"
)

func newHookCrash() hookCrash {
	return &crashPort{}
}

func crashOptions(
	crash hookCrash,
) []option.Option {
	return []option.Option{option.WithExtensionCrash(crash.bind)}
}
