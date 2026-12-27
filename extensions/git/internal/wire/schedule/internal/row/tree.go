package row

import (
	"slices"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Tree []spec.Folder

func (t Tree) ByID(id string) (
	found spec.Folder,
	ok bool,
) {
	at := slices.IndexFunc(t, func(candidate spec.Folder) bool { return candidate.ID == id })
	if at < 0 {
		return spec.Folder{}, false
	}
	return t[at], true
}

func (t Tree) ByKey(key string) (
	found spec.Folder,
	ok bool,
) {
	at := slices.IndexFunc(t, func(candidate spec.Folder) bool { return candidate.Spec.Key == key })
	if at < 0 {
		return spec.Folder{}, false
	}
	return t[at], true
}
