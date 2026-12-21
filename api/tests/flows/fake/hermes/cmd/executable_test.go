package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExecutableNamesTheRunningBinary(t *testing.T) {
	want, err := os.Executable()
	require.NoError(t, err)
	require.Equal(t, want, executable())
}
