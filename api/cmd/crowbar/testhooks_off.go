//go:build !testhooks

package main

import "io"

func announceReady(
	_ io.Writer,
	_ string,
) error {
	return nil
}
