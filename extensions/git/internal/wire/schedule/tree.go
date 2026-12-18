package schedule

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type tree []hostfolder.Folder

func (t tree) byID(id string) (
	found hostfolder.Folder,
	ok bool,
) {
	at := slices.IndexFunc(t, func(candidate hostfolder.Folder) bool { return candidate.ID == id })
	if at < 0 {
		return hostfolder.Folder{}, false
	}
	return t[at], true
}

func (t tree) byKey(key string) (
	found hostfolder.Folder,
	ok bool,
) {
	at := slices.IndexFunc(t, func(candidate hostfolder.Folder) bool { return candidate.Spec.Key == key })
	if at < 0 {
		return hostfolder.Folder{}, false
	}
	return t[at], true
}

func (t tree) under(key string) (keys []string) {
	keys = []string{key}
	for next := 0; next < len(keys); next++ {
		fresh := slices.DeleteFunc(t.userChildren(keys[next]), func(child string) bool { return slices.Contains(keys, child) })
		keys = append(keys, fresh...)
	}
	return keys
}

func (t tree) userChildren(parent string) (keys []string) {
	for _, candidate := range t {
		_, owned := owner.ParseKey(candidate.Spec.Key)
		child := candidate.Spec.Parent != nil && *candidate.Spec.Parent == parent
		if child && !owned {
			keys = append(keys, candidate.Spec.Key)
		}
	}
	return keys
}
