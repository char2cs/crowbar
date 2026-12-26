package ancestry

import (
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type FolderLister interface {
	List(space string) (folders []spec.Folder, err error)
}
