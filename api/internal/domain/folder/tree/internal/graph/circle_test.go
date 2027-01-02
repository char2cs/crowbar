package graph_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree/internal/graph"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func parentsOf(
	rows graph.Graph,
	ids []string,
) (
	parents map[string]string,
) {
	parents = map[string]string{}
	for _, id := range ids {
		parents[id] = rows.Parent(id)
	}
	return parents
}

func TestGraph_ACircleFallsBackToTheFolder(t *testing.T) {
	tests := []struct {
		name    string
		folders map[string]folder.Folder
		threads map[thread.ID]folder.Placement
		want    map[string]string
	}{
		{
			"a parent filed inside",
			map[string]folder.Folder{"wt": owning("wt", "base", "own"), "base": {ID: "base"}},
			map[thread.ID]folder.Placement{"own": {Folder: "wt", ParentThread: "inside"}, "inside": {Folder: "wt"}},
			map[string]string{"wt": "base", "own": "base", "inside": "wt"},
		},
		{
			"two worktrees under each other",
			map[string]folder.Folder{"one": owning("one", "", "a"), "two": owning("two", "", "b")},
			map[thread.ID]folder.Placement{"a": {Folder: "one", ParentThread: "b"}, "b": {Folder: "two", ParentThread: "a"}},
			map[string]string{"one": "", "two": ""},
		},
		{
			"a second circle behind the first",
			map[string]folder.Folder{"one": owning("one", "two", "a"), "two": owning("two", "", "b")},
			map[thread.ID]folder.Placement{"a": {Folder: "one", ParentThread: "in"}, "in": {Folder: "one"}, "b": {Folder: "two", ParentThread: "in"}},
			map[string]string{"one": "two", "two": "", "in": "one"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rows := graph.New(tc.folders, tc.threads)

			assert.Equal(t, tc.want, parentsOf(rows, slices.Collect(maps.Keys(tc.want))))
		})
	}
}
