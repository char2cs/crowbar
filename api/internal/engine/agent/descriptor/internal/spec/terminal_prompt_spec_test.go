package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestTerminalPromptSpec_DecodesTheDeclaredShape(t *testing.T) {
	descriptor := decodeDescriptor(t, `
terminal_prompts:
  - kind: workspace_trust
    needle: "Do you trust"
    cursor: ">"
    down: "\u001b[B"
    up: "\u001b[A"
    answers:
      - { id: yes, label: Yes, keys: "1", option: "1. Yes" }
`)

	require.Len(t, descriptor.TerminalPrompts, 1)
	prompt := descriptor.TerminalPrompts[0]
	assert.Equal(t, spec.TerminalPromptTrust, prompt.Kind)
	assert.Equal(t, "Do you trust", prompt.Needle)
	require.Len(t, prompt.Answers, 1)
	assert.Equal(t, "yes", prompt.Answers[0].ID)
	assert.Equal(t, "1. Yes", prompt.Answers[0].Option)
}

func TestKnownTerminalPromptKind(t *testing.T) {
	assert.True(t, spec.KnownTerminalPromptKind(spec.TerminalPromptTrust))
	assert.False(t, spec.KnownTerminalPromptKind("other"))
}
