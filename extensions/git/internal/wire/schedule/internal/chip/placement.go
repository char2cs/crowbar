package chip

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

func placement(
	listed row.Tree,
	key string,
) (
	target hostfolder.Folder,
	owner domainowner.Owner,
	placeable bool,
) {
	target, found := listed.ByKey(key)
	owner, owned := domainowner.ParseKey(key)
	hasPath := target.Spec.Path != nil && *target.Spec.Path != ""
	return target, owner, found && owned && hasPath
}
