package expression_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestPromptPattern_ReadsItsValueOutOfThePrompt(t *testing.T) {
	descriptor := decodeDescriptor(t, `
injected_prompts:
  - kind: subagent_result
    needle: "<agent-message"
    scope_id: { pattern: 'from="(?P<v>[^"]+)"' }
`)

	prompt := descriptor.InjectedPrompts[0]
	assert.Equal(t, "a-1", prompt.ScopeID.Find(`<agent-message from="a-1">done</agent-message>`))
	assert.Empty(t, prompt.ScopeID.Find("no sender"))
	assert.Empty(t, prompt.Result.Find("anything"))
}

func TestPromptPattern_RejectsAPatternThatDoesNotLoad(t *testing.T) {
	testCases := []struct {
		name    string
		pattern string
	}{
		{"no value group", "no group"},
		{"invalid syntax", "(?P<v>"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var descriptor spec.Descriptor
			document := "injected_prompts:\n  - scope_id: { pattern: '" + testCase.pattern + "' }\n"

			require.Error(t, yaml.Unmarshal([]byte(document), &descriptor))
		})
	}
}
