package store

import (
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Upserter interface {
	Upsert(
		spec spec.Spec,
		expectedRev *uint64,
	) (
		folder spec.Folder,
		err error,
	)
}
