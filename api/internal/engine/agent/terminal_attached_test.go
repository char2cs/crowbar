package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTerminalAttached_ARunnerWithoutATerminalViewHasNoSession(t *testing.T) {
	w := newWorld(t)

	session, ok := agent.NewTerminalAttached(w.agent).TerminalSession("r1")

	assert.False(t, ok)
	assert.Empty(t, session)
}
