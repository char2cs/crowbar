package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	kindFolder = "folder"
	kindThread = "thread"
	kindSpace  = "space"
	kindFile   = "file"
)

func encodeTarget(
	kind string,
	id string,
	path string,
) (
	target types.Target,
	err error,
) {
	switch kind {
	case kindFolder:
		return types.TargetFolder(id), nil
	case kindThread:
		return types.TargetThread(id), nil
	case kindSpace:
		return types.TargetSpace(id), nil
	case kindFile:
		return types.TargetFile([2]string{id, path}), nil
	}
	return types.Target{}, guest.Invalid("decoration: unknown target kind " + kind)
}
