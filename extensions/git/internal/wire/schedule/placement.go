package schedule

import (
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

func placement(
	listed tree,
	key string,
) (
	target hostfolder.Folder,
	owner folderowner.Owner,
	placeable bool,
) {
	target, found := listed.byKey(key)
	owner, owned := folderowner.ParseKey(key)
	hasPath := target.Spec.Path != nil && *target.Spec.Path != ""
	return target, owner, found && owned && hasPath
}
