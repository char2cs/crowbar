package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTermwaitStage_AThreadNeverWaitingHasNoWait(t *testing.T) {
	w := newWorld(t)

	got := agent.StagesOf(w.agent).Termwait.Wait("t1")

	assert.Equal(t, domain.AgentTerminalWait{}, got)
}
