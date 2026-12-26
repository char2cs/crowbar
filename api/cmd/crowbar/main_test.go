package main

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCLIHelp(
	t *testing.T,
) {
	cmd := exec.CommandContext(t.Context(), "go", "run", ".", "--help")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("output: %s", out)
	}
	if len(out) == 0 {
		t.Fatal("expected help output, got nothing")
	}
}

func TestRootCarriesTheExtCommand(t *testing.T) {
	found, _, err := newRootCmd().Find([]string{"ext", "install"})

	require.NoError(t, err)
	assert.Equal(t, "install", found.Name())
}
