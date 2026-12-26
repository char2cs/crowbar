package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestImportFolder_KeepsParentOrderAndOwner(t *testing.T) {
	parent := OwnedFolder(t, "parent", NoParent, ExtensionOwner(t, Extension), "repo")
	held := Seeded(t, parent)
	child := OwnedFolder(t, WorktreeID, "parent", ExtensionOwner(t, Extension), RepoKey)
	child.Path = ImportedPath

	got := Applied(t, alloc.Import{Folder: child, Allocation: ImportedPath}, &held)

	stored, found := TreeOf(t, got).Folder(WorktreeID)
	require.True(t, found)
	assert.Equal(t, "parent", stored.Parent)
	assert.Equal(t, ExtensionOwner(t, Extension), stored.Owner())
	assert.Equal(t, RepoKey, stored.OwnerKey)
	assert.Equal(t, ImportedPath, stored.Path)
	assert.True(t, alloc.Held(&got, Extension, ImportedPath))
}

func TestImportFolder_ImportingAgainChangesNothing(t *testing.T) {
	user := OwnedFolder(t, "u-a", NoParent, folder.UserOwner(), "")
	cmd := alloc.Import{Folder: user}
	first := Applied(t, cmd, nil)

	second := Applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestImportFolder_AnExistingFolderKeepsItsFields(t *testing.T) {
	held := Seeded(t, OwnedFolder(t, "u-a", NoParent, folder.UserOwner(), ""))
	renamed := OwnedFolder(t, "u-a", NoParent, folder.UserOwner(), "")
	renamed.Style.Label = "Other"

	got := Applied(t, alloc.Import{Folder: renamed}, &held)

	assert.Equal(t, held, got)
}

func TestImportFolder_Refusals(t *testing.T) {
	owned := ExtensionOwner(t, Extension)
	noSpace := OwnedFolder(t, "u-a", NoParent, folder.UserOwner(), "")
	noSpace.Space = ""
	orphan := OwnedFolder(t, "u-b", "missing", folder.UserOwner(), "")
	tests := []struct {
		name string
		cmd  alloc.Import
		want problem.Code
	}{
		{"no space", alloc.Import{Folder: noSpace}, problem.Unprocessable},
		{"a parent that is not there", alloc.Import{Folder: orphan}, problem.NotFound},
		{"an allocation on a user folder", alloc.Import{Folder: OwnedFolder(t, "u-c", NoParent, folder.UserOwner(), ""), Allocation: ImportedPath}, problem.Forbidden},
		{"a relative allocation", alloc.Import{Folder: OwnedFolder(t, "w", NoParent, owned, RepoKey), Allocation: "relative"}, problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cmd.Validate(nil)

			require.Error(t, err)
			assert.Equal(t, tc.want, problem.CodeOf(err))
		})
	}
}
