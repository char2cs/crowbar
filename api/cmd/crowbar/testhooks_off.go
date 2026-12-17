//go:build !testhooks

package main

import (
	"context"
	"io"
)

func announceReady(
	_ context.Context,
	_ io.Writer,
	_ string,
	_ hookClock,
	_ hookExit,
	_ hookCrash,
	_ hookStats,
) error {
	return nil
}
