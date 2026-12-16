//go:build testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCrashOptions_InstallTheCrashPort(
	t *testing.T,
) {
	crash := newHookCrash()
	require.NotNil(t, crash)
	assert.Len(t, crashOptions(crash), 1)
}
