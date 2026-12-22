package filesystemhost

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
)

func wireEntry(
	entry tree.Entry,
) (
	wired witfs.Entry,
) {
	return witfs.Entry{
		Name:       entry.Name,
		Dir:        entry.Kind == tree.KindDir,
		Size:       uint64(max(entry.Size, 0)),
		ModifiedMs: uint64(max(entry.ModTime.UnixMilli(), 0)),
	}
}
