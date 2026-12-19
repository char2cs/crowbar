package row

import (
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Folders interface {
	List(space string) (
		folders []domainspec.Folder,
		err error,
	)
	Upsert(
		spec domainspec.Spec,
		expectedRev *uint64,
	) (
		folder domainspec.Folder,
		err error,
	)
	Remove(
		space string,
		key string,
	) error
}
