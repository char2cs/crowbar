package integrate

import (
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type Folders interface {
	List(space string) (
		folders []hostfolder.Folder,
		err error,
	)
	SetState(
		space string,
		key string,
		state hostfolder.State,
	) error
	Move(
		space string,
		key string,
		parent string,
	) error
}
