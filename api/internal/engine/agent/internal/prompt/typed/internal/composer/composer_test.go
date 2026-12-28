package composer_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func claude(
	t *testing.T,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)
	return d
}

func faintRow(
	mask string,
) (
	row []bool,
) {
	row = make([]bool, len(mask))
	for i := range mask {
		row[i] = mask[i] == 'f'
	}
	return row
}

func recording(
	t *testing.T,
	state string,
) (
	screen terminal.ScreenState,
) {
	t.Helper()
	base := filepath.Join("..", "..", "..", "testdata", "claude-composer-") + state + "-2.1.325"
	text, err := os.ReadFile(base + ".screen")
	require.NoError(t, err)
	cursor, err := os.ReadFile(base + ".cursor")
	require.NoError(t, err)
	screen = terminal.ScreenState{Text: string(text)}
	_, err = fmt.Sscanf(string(cursor), "%d %d %t", &screen.CursorRow, &screen.CursorCol, &screen.BracketedPaste)
	require.NoError(t, err)
	mask, err := os.ReadFile(base + ".faint")
	if errors.Is(err, os.ErrNotExist) {
		return screen
	}
	require.NoError(t, err)
	for _, row := range strings.Split(string(mask), "\n") {
		screen.Faint = append(screen.Faint, faintRow(row))
	}
	return screen
}

func TestEmpty_ReadsEachRecordedClaudeScreen(t *testing.T) {
	cases := []struct {
		state string
		empty bool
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
			assert.Equal(t, tc.empty, composer.Empty(claude(t), recording(t, tc.state)))
		})
	}
}

func TestDrafted_ReadsEachRecordedClaudeScreen(t *testing.T) {
	cases := []struct {
		state   string
		drafted bool
		shown   bool
	}{
		{"idle-fresh-80x24", false, true},
		{"idle-ghost-120x40", false, true},
		{"midturn-80x24", false, true},
		{"draft-80x24", true, true},
		{"draft-home-120x40", true, true},
		{"ghost-draft-home-80x24", true, true},
		{"paste-escaped-bang-80x24", true, true},
		{"paste-multiline-80x24", true, true},
		{"slash-typed-80x24", true, true},
		{"help-dialog-80x24", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			screen := recording(t, tc.state)

			assert.Equal(t, tc.drafted, composer.Drafted(claude(t), screen))
			assert.Equal(t, tc.shown, composer.Shown(claude(t), screen))
		})
	}
}

func TestDrafted_FollowsTheInputLineUpFromTheCursor(t *testing.T) {
	cases := []struct {
		name    string
		text    string
		row     int
		drafted bool
	}{
		{"a command and its closing new line", "out\n❯\u00a0/context\n", 2, true},
		{"a blank line inside the text", "❯\u00a0one\n\n  three", 2, true},
		{"only blank lines", "❯\u00a0\n", 1, false},
		{"a cursor below another row", "❯\u00a0one\n----\n  status", 2, false},
		{"a cursor past the last row", "❯\u00a0", 4, false},
		{"no input line at all", "  1. Yes\n  2. No", 1, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			screen := terminal.ScreenState{Text: tc.text, CursorRow: tc.row, CursorCol: 2, BracketedPaste: true}

			assert.Equal(t, tc.drafted, composer.Drafted(claude(t), screen))
		})
	}
}

func TestAtWork_ReadsTheMarkerBelowTheInputLineOnly(t *testing.T) {
	const marker = "  auto mode on · esc to interrupt"
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"working", "answer\n❯\u00a0\n----\n" + marker, true},
		{"idle", "answer\n❯\u00a0\n----\n  auto mode on", false},
		{"someone wrote about it", marker + "\n❯\u00a0\n----\n  auto mode on", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			screen := terminal.ScreenState{Text: tc.text, CursorRow: 1, CursorCol: 2}

			assert.Equal(t, tc.want, composer.AtWork(claude(t), screen))
			assert.False(t, composer.AtWork(&mapping.AliasDescriptor{}, screen))
		})
	}
}

func TestFree_NeedsATerminalThatTakesAPaste(t *testing.T) {
	screen := recording(t, "idle-fresh-80x24")
	assert.True(t, composer.Free(claude(t), screen))

	screen.BracketedPaste = false

	assert.False(t, composer.Free(claude(t), screen))
}

func TestEmpty_NeverMatchesAPlainSpacePrefixAgainstTheNoBreakSpaceRecording(t *testing.T) {
	d := claude(t)
	d.Presentation.PromptSubmit.Type.Composer.RowPrefix = "❯ "

	assert.False(t, composer.Empty(d, recording(t, "idle-fresh-80x24")))
}

func TestEmpty_WithNoGhostDeclaredTreatsFaintTextAsADraft(t *testing.T) {
	d := claude(t)
	d.Presentation.PromptSubmit.Type.Composer.Ghost = ""

	assert.False(t, composer.Empty(d, recording(t, "idle-ghost-80x24")))
}

func TestEmpty_JudgesTheCursorRowAgainstThePrefixDisplayWidth(t *testing.T) {
	cases := []struct {
		name   string
		screen terminal.ScreenState
		empty  bool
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
			d := claude(t)
			d.Presentation.PromptSubmit.Type.Composer.RowPrefix = "あ> "

			assert.Equal(t, tc.empty, composer.Empty(d, tc.screen))
		})
	}
}

func TestEmpty_TextAfterTheCursorMustAllBeFaint(t *testing.T) {
	cases := []struct {
		name  string
		faint string
		empty bool
	}{
		{"a cell after a wide glyph is still a cell", "..ff..ff.", false},
		{"one plain letter is a draft", "..f..fff", false},
		{"blanks need not be faint", "..ff..fff", true},
		{"a cell past the mask is not faint", "..ff", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := claude(t)
			composing := &d.Presentation.PromptSubmit.Type.Composer
			composing.RowPrefix, composing.Ghost = "> ", "faint"

			got := composer.Empty(d, terminal.ScreenState{
				Text: "> ab  日x", CursorRow: 0, CursorCol: 2, BracketedPaste: true, Faint: [][]bool{faintRow(tc.faint)},
			})

			assert.Equal(t, tc.empty, got)
		})
	}
}
