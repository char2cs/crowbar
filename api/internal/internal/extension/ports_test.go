package extension

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtensionPorts_CarryTheHomeAndTheBoundLayers(t *testing.T) {
	env := testEnv(t)
	built := openSteps(t, env, beforeExtension()).Layers

	ports, storage, err := extensionPorts(env, built)

	require.NoError(t, err)
	assert.NotNil(t, storage)
	assert.Equal(t, env.Home.Root(), ports.Home)
	assert.NotNil(t, ports.Threads.Reader)
	assert.NotNil(t, ports.Operations.Starter)
}
