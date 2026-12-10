package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCapabilityStages_IsWiredIntoTheBuiltTree(t *testing.T) {
	w := newWorld(t)

	assert.NotNil(t, agent.StagesOf(w.agent).Capabilities)
}
