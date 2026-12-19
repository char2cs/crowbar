package branchout

import (
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type Folders interface {
	List(space string) (
		folders []hostfolder.Folder,
		err error,
	)
	Upsert(
		spec hostfolder.Spec,
		expectedRev *uint64,
	) (
		folder hostfolder.Folder,
		err error,
	)
	Remove(
		space string,
		key string,
	) error
}
