//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal"
)

func newHookCrash() hookCrash {
	return nil
}

func crashOptions(
	_ hookCrash,
) []internal.Option {
	return nil
}
