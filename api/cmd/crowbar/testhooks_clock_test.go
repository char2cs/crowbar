//go:build testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClockOptions_InstallTheHookClock(
	t *testing.T,
) {
	clock := newHookClock()
	require.NotNil(t, clock)
	assert.Len(t, clockOptions(clock), 1)
}
