package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAgentStores_OpensEveryRowStore(t *testing.T) {
	built := openSteps(t, testEnv(t), beforeAgent()).Layers
	var ports engineagent.Ports

	require.NoError(t, agentStores(built, &ports))

	assert.NotNil(t, ports.ProviderPreferences)
	assert.NotNil(t, ports.ManifestFetch)
	assert.NotNil(t, ports.PermissionDefaults)
	assert.NotNil(t, ports.ChatTelemetry)
}
