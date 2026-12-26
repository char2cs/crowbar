package held

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type watchedWriter struct {
	folder.Writer
	folders *Folders
}

func (w watchedWriter) Upsert(
	written spec.Spec,
	expectedRev *uint64,
) (
	stored spec.Folder,
	err error,
) {
	defer w.folders.moved(written.SpaceID)
	return w.Writer.Upsert(written, expectedRev)
}

func (w watchedWriter) Remove(
	space string,
	key string,
) error {
	defer w.folders.moved(space)
	return w.Writer.Remove(space, key)
}
