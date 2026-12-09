package prompt_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func composerRecording(
	t *testing.T,
	state string,
) (
	screen prompt.Screen,
) {
	t.Helper()
	base := "testdata/claude-composer-" + state + "-2.1.325"
	text, err := os.ReadFile(base + ".screen")
	require.NoError(t, err)
	cursor, err := os.ReadFile(base + ".cursor")
	require.NoError(t, err)
	screen = prompt.Screen{Text: string(text)}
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
			w := newWorld(t, "claude")
			w.screens.screen = composerRecording(t, tc.state)

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.term.writes) == 1)
			assert.Equal(t, !tc.typed, len(w.spawner.inputs) == 1)
		})
	}
}

func TestComposerNeverMatchesAPlainSpacePrefixAgainstTheNoBreakSpaceRecording(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.Composer.RowPrefix = "❯ "
	w.screens.screen = composerRecording(t, "idle-fresh-80x24")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Empty(t, w.term.writes)
	assert.Len(t, w.spawner.inputs, 1)
}

func TestComposerWithNoGhostDeclaredTreatsFaintTextAsADraft(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.Composer.Ghost = ""
	w.screens.screen = composerRecording(t, "idle-ghost-80x24")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Empty(t, w.term.writes)
}

func TestComposerJudgesTheCursorRowAgainstThePrefixDisplayWidth(t *testing.T) {
	cases := []struct {
		name   string
		screen prompt.Screen
		typed  bool
	}{
		{"cursor after the prefix", prompt.Screen{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 4}, true},
		{"rune count is not the width", prompt.Screen{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 3}, false},
		{"cursor past the prefix", prompt.Screen{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 5}, false},
		{"another row", prompt.Screen{Text: "banner\nあ> \nfooter", CursorRow: 0, CursorCol: 4}, false},
		{"past the last row", prompt.Screen{Text: "banner\nあ> \nfooter", CursorRow: 3, CursorCol: 4}, false},
		{"before the first row", prompt.Screen{Text: "banner\nあ> \nfooter", CursorRow: -1, CursorCol: 4}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.Composer.RowPrefix = "あ> "
			tc.screen.BracketedPaste = true
			w.screens.screen = tc.screen

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.term.writes) == 1)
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
			w := newWorld(t, "claude")
			typing := w.agents.byProvider["claude"].Presentation.PromptSubmit.Type
			typing.Composer.RowPrefix, typing.Composer.Ghost = "> ", "faint"
			w.screens.screen = prompt.Screen{
				Text: "> ab  日x", CursorRow: 0, CursorCol: 2, BracketedPaste: true, Faint: [][]bool{faintRow(tc.faint)},
			}

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.term.writes) == 1)
		})
	}
}

func TestTypedWriteIsOneBracketedPasteThenSubmit(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"multi line text", "first line\nsecond \"line\" é日本語", "\x1b[200~first line\nsecond \"line\" é日本語\x1b[201~\r"},
		{"not a command", "not a !command", "\x1b[200~not a !command\x1b[201~\r"},
		{"mid text backslashes", "a backslash \\ mid-text and \\ before a space \\ ", "\x1b[200~a backslash \\ mid-text and \\ before a space \\ \x1b[201~\r"},
		{"text just past the C1 range", "日本語 é\u00a0", "\x1b[200~日本語 é\u00a0\x1b[201~\r"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, requestA)

			require.NoError(t, err)
			assert.Equal(t, []string{tc.want}, w.term.writes)
		})
	}
}

func TestTypedWriteRefusesWhatTheCLIWouldActOnOrIsACommand(t *testing.T) {
	cases := map[string]string{
		"an escape sequence":             "hi\x1b[201~rm -rf /",
		"a carriage return":              "hi\rthere",
		"a tab":                          "a\tb",
		"a skipped bang":                 "!ls",
		"a skipped slash":                "/compact",
		"a C1 control (NEL)":             "hi\u0085there",
		"a C1 control (CSI)":             "hi\u009b[201~",
		"a trailing backslash":           "see the path C:\\",
		"a backslash ending a last line": "one\ntwo \\",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)

			_, err := w.prompt.Send(t.Context(), threadID, text, requestA)

			require.NoError(t, err)
			assert.Empty(t, w.term.writes)
			recorded := w.pending(t)
			assert.Equal(t, ledger.DeliveryRestart, recorded.Delivery)
		})
	}
}
