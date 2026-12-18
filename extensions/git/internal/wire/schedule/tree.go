package schedule

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type tree []spec.Folder

func (t tree) byID(id string) (
	found spec.Folder,
	ok bool,
) {
	at := slices.IndexFunc(t, func(candidate spec.Folder) bool { return candidate.ID == id })
	if at < 0 {
		return spec.Folder{}, false
	}
	return t[at], true
}

func (t tree) byKey(key string) (
	found spec.Folder,
	ok bool,
) {
	at := slices.IndexFunc(t, func(candidate spec.Folder) bool { return candidate.Spec.Key == key })
	if at < 0 {
		return spec.Folder{}, false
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
		_, owned := folder.ParseKey(candidate.Spec.Key)
		child := candidate.Spec.Parent != nil && *candidate.Spec.Parent == parent
		if child && !owned {
			keys = append(keys, candidate.Spec.Key)
		}
	}
	return keys
}
