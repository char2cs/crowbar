package shell_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestStateListsTheSettingsFocusAndWindowAsElements(t *testing.T) {
	pane, tab := "p1", "7"
	tests := []struct {
		name  string
		state shell.State
		want  []variant.Element
	}{
		{
			name: "settings",
			state: shell.State{Settings: &shell.SettingsEntry{
				Page:   "appearance",
				Search: "font",
				Rows:   []shell.SettingRow{{Key: "font.size", Label: "Font size", Value: "15"}},
			}},
			want: []variant.Element{
				{ID: "settings", Text: "appearance", States: []string{}},
				{ID: "settings-search", Text: "font", States: []string{}},
				{ID: "settings-row:font.size", Text: "15", States: []string{}},
				{ID: "settings-label:font.size", Text: "Font size", States: []string{}},
			},
		},
		{
			name:  "focus",
			state: shell.State{Focus: &shell.FocusEntry{Pane: &pane, Tab: &tab, Section: "files"}},
			want: []variant.Element{
				{ID: "focus:pane", Text: "p1", States: []string{}},
				{ID: "focus:tab", Text: "7", States: []string{}},
				{ID: "focus:section", Text: "files", States: []string{}},
			},
		},
		{
			name:  "nothing focused",
			state: shell.State{Focus: &shell.FocusEntry{Section: "chats"}},
			want: []variant.Element{
				{ID: "focus:pane", Text: "", States: []string{}},
				{ID: "focus:tab", Text: "", States: []string{}},
				{ID: "focus:section", Text: "chats", States: []string{}},
			},
		},
		{
			name:  "window",
			state: shell.State{Window: &shell.WindowEntry{X: 10, Y: -4, Width: 1440, Height: 900}},
			want: []variant.Element{
				{ID: "window:size", Text: "1440x900", States: []string{}},
				{ID: "window:position", Text: "10,-4", States: []string{}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.state.Listing()[2:])
		})
	}
}
