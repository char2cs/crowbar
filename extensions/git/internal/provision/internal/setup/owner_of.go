package setup

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
)

func OwnerOf(
	keys lineage.Keys,
	key string,
) (
	owner lineage.Owner,
	found bool,
) {
	if key == "" {
		return lineage.Owner{}, false
	}
	return keys.Parse(key)
}

func DirOf(owner lineage.Owner) string {
	if owner.Kind == lineage.KindRepo {
		return owner.Root
	}
	return owner.Path
}
