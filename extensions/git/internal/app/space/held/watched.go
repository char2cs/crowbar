package held

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type watched struct {
	folder.Reader
	folders *Folders
}

func (w watched) List(spaceID string) (
	folders []spec.Folder,
	err error,
) {
	return w.folders.read(w.Reader, spaceID)
}
