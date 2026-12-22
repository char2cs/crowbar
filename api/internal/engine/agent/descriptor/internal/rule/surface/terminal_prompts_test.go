package surface_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/terminal"
)

func TestApply_AcceptsDeclaredTerminalPrompts(t *testing.T) {
	d := valid()
	d.TerminalPrompts = []terminal.PromptSpec{
		{Kind: terminal.PromptTrust, Needle: "I trust this folder"},
		{Needle: "Enter to confirm"},
	}

	assert.NoError(t, rule.Apply(d))
}

func TestApply_RejectsAnUnknownTerminalPromptKind(t *testing.T) {
	d := valid()
	d.TerminalPrompts = []terminal.PromptSpec{{Kind: "worksapce_trust", Needle: "x"}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "unknown kind")
}

func TestApply_RejectsAContentFreeNeedle(t *testing.T) {
	d := valid()
	d.TerminalPrompts = []terminal.PromptSpec{{Needle: "· ⏎ ›"}}

	require.ErrorIs(t, rule.Apply(d), text.ErrInvalidDescriptor)
}

func TestApply_RejectsAnEmptyNeedle(t *testing.T) {
	d := valid()
	d.TerminalPrompts = []terminal.PromptSpec{{Kind: terminal.PromptTrust}}

	require.ErrorIs(t, rule.Apply(d), text.ErrInvalidDescriptor)
}

func TestApply_DeclaringNoTerminalPromptsIsValid(t *testing.T) {
	assert.NoError(t, rule.Apply(valid()))
}

func TestApply_RejectsAnIncompleteOrDuplicateTerminalPromptAnswer(t *testing.T) {
	for name, answers := range map[string][]terminal.PromptAnswerSpec{
		"missing keys":      {{ID: "accept", Label: "Trust"}},
		"duplicate id":      {{ID: "a", Label: "A", Keys: "\r"}, {ID: "a", Label: "B", Keys: "\r"}},
		"option, no cursor": {{ID: "a", Label: "A", Keys: "\r", Option: "Yes"}},
	} {
		d := valid()
		d.TerminalPrompts = []terminal.PromptSpec{{Needle: "x", Answers: answers}}

		require.ErrorIs(t, rule.Apply(d), text.ErrInvalidDescriptor, name)
	}
}
