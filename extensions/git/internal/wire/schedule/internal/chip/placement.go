package chip

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

func placement(
	listed row.Tree,
	key string,
) (
	target spec.Folder,
	owner domainowner.Owner,
	placeable bool,
) {
	target, found := listed.ByKey(key)
	owner, owned := domainowner.ParseKey(key)
	hasPath := target.Spec.Path != nil && *target.Spec.Path != ""
	return target, owner, found && owned && hasPath
}
