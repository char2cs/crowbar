package expression_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestPromptMatch_AnchoredMatchesAtTheStartOnly(t *testing.T) {
	descriptor := decodeDescriptor(t, "injected_prompts:\n  - match: '^\\[BATCH \\d+ done'\n")
	match := descriptor.InjectedPrompts[0].Match

	assert.True(t, match.Anchored())
	assert.True(t, match.Matches("[BATCH 3 done\n- a1"))
	assert.False(t, match.Matches("see [BATCH 3 done"))
}

func TestPromptMatch_UnanchoredAndAbsent(t *testing.T) {
	descriptor := decodeDescriptor(t, "injected_prompts:\n  - match: 'done'\n  - needle: x\n")

	assert.False(t, descriptor.InjectedPrompts[0].Match.Anchored())
	assert.True(t, descriptor.InjectedPrompts[0].Match.Matches("all done"))
	assert.False(t, descriptor.InjectedPrompts[1].Match.Anchored())
	assert.False(t, descriptor.InjectedPrompts[1].Match.Matches("done"))
}

func TestPromptMatch_RejectsAnInvalidExpression(t *testing.T) {
	for name, document := range map[string]string{
		"an injected prompt":     "injected_prompts:\n  - match: '^('\n",
		"a CLI's activity shown": "presentation: {prompt_submit: {type: {composer: {at_work: {activity: '^('}}}}}\n",
	} {
		t.Run(name, func(t *testing.T) {
			var descriptor spec.Descriptor

			require.ErrorContains(t, yaml.Unmarshal([]byte(document), &descriptor), `"^("`)
		})
	}
}

func decodeDescriptor(
	t *testing.T,
	document string,
) (descriptor spec.Descriptor) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(document), &descriptor))
	return descriptor
}
