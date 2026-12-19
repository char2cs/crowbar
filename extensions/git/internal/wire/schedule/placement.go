package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

func placement(
	listed tree,
	key string,
) (
	target hostfolder.Folder,
	owner folder.Owner,
	placeable bool,
) {
	target, found := listed.byKey(key)
	owner, owned := folder.ParseKey(key)
	hasPath := target.Spec.Path != nil && *target.Spec.Path != ""
	return target, owner, found && owned && hasPath
}
