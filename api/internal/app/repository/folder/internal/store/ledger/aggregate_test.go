package ledger_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestAggregate_SurvivesASnapshotRoundTrip(t *testing.T) {
	owned, err := folder.New("wt", spy.TestSpace, folder.ExtensionOwner(extension.ID("git")), "key:wt")
	require.NoError(t, err)
	owned.Path = "/work/wt"
	owned.State = folder.Busy("op-1")
	owned.Style.Icon = "image:abc"
	tree, err := domaintree.Empty(spy.TestSpace).InsertFolder(owned, 0)
	require.NoError(t, err)
	tree, err = tree.InsertThread(thread.ID("t1"), folder.Placement{Folder: "wt"}, 0)
	require.NoError(t, err)
	original := ledger.NewAggregate(spy.TestSpace).WithTree(tree)
	original.Ignore = map[string][]string{"wt": {"dist"}}
	original.Allocations = []record.AllocationRecord{{Space: spy.TestSpace, Path: "/work/wt", Extension: "git"}}

	raw, err := json.Marshal(original)
	require.NoError(t, err)
	var restored ledger.Aggregate
	require.NoError(t, json.Unmarshal(raw, &restored))
	restoredTree, err := restored.Tree()

	require.NoError(t, err)
	assert.Equal(t, original, restored)
	got, found := restoredTree.Folder("wt")
	require.True(t, found)
	assert.Equal(t, "git", got.Owner().String())
	assert.Equal(t, folder.Busy("op-1"), got.State)
	assert.Equal(t, tree.Placements(), restoredTree.Placements())
}

func TestAggregate_WithTreeDropsPatternsOfRemovedFolders(t *testing.T) {
	kept := spy.UserFolder(t, "kept")
	gone := spy.UserFolder(t, "gone")
	full := spy.AggregateOf(t, kept, gone)
	full.Ignore = map[string][]string{"kept": {"a"}, "gone": {"b"}}
	smaller, err := domaintree.Empty(spy.TestSpace).InsertFolder(kept, 0)
	require.NoError(t, err)

	got := full.WithTree(smaller)

	assert.Equal(t, map[string][]string{"kept": {"a"}}, got.Ignore)
}

func TestAggregate_TreeRefusesAnUnknownOwner(t *testing.T) {
	broken := ledger.Aggregate{Folders: []record.FolderRecord{{ID: "x", Owner: "Not An Id"}}}

	_, err := broken.Tree()

	assert.Error(t, err)
}
