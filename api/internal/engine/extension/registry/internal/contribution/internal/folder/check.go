package folder

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

func Check(folders Contribution) error {
	key := check.Member(check.KeyContrib, "folders")
	sources := check.Member(key, "icon-sources")
	ids := make([]string, 0, len(folders.IconSources))
	for index, source := range folders.IconSources {
		at := check.Element(sources, index)
		err := check.Fields(
			check.Field{Key: check.Member(at, "id"), Value: source.ID},
			check.Field{Key: check.Member(at, "label"), Value: source.Label},
			check.Field{Key: check.Member(at, "icon"), Value: source.Icon},
		)
		if err != nil {
			return err
		}
		ids = append(ids, source.ID)
	}
	return check.Duplicate(sources, ids)
}

func CheckRefs(
	folders Contribution,
	declared []string,
) error {
	key := check.Member(check.KeyContrib, "folders")
	err := check.Declared(check.Member(key, "rename"), folders.Rename, declared)
	if err != nil {
		return err
	}
	if err = check.Declared(check.Member(key, "icon"), folders.Icon, declared); err != nil {
		return err
	}
	return check.Declared(check.Member(key, "remove"), folders.Remove, declared)
}
