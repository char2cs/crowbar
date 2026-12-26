package invocation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProcessEnvironment(t *testing.T) {
	t.Setenv("FAKE_FORGE_PROBE", "present")
	env := ProcessEnvironment()
	value, set := env.Lookup("FAKE_FORGE_PROBE")
	require.True(t, set)
	require.Equal(t, "present", value)
	require.NotEmpty(t, env.Name)
	require.NotEmpty(t, env.Home)
	require.NotNil(t, env.Stdout)
	require.NotNil(t, env.Stderr)
}
