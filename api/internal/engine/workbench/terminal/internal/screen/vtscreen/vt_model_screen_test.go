package vtscreen

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

var (
	_ capability.ScreenReader      = (*vtModel)(nil)
	_ capability.ScreenStateReader = (*vtModel)(nil)
)

func TestVtModel_ScreenText(t *testing.T) {
	tests := []struct {
		name   string
		cols   int
		rows   int
		writes []string
		want   []string
	}{
		{
			name:   "text lands at the written row and column",
			cols:   20,
			rows:   5,
			writes: []string{"hello", "\x1b[3;10Hworld"},
			want:   []string{"hello", "", strings.Repeat(" ", 9) + "world", "", ""},
		},
		{
			name:   "trailing blanks are trimmed and interior spaces kept",
			cols:   20,
			rows:   3,
			writes: []string{"a  b"},
			want:   []string{"a  b", "", ""},
		},
		{
			name: "an untouched screen is one blank line per row",
			cols: 10,
			rows: 5,
			want: []string{"", "", "", "", ""},
		},
		{
			name:   "SGR is stripped and letters kept",
			cols:   20,
			rows:   3,
			writes: []string{"\x1b[31mred\x1b[0m text"},
			want:   []string{"red text", "", ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newVTModel(tt.cols, tt.rows, 100, emulator.NewVT)
			writeAll(m, tt.writes)

			assert.Equal(t, tt.want, strings.Split(m.ScreenText(), "\n"))
		})
	}
}

func TestVtModel_ScreenState_BracketedPaste(t *testing.T) {
	tests := []struct {
		name  string
		steps func(m *vtModel)
		want  bool
	}{
		{name: "off until an app asks for it", steps: func(*vtModel) {}, want: false},
		{name: "on after mode 2004 set", steps: func(m *vtModel) { m.Write([]byte("\x1b[?2004h")) }, want: true},
		{
			name: "off after mode 2004 reset",
			steps: func(m *vtModel) {
				m.Write([]byte("\x1b[?2004h"))
				m.Write([]byte("\x1b[?2004l"))
			},
			want: false,
		},
		{
			name: "a dead app's paste mode does not outlive it",
			steps: func(m *vtModel) {
				m.Write([]byte("\x1b[?2004h"))
				m.OnForegroundReset()
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newVTModel(20, 5, 100, emulator.NewVT)

			tt.steps(m)

			assert.Equal(t, tt.want, m.ScreenState().BracketedPaste)
		})
	}
}

func TestVtModel_ScreenState_Cursor(t *testing.T) {
	tests := []struct {
		name         string
		cols         int
		rows         int
		writes       []string
		wantRow      int
		wantCol      int
		wantContains string
	}{
		{
			name:    "cursor sits after the written prompt",
			cols:    20,
			rows:    5,
			writes:  []string{"\x1b[3;1H❯ "},
			wantRow: 2,
			wantCol: 2,
		},
		{
			name:         "ghost text paints after the cursor without moving it",
			cols:         30,
			rows:         3,
			writes:       []string{"❯ \x1b[2mrun the tests\x1b[0m\x1b[13D"},
			wantRow:      0,
			wantCol:      2,
			wantContains: "❯ run the tests",
		},
		{
			name:    "a typed draft pushes the cursor past the prompt",
			cols:    30,
			rows:    3,
			writes:  []string{"❯ \x1b[2mrun the tests\x1b[0m\x1b[13D", "fix"},
			wantRow: 0,
			wantCol: 5,
		},
		{
			name:    "a double-width character occupies two cells",
			cols:    20,
			rows:    3,
			writes:  []string{"日本"},
			wantRow: 0,
			wantCol: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newVTModel(tt.cols, tt.rows, 100, emulator.NewVT)
			writeAll(m, tt.writes)

			st := m.ScreenState()

			assert.Equal(t, tt.wantRow, st.CursorRow)
			assert.Equal(t, tt.wantCol, st.CursorCol)
			assert.Equal(t, m.ScreenText(), st.Text)
			assert.Contains(t, st.Text, tt.wantContains)
		})
	}
}

func TestVtModel_ScreenState_Faint(t *testing.T) {
	tests := []struct {
		name       string
		write      string
		wantFirst  []bool
		wantRowTwo bool
	}{
		{
			name:       "faint cells are marked and unpainted rows are not",
			write:      "❯ \x1b[2mghost\x1b[22m hi",
			wantFirst:  []bool{false, false, true, true, true, true, true, false, false, false},
			wantRowTwo: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newVTModel(20, 3, 100, emulator.NewVT)
			m.Write([]byte(tt.write))

			st := m.ScreenState()

			require.Len(t, st.Faint, 3)
			require.Len(t, st.Faint[0], 20)
			assert.Equal(t, tt.wantFirst, st.Faint[0][:10])
			assert.Equal(t, tt.wantRowTwo, slices.Contains(st.Faint[1], true))
		})
	}
}

func writeAll(
	m *vtModel,
	writes []string,
) {
	for _, w := range writes {
		m.Write([]byte(w))
	}
}
