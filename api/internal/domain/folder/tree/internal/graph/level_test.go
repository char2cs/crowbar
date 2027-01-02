package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree/internal/graph"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestGraph_Children(t *testing.T) {
	rows := graph.New(
		map[string]folder.Folder{"wt": owning("wt", "", "own"), "b": {ID: "b", Parent: "wt"}},
		map[thread.ID]folder.Placement{
			"own":  {Folder: "wt"},
			"hung": {Folder: "wt", ParentThread: "own", Order: -1},
			"a":    {Folder: "wt"},
		},
	)

	want := []row.Row{{Kind: row.Thread, ID: "hung", Order: -1}, {Kind: row.Thread, ID: "a"}, {Kind: row.Folder, ID: "b"}}
	assert.Equal(t, want, rows.Children("wt"))
	assert.Equal(t, want, rows.Children("own"))
}

func TestGraph_BelowSurvivesACircle(t *testing.T) {
	rows := graph.New(
		map[string]folder.Folder{"wt": owning("wt", "base", "own"), "base": {ID: "base"}},
		map[thread.ID]folder.Placement{"own": {Folder: "wt", ParentThread: "inside"}, "inside": {Folder: "wt"}, "x": {ParentThread: "y"}, "y": {ParentThread: "x"}},
	)

	assert.Equal(t, []row.Row{{Kind: row.Folder, ID: "wt"}, {Kind: row.Thread, ID: "inside"}}, rows.Below("base"))
	assert.Equal(t, []row.Row{{Kind: row.Thread, ID: "y"}}, rows.Below("x"))
}
