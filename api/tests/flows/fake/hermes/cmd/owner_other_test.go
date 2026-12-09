//go:build !linux

package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUntilOwnerExitsOnlyFollowsTheParentContext(t *testing.T) {
	parent, stop := context.WithCancel(context.Background())
	ctx, cancel := untilOwnerExits(parent, 1)
	defer cancel()
	require.NoError(t, ctx.Err())

	stop()

	require.Error(t, ctx.Err())
}
