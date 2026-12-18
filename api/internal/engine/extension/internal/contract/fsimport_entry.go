package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func wireEntry(
	entry broker.Entry,
) (
	wired wit.FsEntry,
) {
	return wit.FsEntry{
		Name:       entry.Name,
		Dir:        entry.Kind == broker.KindDir,
		Size:       uint64(max(entry.Size, 0)),
		ModifiedMs: uint64(max(entry.ModTime.UnixMilli(), 0)),
	}
}
