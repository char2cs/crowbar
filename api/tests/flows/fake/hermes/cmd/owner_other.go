//go:build !linux

package main

import "context"

func untilOwnerExits(
	ctx context.Context,
	_ int,
) (
	context.Context,
	context.CancelFunc,
) {
	return context.WithCancel(ctx)
}
