package command

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func ownedByID(
	layout tree.Tree,
	owner folder.Owner,
	id string,
) (
	stored folder.Folder,
	err error,
) {
	if owner.IsUser() {
		return folder.Folder{}, ErrUserOwner
	}
	stored, found := layout.Folder(id)
	if !found {
		return folder.Folder{}, ErrFolderMissing
	}
	if stored.Owner() != owner {
		return folder.Folder{}, ErrNotOwner
	}
	return stored, nil
}
