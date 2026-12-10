package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTerminalWaits_AThreadNeverWaitingHasNoWait(t *testing.T) {
	w := newWorld(t)

	got := agent.NewTerminalWaits(w.agent).TerminalWait("t1")

	assert.Equal(t, domain.AgentTerminalWait{}, got)
}
