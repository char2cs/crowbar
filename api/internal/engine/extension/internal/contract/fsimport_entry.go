package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func wireEntry(
	entry tree.Entry,
) (
	wired runtime.FsEntry,
) {
	return runtime.FsEntry{
		Name:       entry.Name,
		Dir:        entry.Kind == tree.KindDir,
		Size:       uint64(max(entry.Size, 0)),
		ModifiedMs: uint64(max(entry.ModTime.UnixMilli(), 0)),
	}
}
