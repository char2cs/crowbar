package setup

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
)

func (s *Session) Owner(key string) (
	owner lineage.Owner,
	found bool,
) {
	if key == "" {
		return lineage.Owner{}, false
	}
	return s.Deps.Keys.Parse(key)
}

func DirOf(owner lineage.Owner) string {
	if owner.Kind == lineage.KindRepo {
		return owner.Root
	}
	return owner.Path
}
