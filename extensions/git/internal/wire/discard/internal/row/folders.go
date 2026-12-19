package row

import (
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type Folders interface {
	List(space string) (
		folders []domainfolder.Folder,
		err error,
	)
	Upsert(
		spec domainfolder.Spec,
		expectedRev *uint64,
	) (
		folder domainfolder.Folder,
		err error,
	)
	Remove(
		space string,
		key string,
	) error
}
