package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "gateway" {
		os.Exit(execute())
	}
	os.Exit(m.Run())
}

func TestExecuteFailsWithoutAScript(t *testing.T) {
	t.Setenv("CROWBAR_FAKE_SCRIPT", "")
	require.Equal(t, 2, execute())
}
