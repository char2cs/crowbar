package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptAttached_ARunnerWithoutATerminalViewIsNotAttached(t *testing.T) {
	w := newWorld(t)

	assert.False(t, agent.NewPromptAttached(w.agent).Attached("r1"))
}
