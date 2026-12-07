package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestTreeViewOf(t *testing.T) {
	userFolder := newFolder(t, "f1", folder.UserOwner(), "")
	ownedFolder := newFolder(t, "f2", folder.ExtensionOwner("git"), "repo:/src")
	ownedFolder.Order = 1
	facts := map[string]model.FolderFacts{"f2": {Enabled: true}}
	tests := []struct {
		name string
		tree folder.Tree
		want model.TreeView
	}{
		{
			"empty",
			folder.Empty("s1"),
			model.TreeView{Space: "s1", Folders: []model.FolderView{}, Threads: []model.TreeThreadView{}},
		},
		{
			"folders and threads in display order",
			folder.Load(
				"s1",
				[]folder.Folder{ownedFolder, userFolder},
				map[domain.ThreadID]folder.Placement{
					"t2": {Folder: "f1", Order: 1},
					"t1": {Folder: "f1", Order: 1},
					"t0": {Order: 0},
				},
			),
			model.TreeView{
				Space: "s1",
				Folders: []model.FolderView{
					model.FolderViewOf(userFolder, model.FolderFacts{}),
					model.FolderViewOf(ownedFolder, facts["f2"]),
				},
				Threads: []model.TreeThreadView{
					{Thread: "t0"},
					{Thread: "t1", Folder: "f1", Order: 1},
					{Thread: "t2", Folder: "f1", Order: 1},
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.TreeViewOf(tc.tree, facts))
		})
	}
}
