package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/chrome"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/model"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/workbench"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

func TestStateListsItsPartsAsElements(t *testing.T) {
	tests := []struct {
		name  string
		state model.State
		want  []observe.Element
	}{
		{
			name: "workbench",
			state: model.State{
				Screen: "workbench",
				Theme:  "dark",
				Spaces: []workbench.SpaceEntry{{ID: "s1", Name: "Crowbar", Active: true}, {ID: "s2", Name: "Docs"}},
				Tree:   []workbench.TreeEntry{{ID: "c1", Label: "Fix", Depth: 1, State: []string{"selected", "busy"}, Activity: "working"}},
				Tabs:   []workbench.TabEntry{{ID: "7", Title: "Chat", Active: true}},
				Toasts: []workbench.ToastEntry{{Text: "Saved", Kind: "success"}, {Text: "Down", Kind: "error"}},
				Modal: &chrome.ModalEntry{
					Name:   "folder-import",
					Fields: []chrome.FieldEntry{{Name: "folder", Value: "/work"}, {Name: "name", Value: ""}},
				},
			},
			want: []observe.Element{
				{ID: "screen", Text: "workbench", States: []string{}},
				{ID: "theme", Text: "dark", States: []string{}},
				{ID: "space:s1", Text: "Crowbar", States: []string{"selected"}},
				{ID: "space:s2", Text: "Docs", States: []string{}},
				{ID: "tree:c1", Text: "Fix", States: []string{"selected", "busy"}},
				{ID: "tree-activity:c1", Text: "working", States: []string{}},
				{ID: "tab:7", Text: "Chat", States: []string{"selected"}},
				{ID: "toast:0", Text: "Saved", States: []string{"success"}},
				{ID: "toast-said:Saved", Text: "Saved", States: []string{"success"}},
				{ID: "toast:1", Text: "Down", States: []string{"error"}},
				{ID: "toast-said:Down", Text: "Down", States: []string{"error"}},
				{ID: "modal", Text: "folder-import", States: []string{}},
				{ID: "modal-field:folder", Text: "/work", States: []string{}},
				{ID: "modal-field:name", Text: "", States: []string{}},
			},
		},
		{
			name:  "an open popover",
			state: model.State{Screen: "workbench", Theme: "dark", Popover: "theme"},
			want: []observe.Element{
				{ID: "screen", Text: "workbench", States: []string{}},
				{ID: "theme", Text: "dark", States: []string{}},
				{ID: "popover", Text: "theme", States: []string{}},
			},
		},
		{
			name:  "paired hosts",
			state: model.State{Screen: "workbench", Theme: "dark", Hosts: []model.HostEntry{{Name: "old", State: "Update Crowbar on this host"}}},
			want: []observe.Element{
				{ID: "screen", Text: "workbench", States: []string{}},
				{ID: "theme", Text: "dark", States: []string{}},
				{ID: "host:old", Text: "Update Crowbar on this host", States: []string{}},
			},
		},
		{
			name:  "a backend the app has connected to",
			state: model.State{Screen: "workbench", Theme: "dark", Backend: "connected"},
			want: []observe.Element{
				{ID: "screen", Text: "workbench", States: []string{}},
				{ID: "theme", Text: "dark", States: []string{}},
				{ID: "backend", Text: "connected", States: []string{}},
			},
		},
		{
			name:  "failed spaces",
			state: model.State{Screen: "spaces-failed", Theme: "light"},
			want: []observe.Element{
				{ID: "screen", Text: "spaces-failed", States: []string{}},
				{ID: "theme", Text: "light", States: []string{}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.state.Listing())
		})
	}
}
