package termscreen_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/termscreen"

	"github.com/stretchr/testify/assert"
)

func TestMatchTerminalPrompt_IgnoresCaseSpacingAndPunctuation(t *testing.T) {
	prompts := "terminal_prompts:\n  - { needle: 'Press Enter, to continue!' }\n"
	tests := []struct {
		name   string
		screen string
		want   bool
	}{
		{name: "same letters", screen: "press enter to continue", want: true},
		{name: "decorated", screen: "│ PRESS   ENTER  ·  TO CONTINUE │", want: true},
		{name: "digits count", screen: "press enter to continue 2", want: true},
		{name: "different words", screen: "press escape to cancel"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, matched := termscreen.MatchTerminalPrompt(probe(t, prompts), tc.screen)

			assert.Equal(t, tc.want, matched)
		})
	}
}
