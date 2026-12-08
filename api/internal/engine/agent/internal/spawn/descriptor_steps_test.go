package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const promptSubmitProbe = "presentation:\n  prompt_submit:\n    fresh:\n      - pass_arg: { positional: '{message}' }\n" +
	"    resume:\n      - pass_arg: { positional: 'resumed {message}' }\n"

func TestFreshPromptSteps_AreDefensiveCopies(t *testing.T) {
	d := probe(t, promptSubmitProbe)
	steps, ok := spawn.FreshPromptSteps(d)
	require.True(t, ok)
	require.Len(t, steps, 1)
	steps[0].Args["positional"] = "MUTATED"

	again, ok := spawn.FreshPromptSteps(d)

	require.True(t, ok)
	assert.Equal(t, "{message}", again[0].Args["positional"])
	assert.Equal(t, "pass_arg", again[0].Verb)
}

func TestResumePromptSteps_AreDefensiveCopies(t *testing.T) {
	d := probe(t, promptSubmitProbe)
	steps, ok := spawn.ResumePromptSteps(d)
	require.True(t, ok)
	require.Len(t, steps, 1)
	steps[0].Args["positional"] = "MUTATED"

	again, ok := spawn.ResumePromptSteps(d)

	require.True(t, ok)
	assert.Equal(t, "resumed {message}", again[0].Args["positional"])
	assert.Equal(t, "pass_arg", again[0].Verb)
}
