package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Writer interface {
	Upsert(specValue spec.Spec, expectedRev *uint64) (folder spec.Folder, err error)
	Remove(space, key string) error
	PutIcon(image []byte) (reference string, err error)
}

type Observer interface {
	Written(folder spec.Folder)
}
