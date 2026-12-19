package option

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	kindFolder = "folder"
	kindThread = "thread"
	kindSpace  = "space"
	kindFile   = "file"
)

func EncodeTarget(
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
	return types.Target{}, problem.Invalid("decoration: unknown target kind " + kind)
}
