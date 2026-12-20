package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
)

type Writer interface {
	Upsert(specValue spec.Spec, expectedRev *uint64) (folder spec.Folder, err error)
	Remove(space string, key string) error
	PutIcon(image []byte) (reference string, err error)
}
