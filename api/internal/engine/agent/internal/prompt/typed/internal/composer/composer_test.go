package composer_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestComposerReadsEachRecordedClaudeScreen(t *testing.T) {
	cases := []struct {
		state string
		typed bool
	}{
		{"idle-fresh-80x24", true},
		{"idle-fresh-120x40", true},
		{"idle-ghost-80x24", true},
		{"idle-ghost-120x40", true},
		{"midturn-80x24", true},
		{"draft-80x24", false},
		{"draft-120x40", false},
		{"draft-home-80x24", false},
		{"draft-home-120x40", false},
		{"ghost-draft-home-80x24", false},
		{"help-dialog-80x24", false},
		{"paste-bang-80x24", false},
		{"paste-escaped-bang-80x24", false},
		{"paste-multiline-80x24", false},
		{"slash-typed-80x24", false},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Screens.State = world.Recording(t, tc.state)

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.Term.Writes) == 1)
			assert.Equal(t, !tc.typed, len(w.Spawner.Inputs) == 1)
		})
	}
}

func TestComposerNeverMatchesAPlainSpacePrefixAgainstTheNoBreakSpaceRecording(t *testing.T) {
	w := world.New(t, "claude")
	w.Agents.ByProvider["claude"].Presentation.PromptSubmit.Type.Composer.RowPrefix = "❯ "
	w.Screens.State = world.Recording(t, "idle-fresh-80x24")

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Empty(t, w.Term.Writes)
	assert.Len(t, w.Spawner.Inputs, 1)
}

func TestComposerWithNoGhostDeclaredTreatsFaintTextAsADraft(t *testing.T) {
	w := world.New(t, "claude")
	w.Agents.ByProvider["claude"].Presentation.PromptSubmit.Type.Composer.Ghost = ""
	w.Screens.State = world.Recording(t, "idle-ghost-80x24")

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Empty(t, w.Term.Writes)
}

func TestComposerJudgesTheCursorRowAgainstThePrefixDisplayWidth(t *testing.T) {
	cases := []struct {
		name   string
		screen terminal.ScreenState
		typed  bool
	}{
		{"cursor after the prefix", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 4}, true},
		{"rune count is not the width", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 3}, false},
		{"cursor past the prefix", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 5}, false},
		{"another row", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 0, CursorCol: 4}, false},
		{"past the last row", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 3, CursorCol: 4}, false},
		{"before the first row", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: -1, CursorCol: 4}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Agents.ByProvider["claude"].Presentation.PromptSubmit.Type.Composer.RowPrefix = "あ> "
			tc.screen.BracketedPaste = true
			w.Screens.State = tc.screen

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.Term.Writes) == 1)
		})
	}
}

func TestComposerTextAfterTheCursorMustAllBeFaint(t *testing.T) {
	cases := []struct {
		name  string
		faint string
		typed bool
	}{
		{"a cell after a wide glyph is still a cell", "..ff..ff.", false},
		{"one plain letter is a draft", "..f..fff", false},
		{"blanks need not be faint", "..ff..fff", true},
		{"a cell past the mask is not faint", "..ff", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			typing := w.Agents.ByProvider["claude"].Presentation.PromptSubmit.Type
			typing.Composer.RowPrefix, typing.Composer.Ghost = "> ", "faint"
			w.Screens.State = terminal.ScreenState{
				Text: "> ab  日x", CursorRow: 0, CursorCol: 2, BracketedPaste: true, Faint: [][]bool{world.FaintRow(tc.faint)},
			}

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.Term.Writes) == 1)
		})
	}
}
