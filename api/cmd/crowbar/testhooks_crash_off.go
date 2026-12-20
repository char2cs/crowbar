//go:build !testhooks

package main

import (
	"github.com/char2cs/crowbar/api/internal/option"
)

func newHookCrash() hookCrash {
	return nil
}

func crashOptions(
	_ hookCrash,
) []option.Option {
	return nil
}
