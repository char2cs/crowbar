package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptBasics_InjectionsAndSigilsStartEmpty(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	remainder, found := stages.Injections.ConsumeInjectedPrefix("r1", "text")

	assert.False(t, found)
	assert.Equal(t, "text", remainder)
	assert.Equal(t, "text", stages.Sigils.Guard(nil, "", "r1", "text"))
	assert.False(t, stages.Desk.Holds("ask-1"))
}
