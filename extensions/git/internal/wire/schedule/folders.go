package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Folders interface {
	List(space string) (
		folders []spec.Folder,
		err error,
	)
	Move(
		space string,
		key string,
		parent string,
	) error
}
