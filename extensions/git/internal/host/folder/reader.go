package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Reader interface {
	List(space string) (folders []spec.Folder, err error)
	AllocatePath(space, hint string) (path string, err error)
}
