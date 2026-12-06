package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProcessEnvironment(t *testing.T) {
	t.Setenv("FAKE_CLAUDE_PROBE", "present")
	env := processEnvironment()
	value, set := env.Lookup("FAKE_CLAUDE_PROBE")
	require.True(t, set)
	require.Equal(t, "present", value)
	require.NotEmpty(t, env.Cwd)
	require.NotNil(t, env.Stdin)
	require.NotNil(t, env.Stdout)
	require.NotNil(t, env.Sleeper)
}
