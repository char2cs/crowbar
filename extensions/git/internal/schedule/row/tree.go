package row

import "slices"

func ByKey(
	all []Folder,
	key string,
) (
	folder Folder,
	found bool,
) {
	at := slices.IndexFunc(all, func(candidate Folder) bool { return candidate.Key == key })
	if at < 0 {
		return Folder{}, false
	}
	return all[at], true
}

func ParentOf(
	all []Folder,
	target Folder,
) (
	parent Folder,
	found bool,
) {
	parent, found = ByKey(all, target.Parent)
	return parent, found && parent.Kind == KindWorktree
}

func RootOf(
	all []Folder,
	target Folder,
) Folder {
	for range all {
		parent, found := ParentOf(all, target)
		if !found {
			return target
		}
		target = parent
	}
	return target
}
