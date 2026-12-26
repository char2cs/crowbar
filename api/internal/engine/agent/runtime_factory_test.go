package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestNewRuntimeFactory_BuildsARuntimeForAShippedProvider(t *testing.T) {
	d, err := descriptor.New("").Get(t.Context(), claude, nil)
	require.NoError(t, err)

	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), d)

	require.NoError(t, err)
	assert.NotNil(t, runtime.Spawner)
}
