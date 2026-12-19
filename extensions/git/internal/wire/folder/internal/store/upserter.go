package store

import (
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Upserter interface {
	Upsert(
		spec domainspec.Spec,
		expectedRev *uint64,
	) (
		folder domainspec.Folder,
		err error,
	)
}
