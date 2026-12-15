package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const reasonNotGitFolder = "not a git folder: "

func callFolder(call guest.Call) (
	target Folder,
	err error,
) {
	owner, owned := folder.ParseKey(call.FolderKey)
	if !owned {
		return Folder{}, guest.Invalid(reasonNotGitFolder + call.FolderKey)
	}
	return Folder{ID: call.FolderID, Owner: call.FolderKey, Kind: Kind(owner.Kind)}, nil
}
