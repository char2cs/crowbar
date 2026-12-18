package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestImportFolder_KeepsParentOrderAndOwner(t *testing.T) {
	parent := spy.OwnedFolder(t, "parent", spy.NoParent, spy.ExtensionOwner(t, spy.Extension), "repo")
	held := spy.Seeded(t, parent)
	child := spy.OwnedFolder(t, spy.WorktreeID, "parent", spy.ExtensionOwner(t, spy.Extension), spy.RepoKey)
	child.Path = spy.ImportedPath

	got := spy.Applied(t, alloc.ImportFolder{Folder: child, Allocation: spy.ImportedPath}, &held)

	stored, found := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	require.True(t, found)
	assert.Equal(t, "parent", stored.Parent)
	assert.Equal(t, spy.ExtensionOwner(t, spy.Extension), stored.Owner())
	assert.Equal(t, spy.RepoKey, stored.OwnerKey)
	assert.Equal(t, spy.ImportedPath, stored.Path)
	assert.True(t, alloc.Allocated(&got, spy.Extension, spy.ImportedPath))
}

func TestImportFolder_ImportingAgainChangesNothing(t *testing.T) {
	user := spy.OwnedFolder(t, "u-a", spy.NoParent, folder.UserOwner(), "")
	cmd := alloc.ImportFolder{Folder: user}
	first := spy.Applied(t, cmd, nil)

	second := spy.Applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestImportFolder_AnExistingFolderKeepsItsFields(t *testing.T) {
	held := spy.Seeded(t, spy.OwnedFolder(t, "u-a", spy.NoParent, folder.UserOwner(), ""))
	renamed := spy.OwnedFolder(t, "u-a", spy.NoParent, folder.UserOwner(), "")
	renamed.Style.Label = "Other"

	got := spy.Applied(t, alloc.ImportFolder{Folder: renamed}, &held)

	assert.Equal(t, held, got)
}

func TestImportFolder_Refusals(t *testing.T) {
	owned := spy.ExtensionOwner(t, spy.Extension)
	noSpace := spy.OwnedFolder(t, "u-a", spy.NoParent, folder.UserOwner(), "")
	noSpace.Space = ""
	orphan := spy.OwnedFolder(t, "u-b", "missing", folder.UserOwner(), "")
	tests := []struct {
		name string
		cmd  alloc.ImportFolder
		want problem.Code
	}{
		{"no space", alloc.ImportFolder{Folder: noSpace}, problem.Unprocessable},
		{"a parent that is not there", alloc.ImportFolder{Folder: orphan}, problem.NotFound},
		{"an allocation on a user folder", alloc.ImportFolder{Folder: spy.OwnedFolder(t, "u-c", spy.NoParent, folder.UserOwner(), ""), Allocation: spy.ImportedPath}, problem.Forbidden},
		{"a relative allocation", alloc.ImportFolder{Folder: spy.OwnedFolder(t, "w", spy.NoParent, owned, spy.RepoKey), Allocation: "relative"}, problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cmd.Validate(nil)

			require.Error(t, err)
			assert.Equal(t, tc.want, problem.CodeOf(err))
		})
	}
}
