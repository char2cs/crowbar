package line

import (
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/vtscreen"
)

func TestPadToCols(t *testing.T) {
	ab := []uv.Cell{{Content: "a", Width: 1}, {Content: "b", Width: 1}}
	tests := []struct {
		name  string
		cells []uv.Cell
		cols  int
		want  string
	}{
		{name: "a trimmed line is padded with blanks", cells: ab, cols: 4, want: "ab  "},
		{name: "an empty line becomes a blank row", cells: nil, cols: 3, want: "   "},
		{name: "a full line is kept", cells: ab, cols: 2, want: "ab"},
		{name: "a line wider than cols is kept", cells: ab, cols: 1, want: "ab"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertPadded(t, tc.cells, tc.cols, tc.want) })
	}

	t.Run("never writes into the line's spare capacity", func(t *testing.T) {
		backing := []uv.Cell{{Content: "a", Width: 1}, {Content: "z", Width: 1}}
		line := backing[:1]
		require.Equal(t, "a ", plainText(PadToCols(line, 2)))
		require.Equal(t, "z", backing[1].Content, "the emulator's stored line is untouched")
	})
}

func assertPadded(
	t *testing.T,
	cells []uv.Cell,
	cols int,
	want string,
) {
	t.Helper()
	got := PadToCols(cells, cols)
	require.Equal(t, want, plainText(got))
	for _, c := range got[len(cells):] {
		require.True(t, c.Equal(&uv.EmptyCell), "padding is the empty cell")
	}
}

func TestAppendChainRow(t *testing.T) {
	ab := []uv.Cell{{Content: "a", Width: 1}, {Content: "b", Width: 1}}
	blank := []uv.Cell{uv.EmptyCell, uv.EmptyCell}
	wide := []uv.Cell{{Content: "a", Width: 1}, {Content: "b", Width: 1}, {Content: "日", Width: 2}, {}}
	red := uv.EmptyCell
	red.Style.Bg = ansi.Red
	tests := []struct {
		name    string
		cells   []uv.Cell
		wrapped bool
		next    ChainNext
		want    string
	}{
		{name: "a head is padded and unbroken", cells: ab, next: NextWraps, want: "ab  "},
		{name: "a blank head is padded", cells: nil, next: NextWraps, want: "    "},
		{
			name: "a head before a wide glyph stops short of its blank last cell", cells: append(ab, ab[0], uv.EmptyCell),
			next: NextWrapsWide, want: "aba",
		},
		{
			name: "a head before a wide glyph stops short of a styled blank too", cells: append(ab, ab[0], red),
			next: NextWrapsWide, want: "aba",
		},
		{name: "a trimmed head before a wide glyph stops short too", cells: ab, next: NextWrapsWide, want: "ab "},
		{name: "a head before a wide glyph keeps a glyph in its last cell", cells: append(ab, ab...), next: NextWrapsWide, want: "abab"},
		{name: "a row is trimmed and broken", cells: append(ab, blank...), want: "ab|"},
		{name: "a blank row is only the break", cells: blank, want: "|"},
		{name: "a short continuation erases the rest", cells: append(ab, blank...), wrapped: true, want: "ab\x1b[K|"},
		{name: "a blank continuation keeps one cell", cells: blank, wrapped: true, want: " \x1b[K|"},
		{name: "a continuation at the last column erases nothing", cells: append(ab, ab...), wrapped: true, want: "abab|"},
		{name: "a wide glyph that reaches the last column erases nothing", cells: wide, wrapped: true, want: "ab日|"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, string(AppendChainRow(nil, tc.cells, 4, RowWrap(tc.wrapped), tc.next, "|")))
		})
	}

	t.Run("appends to what dst holds", func(t *testing.T) {
		require.Equal(t, "\x1b[1;1Hab", string(AppendChainRow([]byte("\x1b[1;1H"), ab, 4, false, NextBreaks, "")))
	})
}

func TestChainEnd(t *testing.T) {
	tests := []struct {
		name, bytes string
		y, want     int
	}{
		{name: "a plain row ends its own chain", bytes: "a\r\nb", y: 0, want: 0},
		{name: "a head runs to its last continuation", bytes: strings.Repeat("x", 50), y: 0, want: 2},
		{name: "a chain may start at a continuation", bytes: strings.Repeat("x", 50), y: 1, want: 2},
		{name: "a hard break ends a chain", bytes: strings.Repeat("x", 25) + "\r\n" + strings.Repeat("y", 25), y: 0, want: 1},
		{name: "the chain after a hard break", bytes: strings.Repeat("x", 25) + "\r\n" + strings.Repeat("y", 25), y: 2, want: 3},
		{name: "a chain stops at the last row", bytes: "\r\n\r\n\r\n\r\n" + strings.Repeat("x", 25), y: 4, want: 5},
		{name: "the top row continuing the scrollback", bytes: strings.Repeat("x", 140), y: 0, want: 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := vtscreen.New(20, 6, 100)
			t.Cleanup(m.Close)
			m.Write([]byte(tc.bytes))
			observed, ok := m.Input.(capability.Observed)
			require.True(t, ok)
			require.Equal(t, tc.want, ChainEnd(observed.Emulator(), tc.y, 6))
		})
	}
}

func plainText(cells []uv.Cell) string {
	var b strings.Builder
	for i := range cells {
		c := cells[i].Content
		if c == "" {
			c = " "
		}
		b.WriteString(c)
	}
	return b.String()
}
