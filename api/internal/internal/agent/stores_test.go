package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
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
	assert.NotNil(t, ports.ClaimCancellations)
}

func TestAgentStores_ACancelledKeyIsStillKnownAfterAReopen(t *testing.T) {
	env := testEnv(t)
	cancelled := domainagent.ClaimCancellation{Thread: "t1", Owner: "tracker", Key: "run-1"}
	first := openSteps(t, env, beforeAgent()).Layers
	var before engineagent.Ports
	require.NoError(t, agentStores(first, &before))
	require.NoError(t, before.ClaimCancellations.Save(t.Context(), cancelled))
	var after engineagent.Ports

	require.NoError(t, agentStores(openSteps(t, env, beforeAgent()).Layers, &after))

	found, err := after.ClaimCancellations.FindByKey(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, &cancelled, found)
}
