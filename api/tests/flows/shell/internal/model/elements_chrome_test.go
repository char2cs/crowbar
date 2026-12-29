package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/chrome"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/model"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

func TestStateListsTheSettingsFocusAndWindowAsElements(t *testing.T) {
	pane, tab := "p1", "7"
	tests := []struct {
		name  string
		state model.State
		want  []observe.Element
	}{
		{
			name: "settings",
			state: model.State{Settings: &chrome.SettingsEntry{
				Page:   "appearance",
				Search: "font",
				Rows:   []chrome.SettingRow{{Key: "font.size", Label: "Font size", Value: "15"}},
			}},
			want: []observe.Element{
				{ID: "settings", Text: "appearance", States: []string{}},
				{ID: "settings-search", Text: "font", States: []string{}},
				{ID: "settings-row:font.size", Text: "15", States: []string{}},
				{ID: "settings-label:font.size", Text: "Font size", States: []string{}},
			},
		},
		{
			name: "a dialog over the settings",
			state: model.State{Settings: &chrome.SettingsEntry{
				Page: "extension-notes",
				Rows: []chrome.SettingRow{{Key: "notes", Label: "All 1 approved"}},
				Dialog: &chrome.SettingsDialog{
					Title: "Notes permissions",
					Rows:  []chrome.SettingRow{{Key: "secret", Label: "Keep secrets", Value: "Needs approval"}},
				},
			}},
			want: []observe.Element{
				{ID: "settings", Text: "extension-notes", States: []string{}},
				{ID: "settings-search", Text: "", States: []string{}},
				{ID: "settings-row:notes", Text: "", States: []string{}},
				{ID: "settings-label:notes", Text: "All 1 approved", States: []string{}},
				{ID: "settings-dialog", Text: "Notes permissions", States: []string{}},
				{ID: "settings-dialog-row:secret", Text: "Needs approval", States: []string{}},
				{ID: "settings-dialog-label:secret", Text: "Keep secrets", States: []string{}},
			},
		},
		{
			name:  "focus",
			state: model.State{Focus: &chrome.FocusEntry{Pane: &pane, Tab: &tab, Section: "files"}},
			want: []observe.Element{
				{ID: "focus:pane", Text: "p1", States: []string{}},
				{ID: "focus:tab", Text: "7", States: []string{}},
				{ID: "focus:section", Text: "files", States: []string{}},
			},
		},
		{
			name:  "nothing focused",
			state: model.State{Focus: &chrome.FocusEntry{Section: "chats"}},
			want: []observe.Element{
				{ID: "focus:pane", Text: "", States: []string{}},
				{ID: "focus:tab", Text: "", States: []string{}},
				{ID: "focus:section", Text: "chats", States: []string{}},
			},
		},
		{
			name:  "window",
			state: model.State{Window: &chrome.WindowEntry{X: 10, Y: -4, Width: 1440, Height: 900}},
			want: []observe.Element{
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
