package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
)

type Reader interface {
	List(space string) (folders []spec.Folder, err error)
	AllocatePath(space string, hint string) (path string, err error)
}
