package row

import (
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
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
	Relabel(
		space string,
		key string,
		label string,
	) error
	Remove(
		space string,
		key string,
	) error
}
