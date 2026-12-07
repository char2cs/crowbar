package shell_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestStateListsItsPartsAsElements(t *testing.T) {
	tests := []struct {
		name  string
		state shell.State
		want  []variant.Element
	}{
		{
			name: "workbench",
			state: shell.State{
				Screen: "workbench",
				Theme:  "dark",
				Spaces: []shell.SpaceEntry{{ID: "s1", Name: "Crowbar", Active: true}, {ID: "s2", Name: "Docs"}},
				Tree:   []shell.TreeEntry{{ID: "c1", Label: "Fix", Depth: 1, State: []string{"selected", "busy"}}},
				Tabs:   []shell.TabEntry{{ID: "7", Title: "Chat", Active: true}},
				Modal:  &shell.ModalEntry{Name: "new-thread"},
			},
			want: []variant.Element{
				{ID: "screen", Text: "workbench", States: []string{}},
				{ID: "theme", Text: "dark", States: []string{}},
				{ID: "space:s1", Text: "Crowbar", States: []string{"selected"}},
				{ID: "space:s2", Text: "Docs", States: []string{}},
				{ID: "tree:c1", Text: "Fix", States: []string{"selected", "busy"}},
				{ID: "tab:7", Text: "Chat", States: []string{"selected"}},
				{ID: "modal", Text: "new-thread", States: []string{}},
			},
		},
		{
			name:  "failed spaces",
			state: shell.State{Screen: "spaces-failed", Theme: "light"},
			want: []variant.Element{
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
