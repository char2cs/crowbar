package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

type Folders interface {
	List(space string) (
		folders []kind.Folder,
		err error,
	)
	SetState(
		space string,
		key string,
		state kind.State,
	) error
	Move(
		space string,
		key string,
		parent string,
	) error
}
