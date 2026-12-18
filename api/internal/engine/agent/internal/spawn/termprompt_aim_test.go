package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const aimingPrompts = "terminal_prompts:\n" +
	"  - kind: workspace_trust\n    needle: 'I trust this folder'\n    cursor: '❯'\n    down: D\n    up: U\n" +
	"    answers:\n      - { id: accept, label: Trust, option: 'Yes, I trust this folder', keys: \"\\r\" }\n"

func answerKeys(
	prompt terminal.Prompt,
) (
	keys []string,
) {
	for _, answer := range prompt.Answers {
		keys = append(keys, answer.Keys)
	}
	return keys
}

func TestMatchTerminalPrompt_AimsAnOptionAnswerFromTheCursorsRow(t *testing.T) {
	tests := []struct {
		name   string
		screen string
		want   []string
	}{
		{name: "preselected", screen: claudeTrustScreen, want: []string{"\r"}},
		{name: "option below the cursor", screen: "❯ No, exit\n  Yes, I trust this folder", want: []string{"D\r"}},
		{name: "option above the cursor", screen: "  Yes, I trust this folder\n  Maybe\n❯ No, exit", want: []string{"UU\r"}},
		{name: "no cursor row", screen: "  No, exit\n  Yes, I trust this folder"},
		{name: "two cursor rows", screen: "❯ No, exit\n❯ Yes, I trust this folder"},
		{name: "option shown twice", screen: "❯ Yes, I trust this folder\n  Yes, I trust this folder"},
		{name: "option missing", screen: "❯ I trust this folder\n  No, exit"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, matched := spawn.MatchTerminalPrompt(probe(t, aimingPrompts), tc.screen)

			require.True(t, matched)
			assert.Equal(t, tc.want, answerKeys(got))
		})
	}
}
