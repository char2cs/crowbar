package folder

import (
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type Upserter interface {
	Upsert(
		spec hostfolder.Spec,
		expectedRev *uint64,
	) (
		folder hostfolder.Folder,
		err error,
	)
}
