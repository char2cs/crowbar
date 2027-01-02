package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree/internal/graph"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func owning(
	id string,
	parent string,
	owns thread.ID,
) folder.Folder {
	return folder.Restore(folder.Folder{ID: id, Parent: parent}, folder.ExtensionOwner("git"), owns)
}

func TestGraph_Row(t *testing.T) {
	gone := owning("gone", "", "left")
	gone.Detached = true
	rows := graph.New(
		map[string]folder.Folder{
			"wt":     owning("wt", "", "own"),
			"waits":  owning("waits", "", "late"),
			"gone":   gone,
			"second": owning("second", "", "twice"),
			"works":  owning("works", "", "twice"),
			"a":      owning("a", "", "torn"),
			"b":      owning("b", "", "torn"),
		},
		map[thread.ID]folder.Placement{"own": {Folder: "wt"}, "left": {Folder: "gone"}, "twice": {Folder: "works"}, "torn": {}},
	)
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"a thread with a folder of its own", "own", "wt"},
		{"the folder itself", "wt", "wt"},
		{"a thread not placed yet", "late", "late"},
		{"a detached folder is no row", "left", "left"},
		{"the folder a thread works in wins", "twice", "works"},
		{"else the first by id", "torn", "a"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, rows.Row(tc.id))
		})
	}
}

func TestGraph_ACircleFallsBackToTheFolder(t *testing.T) {
	rows := graph.New(
		map[string]folder.Folder{"wt": owning("wt", "base", "own"), "base": {ID: "base"}},
		map[thread.ID]folder.Placement{"own": {Folder: "wt", ParentThread: "inside"}, "inside": {Folder: "wt"}},
	)

	assert.Empty(t, rows.ParentThread("own"))
	assert.Equal(t, "base", rows.Parent("own"))
}

func TestGraph_Above(t *testing.T) {
	rows := graph.New(
		map[string]folder.Folder{"wt": owning("wt", "base", "own"), "base": {ID: "base"}},
		map[thread.ID]folder.Placement{"own": {Folder: "wt", ParentThread: "talk"}, "talk": {Folder: "base"}, "leaf": {Folder: "wt"}},
	)

	assert.Equal(t, []string{"wt", "talk", "base"}, rows.Above("leaf"))
}
