package space

import (
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type FolderLister interface {
	List(space string) (folders []hostfolder.Folder, err error)
}
