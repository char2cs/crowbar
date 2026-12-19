package folder

import (
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type Index interface {
	List(space string) (
		folders []hostfolder.Folder,
		err error,
	)
}
