package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptTraits_ReadTheProvidersPromptPresentation(t *testing.T) {
	w := newWorld(t)
	d, err := agent.StagesOf(w.agent).Descriptors.Get(t.Context(), claude, nil)
	require.NoError(t, err)
	traits := agent.NewPromptTraits(d)

	chars, _ := traits.PromptLeadingSigils()

	assert.True(t, traits.PromptIsCommand("/compact"))
	assert.False(t, traits.PromptIsCommand("hello"))
	assert.NotEmpty(t, chars)
	assert.False(t, traits.MatchInjectedPrompt("hello"))
}
