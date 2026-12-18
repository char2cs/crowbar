package directory_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
)

func owning(
	id domain.ExtensionID,
	remove string,
) contribution.Offer {
	given := offering(id)
	given.Entry.Name = string(id) + " name"
	given.Entry.Contributions.Folders.Owner = true
	given.Entry.Contributions.Folders.Remove = remove
	return given
}

func TestFolderOwnersListsOwnersWithBundledFirst(t *testing.T) {
	held := directory.New()
	held.Hold(owning("zeta", ""))
	held.Serve(owning("alpha", "alpha.remove"))
	held.Serve(owning("git", "git.remove"))
	held.Serve(offering("plain"))

	owners := held.FolderOwners()

	assert.Equal(t, []directory.FolderOwner{
		{ID: "git", Name: "git name", Enabled: true, Remove: "git.remove"},
		{ID: "alpha", Name: "alpha name", Enabled: true, Remove: "alpha.remove"},
		{ID: "zeta", Name: "zeta name"},
	}, owners)
}

func TestFolderOwnersIsEmptyWithoutOwners(t *testing.T) {
	held := directory.New()
	held.Serve(offering("plain"))

	assert.Empty(t, held.FolderOwners())
}
