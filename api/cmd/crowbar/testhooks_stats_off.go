//go:build !testhooks

package main

import "github.com/char2cs/crowbar/api/internal"

func newHookLeases() hookLeases {
	return nil
}

func leaseOptions(
	_ hookLeases,
) []internal.Option {
	return nil
}
