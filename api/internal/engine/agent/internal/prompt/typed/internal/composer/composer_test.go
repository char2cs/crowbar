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

	"github.com/charmbracelet/x/vt"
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

func TestAtRest_ReadsTheMarkerBelowTheInputLineOnly(t *testing.T) {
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

			assert.Equal(t, tc.want, !composer.AtRest(claude(t), screen))
			assert.True(t, composer.AtRest(&mapping.AliasDescriptor{}, screen))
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

const working = " · esc to interrupt"

type drawn struct {
	cols, rows int
	lines      []string
	input      int
}

func working80(
	t *testing.T,
) drawn {
	t.Helper()
	return atWork(t, "midturn-80x24", 80, 24, "  ⏵⏵ auto mode on")
}

func atWork(
	t *testing.T,
	state string,
	cols int,
	rows int,
	footer string,
) drawn {
	t.Helper()
	screen := recording(t, state)
	lines := strings.Split(strings.TrimRight(screen.Text, "\n"), "\n")
	lines[len(lines)-1] = footer + working
	return drawn{cols: cols, rows: rows, lines: lines, input: screen.CursorRow}
}

func (d drawn) grown() drawn {
	lines := append([]string{}, d.lines[1:d.input-1]...)
	lines = append(lines, "⏺ one more line")
	return drawn{cols: d.cols, rows: d.rows, lines: append(lines, d.lines[d.input-1:]...), input: d.input}
}

func (d drawn) back() string {
	return fmt.Sprintf("\x1b[%dA\r\x1b[2C", len(d.lines)-1-d.input)
}

func (d drawn) down() string {
	return fmt.Sprintf("\x1b[%dB", len(d.lines)-1-d.input)
}

func (d drawn) first() string {
	return "\x1b[?2004h\x1b[H" + strings.Join(d.lines, "\r\n") + d.back()
}

func (d drawn) erasedUpwards(
	next drawn,
) string {
	erased := strings.Repeat("\x1b[2K\x1b[1A", len(d.lines)-1) + "\x1b[2K\r"
	return d.down() + erased + strings.Join(next.lines, "\r\n") + next.back()
}

func (d drawn) clearedBelow(
	next drawn,
) string {
	return "\x1b[H\x1b[J" + strings.Join(next.lines, "\r\n") + next.back()
}

func (d drawn) lineByLine(
	next drawn,
) string {
	return "\x1b[H\x1b[2K" + strings.Join(next.lines, "\r\n\x1b[2K") + next.back()
}

func (d drawn) overwritten(
	next drawn,
) string {
	return "\x1b[H" + strings.Join(next.lines, "\x1b[K\r\n") + "\x1b[K" + next.back()
}

func (d drawn) footerOnly(
	next drawn,
) string {
	return "\x1b7" + d.down() + "\r\x1b[2K" + next.lines[len(next.lines)-1] + "\x1b8"
}

func rendered(
	emulator *vt.Emulator,
) (
	screen terminal.ScreenState,
) {
	rows := make([]string, emulator.Height())
	for y := range rows {
		var row strings.Builder
		for x := range emulator.Width() {
			row.WriteString(emulator.CellAt(x, y).String())
		}
		rows[y] = strings.TrimRight(row.String(), " ")
	}
	at := emulator.CursorPosition()
	return terminal.ScreenState{Text: strings.Join(rows, "\n"), CursorRow: at.Y, CursorCol: at.X, BracketedPaste: true}
}

type redrawn struct {
	before drawn
	redraw string
}

func redraws(
	t *testing.T,
) (out map[string]redrawn) {
	t.Helper()
	styles := map[string]func(before, next drawn) string{
		"erased upwards":  drawn.erasedUpwards,
		"cleared at once": drawn.clearedBelow,
		"line by line":    drawn.lineByLine,
		"overwritten":     drawn.overwritten,
		"footer only":     drawn.footerOnly,
	}
	screens := map[string]drawn{
		"80x24":  working80(t),
		"120x40": atWork(t, "idle-ghost-120x40", 120, 40, "  ⏵⏵ auto mode on (shift+tab to cycle)"),
	}
	out = map[string]redrawn{}
	for size, before := range screens {
		for style, draw := range styles {
			out[size+" "+style] = redrawn{before: before, redraw: draw(before, before.grown())}
		}
	}
	return out
}

func (r redrawn) eachCut(
	t *testing.T,
	check func(t *testing.T, shown terminal.ScreenState, drawn string),
) {
	t.Helper()
	emulator := vt.NewEmulator(r.before.cols, r.before.rows)
	_, err := emulator.WriteString(r.before.first())
	require.NoError(t, err)
	check(t, rendered(emulator), "")
	for cut := range len(r.redraw) {
		_, err = emulator.Write([]byte{r.redraw[cut]})
		require.NoError(t, err)
		check(t, rendered(emulator), r.redraw[:cut+1])
	}
}

func TestRegression_ARedrawOfAScreenAtWorkNeverReadsAsAtRestWhereverItIsCut(t *testing.T) {
	d := claude(t)
	atRest := func(
		t *testing.T,
		shown terminal.ScreenState,
		drawn string,
	) {
		t.Helper()
		require.False(t, composer.AtRest(d, shown), "cut after byte %d: %q", len(drawn), drawn[max(0, len(drawn)-20):])
	}
	for name, tc := range redraws(t) {
		t.Run(name, func(t *testing.T) { tc.eachCut(t, atRest) })
	}
}

func TestRegression_ALineBeingDrawnIsNotFreeBeforeItsDraftIsThere(t *testing.T) {
	d := claude(t)
	before := working80(t)
	before.lines[before.input] = "❯\u00a0half a thought"
	free := func(
		t *testing.T,
		shown terminal.ScreenState,
		drawn string,
	) {
		t.Helper()
		require.False(t, composer.Free(d, shown), "cut after byte %d", len(drawn))
	}
	for name, redraw := range map[string]string{
		"erased upwards":  before.erasedUpwards(before.grown()),
		"cleared at once": before.clearedBelow(before.grown()),
	} {
		t.Run(name, func(t *testing.T) { redrawn{before: before, redraw: redraw}.eachCut(t, free) })
	}
}

func TestAtRest_NeedsACompleteInputLineAndItsFooter(t *testing.T) {
	silent := claude(t)
	silent.Presentation.PromptSubmit.Type.Composer.AtWork = ""
	blank := terminal.ScreenState{}
	cases := []struct {
		name   string
		d      *mapping.AliasDescriptor
		screen terminal.ScreenState
		rest   bool
	}{
		{"idle", claude(t), recording(t, "idle-fresh-80x24"), true},
		{"idle with a suggestion", claude(t), recording(t, "idle-ghost-120x40"), true},
		{"a draft", claude(t), recording(t, "draft-80x24"), true},
		{"a draft with the cursor at its start", claude(t), recording(t, "draft-home-120x40"), true},
		{"a draft on two lines", claude(t), recording(t, "paste-multiline-80x24"), true},
		{"a dialog", claude(t), recording(t, "help-dialog-80x24"), false},
		{"nothing drawn", claude(t), blank, false},
		{"no footer yet", claude(t), terminal.ScreenState{Text: "answer\n❯\u00a0\n\n", CursorRow: 1, CursorCol: 2}, false},
		{"the cursor still in the footer", claude(t), terminal.ScreenState{Text: "❯\u00a0\n----\n  auto mo", CursorRow: 2, CursorCol: 9}, false},
		{"the footer wrapped by a narrow terminal", claude(t), terminal.ScreenState{Text: "❯\u00a0\n----\n  auto mode on · esc to int\nerrupt", CursorCol: 2}, false},
		{"a picture not finished", claude(t), terminal.ScreenState{Text: "❯\u00a0\n----\n  auto mode on", CursorCol: 2, Unfinished: true}, false},
		{"a CLI that never says it works", silent, blank, true},
		{"a CLI with no input line", &mapping.AliasDescriptor{}, blank, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.rest, composer.AtRest(tc.d, tc.screen))
		})
	}
}
