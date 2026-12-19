package folder_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func viewsByID(
	views []model.FolderView,
) (
	byID map[string]model.FolderView,
) {
	byID = map[string]model.FolderView{}
	for _, view := range views {
		byID[view.ID] = view
	}
	return byID
}

func threadOrder(
	views []model.TreeThreadView,
) (
	order []string,
) {
	for _, view := range views {
		order = append(order, view.Thread)
	}
	return order
}

func TestTree(t *testing.T) {
	w := newWorld(
		[]domainfolder.Folder{ownedFolder(), userFolder("group", "repo")},
		map[thread.ID]domainfolder.Placement{
			"t2": {Folder: "group", Order: 2},
			"t1": {Folder: "group", Order: 2},
			"t0": {Folder: "repo", Order: 1},
		},
		agent.Thread{ID: "t2"}, agent.Thread{ID: "t1"}, agent.Thread{ID: "t0"},
	)
	w.extensions.rules["repo"] = []extension.ConstraintRule{{On: "file-write", Effect: "deny", Reason: "locked"}}

	got, err := w.usecase().Reader.Tree(context.Background(), spaceID)

	require.NoError(t, err)
	assert.Equal(t, int64(folderRev), got.Rev)
	assert.Equal(t, structure.ReadOffsets{Folders: folderSeq, Threads: threadSeq}, got.Offsets)
	assert.Equal(t, spaceID, got.Tree.Space)
	byID := viewsByID(got.Tree.Folders)
	require.Len(t, byID, 2)
	assert.True(t, byID["repo"].Enabled)
	assert.Equal(t, model.FolderWriteDenyView{Denied: true, Reason: "locked"}, byID["repo"].WriteDeny)
	assert.True(t, byID["group"].WriteDeny.Denied)
	assert.Equal(t, []string{"t0", "t1", "t2"}, threadOrder(got.Tree.Threads))
}

func TestTree_OwnerOffStaysListedAndDisabled(t *testing.T) {
	w := newWorld([]domainfolder.Folder{ownedFolder()}, nil)
	w.extensions.catalogue = registry.Catalogue{}

	got, err := w.usecase().Reader.Tree(context.Background(), spaceID)

	require.NoError(t, err)
	require.Len(t, got.Tree.Folders, 1)
	assert.False(t, got.Tree.Folders[0].Enabled)
}

func TestTree_Refusals(t *testing.T) {
	w := newWorld(nil, nil)
	w.repo.err = errBoom
	tests := []struct {
		name  string
		space string
		want  error
	}{
		{"space required", "", usecase.ErrSpaceRequired},
		{"read fails", spaceID, errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := w.usecase().Reader.Tree(context.Background(), tc.space)
			require.ErrorIs(t, err, tc.want)
		})
	}
}
