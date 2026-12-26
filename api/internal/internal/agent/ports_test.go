package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentCore_CarriesTheEnvironmentIntoThePorts(t *testing.T) {
	env := testEnv(t)
	built := openSteps(t, env, beforeAgent()).Layers

	ports, err := agentCore(env, built)

	require.NoError(t, err)
	assert.Equal(t, env.Home.Root(), ports.Home)
	assert.Equal(t, env.Address, ports.DaemonHost)
	assert.Equal(t, env.CrowbarBin, ports.CrowbarBin)
	assert.NotNil(t, ports.PromptTexts)
}
