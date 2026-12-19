//go:build testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal"
)

func newHookCrash() hookCrash {
	return &crashPort{}
}

func crashOptions(
	crash hookCrash,
) []internal.Option {
	return []internal.Option{internal.WithExtensionCrash(crash.bind)}
}
