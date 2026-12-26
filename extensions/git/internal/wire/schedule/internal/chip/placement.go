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
	if !found || target.Spec.Path == nil {
		return target, domainowner.Owner{}, false
	}
	owner, owned := domainowner.ParsePlaced(key, *target.Spec.Path)
	return target, owner, owned && *target.Spec.Path != ""
}
