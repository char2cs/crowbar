package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExecuteFailsWithoutAScript(t *testing.T) {
	t.Setenv("CROWBAR_FAKE_SCRIPT", "")
	require.Equal(t, 2, execute())
}
