package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func goneLevel() tree.Tree {
	return tree.Load(
		testSpace,
		[]folder.Folder{
			{ID: "gone", Space: testSpace, Order: 1, Detached: true},
			{ID: "nested", Space: testSpace, Parent: "gone", Order: 2, Detached: true},
		},
		map[thread.ID]folder.Placement{
			"a":    {Order: 0},
			"g1":   {Folder: "gone", Order: 0},
			"g2":   {Folder: "gone", Order: 1},
			"deep": {Folder: "nested", Order: 0},
			"b":    {Order: 2},
			"c":    {Order: 3},
		},
	)
}

func TestTree_DrawnPutsAGoneFoldersRowsWhereItStood(t *testing.T) {
	assert.Equal(t, []string{"a", "g1", "g2", "deep", "b", "c"}, ids(goneLevel().Drawn(noParent)))
}

func TestDrawnParent(t *testing.T) {
	tests := []struct {
		name   string
		parent string
		want   string
	}{
		{"a gone folder draws at the level above", "gone", noParent},
		{"a gone folder inside a gone folder draws above both", "nested", noParent},
		{"space level stays", noParent, noParent},
		{"a thread stays", "a", "a"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, goneLevel().DrawnParent(tc.parent))
		})
	}
}

func TestMoveThread_TranslatesTheDrawnIndex(t *testing.T) {
	tests := []struct {
		name  string
		moved thread.ID
		index int
		want  []string
	}{
		{"before the block", "c", 1, []string{"a", "c", "g1", "g2", "deep", "b"}},
		{"inside the block lands after it", "c", 2, []string{"a", "g1", "g2", "deep", "c", "b"}},
		{"just after the block", "c", 4, []string{"a", "g1", "g2", "deep", "c", "b"}},
		{"further down", "a", 4, []string{"g1", "g2", "deep", "b", "a", "c"}},
		{"a thread dragged out of the block to the end", "g1", 5, []string{"a", "g2", "deep", "b", "c", "g1"}},
		{"a thread dragged out of the block to the start", "g2", 0, []string{"g2", "a", "g1", "deep", "b", "c"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			moved, err := goneLevel().MoveThread(tc.moved, folder.Placement{}, tc.index)

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(moved.Drawn(noParent)))
		})
	}
}

func TestMoveFolder_ReorderedOutOfAGoneFolderJoinsTheLevelItWasDrawnAt(t *testing.T) {
	loaded := goneLevel()
	folders := append(loaded.Folders(), folder.Folder{ID: "kept", Space: testSpace, Parent: "gone", Order: 3})
	current := tree.Load(testSpace, folders, loaded.Placements())

	moved, err := current.MoveFolder("kept", "gone", 0, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, row.Row{Kind: row.Folder, ID: "kept", Order: 0}, moved.Drawn(noParent)[0])
}

func TestDropIndex_IsAboveTheFirstRowThatFollowsAndIsThere(t *testing.T) {
	tests := []struct {
		name      string
		moving    string
		following []string
		want      int
	}{
		{"above the row that follows", "new", []string{"b", "c"}, 4},
		{"a row that is not there yet is passed over", "new", []string{"waits", "c"}, 5},
		{"a row inside a gone folder", "new", []string{"g2", "b"}, 2},
		{"without the moved row", "a", []string{"b"}, 3},
		{"at the end when nothing that followed is left", "new", []string{"waits"}, 6},
		{"where it was asked for when nothing followed", "new", nil, 9},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			drop := folder.Drop{At: folder.Placement{Order: 9}, Following: tc.following}

			assert.Equal(t, tc.want, goneLevel().DropIndex(tc.moving, drop))
		})
	}
}
