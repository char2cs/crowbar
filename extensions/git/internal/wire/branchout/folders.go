package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Folders interface {
	List(space string) (
		folders []spec.Folder,
		err error,
	)
	Upsert(
		spec spec.Spec,
		expectedRev *uint64,
	) (
		folder spec.Folder,
		err error,
	)
	Remove(
		space string,
		key string,
	) error
}
