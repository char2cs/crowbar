package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/model"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

func TestSnapshotPanesFilesAndTargetsListAsElements(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []observe.Element
	}{
		{
			name: "panes files and targets",
			body: `{
				"screen": "workbench",
				"theme": "dark",
				"panes": [
					{"id": "t1", "tab": "4", "kind": "core.terminal", "title": "Terminal", "focused": false, "selected": true},
					{"id": "c1", "tab": "4", "kind": "core.chat", "title": "Fix", "focused": true, "selected": false}
				],
				"files": [
					{"path": "src/a.rs", "name": "a.rs", "depth": 1, "kind": "file", "status": "modified"},
					{"path": "src", "name": "src", "depth": 0, "kind": "open-folder", "status": "clean"}
				],
				"targets": ["ide-menu-Browser-c1", "send"]
			}`,
			want: []observe.Element{
				{ID: "screen", Text: "workbench", States: []string{}},
				{ID: "theme", Text: "dark", States: []string{}},
				{ID: "pane:t1", Text: "Terminal", States: []string{}},
				{ID: "pane-kind:t1", Text: "core.terminal", States: []string{}},
				{ID: "pane-tab:t1", Text: "4", States: []string{}},
				{ID: "pane-strip:t1", Text: "Terminal", States: []string{"selected"}},
				{ID: "pane:c1", Text: "Fix", States: []string{"selected"}},
				{ID: "pane-kind:c1", Text: "core.chat", States: []string{}},
				{ID: "pane-tab:c1", Text: "4", States: []string{}},
				{ID: "pane-strip:c1", Text: "Fix", States: []string{}},
				{ID: "file:src/a.rs", Text: "a.rs", States: []string{"file", "modified"}},
				{ID: "file:src", Text: "src", States: []string{"open-folder", "clean"}},
				{ID: "target:ide-menu-Browser-c1", Text: "ide-menu-Browser-c1", States: []string{}},
				{ID: "target:send", Text: "send", States: []string{}},
			},
		},
		{
			name: "none listed",
			body: `{"screen": "workbench", "theme": "light", "panes": [], "files": [], "targets": []}`,
			want: []observe.Element{
				{ID: "screen", Text: "workbench", States: []string{}},
				{ID: "theme", Text: "light", States: []string{}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var state model.State
			require.NoError(t, json.Unmarshal([]byte(tc.body), &state))
			require.Equal(t, tc.want, state.Listing())
		})
	}
}
