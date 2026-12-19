package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func newFolder(
	t *testing.T,
	id string,
	owner folder.Owner,
	key string,
) folder.Folder {
	t.Helper()
	created, err := folder.New(id, "s1", owner, key)
	require.NoError(t, err)
	return created
}

func TestFolderViewOf(t *testing.T) {
	deny := model.FolderWriteDenyView{Denied: true, Reason: "Read-only: this branch is locked"}
	owned := newFolder(t, "f1", folder.ExtensionOwner("git"), "repo:/src")
	owned.Path = "/src"
	owned.Rev = 3
	owned.Detached = true
	owned = folder.Restore(owned, owned.Owner(), thread.ID("t1"))
	tests := []struct {
		name   string
		source folder.Folder
		facts  model.FolderFacts
		want   model.FolderView
	}{
		{
			"user folder is always enabled",
			newFolder(t, "f0", folder.UserOwner(), ""),
			model.FolderFacts{},
			model.FolderView{
				ID: "f0", Space: "s1", Owner: "user", State: model.FolderStateView{Kind: "ready"}, Enabled: true,
			},
		},
		{
			"owned folder of a disabled extension",
			owned,
			model.FolderFacts{},
			model.FolderView{
				ID: "f1", Space: "s1", Owner: "git", OwnerKey: "repo:/src", Path: "/src",
				State: model.FolderStateView{Kind: "ready"}, ForThread: "t1", Detached: true, Rev: 3,
			},
		},
		{
			"owned folder enabled with a write deny",
			owned,
			model.FolderFacts{Enabled: true, WriteDeny: deny},
			model.FolderView{
				ID: "f1", Space: "s1", Owner: "git", OwnerKey: "repo:/src", Path: "/src",
				State: model.FolderStateView{Kind: "ready"}, ForThread: "t1", Detached: true, Rev: 3,
				Enabled: true, WriteDeny: deny,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.FolderViewOf(tc.source, tc.facts))
		})
	}
}

func TestFolderViewsOf(t *testing.T) {
	first := newFolder(t, "a", folder.UserOwner(), "")
	second := newFolder(t, "b", folder.UserOwner(), "")
	second.Order = 1
	third := newFolder(t, "c", folder.UserOwner(), "")
	third.Order = 1
	tests := []struct {
		name    string
		sources []folder.Folder
		wantIDs []string
	}{
		{"empty", nil, []string{}},
		{"sorted by order then id", []folder.Folder{third, second, first}, []string{"a", "b", "c"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantIDs, folderViewIDs(model.FolderViewsOf(tc.sources, nil)))
		})
	}
}

func folderViewIDs(
	views []model.FolderView,
) (
	ids []string,
) {
	ids = make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	return ids
}
