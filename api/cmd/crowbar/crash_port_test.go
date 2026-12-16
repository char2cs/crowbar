//go:build testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCrashPortRefusesBeforeTheHostRuns(
	t *testing.T,
) {
	err := (&crashPort{}).crash(t.Context(), "git")

	require.ErrorIs(t, err, errCrashUnbound)
}
