package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestImportFolder_KeepsParentOrderAndOwner(t *testing.T) {
	parent := ownedFolder(t, "parent", noParent, extensionOwner(t, extension), "repo")
	held := seeded(t, parent)
	child := ownedFolder(t, worktreeID, "parent", extensionOwner(t, extension), repoKey)
	child.Path = importedPath

	got := applied(t, command.ImportFolder{Folder: child, Allocation: importedPath}, &held)

	stored, found := treeOf(t, got).Folder(worktreeID)
	require.True(t, found)
	assert.Equal(t, "parent", stored.Parent)
	assert.Equal(t, extensionOwner(t, extension), stored.Owner())
	assert.Equal(t, repoKey, stored.OwnerKey)
	assert.Equal(t, importedPath, stored.Path)
	assert.True(t, command.Allocated(&got, extension, importedPath))
}

func TestImportFolder_ImportingAgainChangesNothing(t *testing.T) {
	user := ownedFolder(t, "u-a", noParent, folder.UserOwner(), "")
	cmd := command.ImportFolder{Folder: user}
	first := applied(t, cmd, nil)

	second := applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestImportFolder_AnExistingFolderKeepsItsFields(t *testing.T) {
	held := seeded(t, ownedFolder(t, "u-a", noParent, folder.UserOwner(), ""))
	renamed := ownedFolder(t, "u-a", noParent, folder.UserOwner(), "")
	renamed.Style.Label = "Other"

	got := applied(t, command.ImportFolder{Folder: renamed}, &held)

	assert.Equal(t, held, got)
}

func TestImportFolder_Refusals(t *testing.T) {
	owned := extensionOwner(t, extension)
	noSpace := ownedFolder(t, "u-a", noParent, folder.UserOwner(), "")
	noSpace.Space = ""
	orphan := ownedFolder(t, "u-b", "missing", folder.UserOwner(), "")
	tests := []struct {
		name string
		cmd  command.ImportFolder
		want problem.Code
	}{
		{"no space", command.ImportFolder{Folder: noSpace}, problem.Unprocessable},
		{"a parent that is not there", command.ImportFolder{Folder: orphan}, problem.NotFound},
		{"an allocation on a user folder", command.ImportFolder{Folder: ownedFolder(t, "u-c", noParent, folder.UserOwner(), ""), Allocation: importedPath}, problem.Forbidden},
		{"a relative allocation", command.ImportFolder{Folder: ownedFolder(t, "w", noParent, owned, repoKey), Allocation: "relative"}, problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cmd.Validate(nil)

			require.Error(t, err)
			assert.Equal(t, tc.want, problem.CodeOf(err))
		})
	}
}
