package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptInterrupts_ARunnerWithNoInterruptGestureIsNotInterrupted(t *testing.T) {
	w := newWorld(t)
	interrupts := agent.NewPromptInterrupts(w.agent)

	interrupted := interrupts.Interrupt(t.Context(), model.Runner{ID: "r1", ProviderID: "no-such-provider"})

	assert.False(t, interrupted)
}
