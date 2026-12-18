package chip

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

func placement(
	listed row.Tree,
	key string,
) (
	target hostfolder.Folder,
	owner folder.Owner,
	placeable bool,
) {
	target, found := listed.ByKey(key)
	owner, owned := folder.ParseKey(key)
	hasPath := target.Spec.Path != nil && *target.Spec.Path != ""
	return target, owner, found && owned && hasPath
}
