package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"

	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAgentFolders_WiresEveryFolderPort(t *testing.T) {
	env := testEnv(t)
	built := openSteps(t, env, beforeAgent()).Layers
	var ports engineagent.Ports

	agentFolders(built, &ports)

	assert.NotNil(t, ports.Placement)
	assert.NotNil(t, ports.PlacementTree)
	assert.NotNil(t, ports.ThreadFolders)
	assert.NotNil(t, ports.OwnedFolders)
	assert.NotNil(t, ports.PlaceNames)
}
