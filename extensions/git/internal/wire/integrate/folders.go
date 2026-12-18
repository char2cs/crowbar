package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Folders interface {
	List(space string) (
		folders []spec.Folder,
		err error,
	)
	SetState(
		space string,
		key string,
		state spec.State,
	) error
	Move(
		space string,
		key string,
		parent string,
	) error
}
