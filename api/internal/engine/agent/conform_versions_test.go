package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestConformVersions_UndeclaredRangeAcceptsAny(t *testing.T) {
	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, claude))
	require.NoError(t, err)

	require.NoError(t, runtime.Versions.CheckVersion("99.0.0"))
	require.NoError(t, runtime.Versions.CheckVersion(""))
}
