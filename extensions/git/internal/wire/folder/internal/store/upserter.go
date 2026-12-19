package store

import (
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type Upserter interface {
	Upsert(
		spec domainfolder.Spec,
		expectedRev *uint64,
	) (
		folder domainfolder.Folder,
		err error,
	)
}
