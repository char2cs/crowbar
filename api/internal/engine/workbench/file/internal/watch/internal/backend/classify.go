package backend

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func Classify(
	o stream.Op,
) domain.FileChangeType {
	if o&stream.OpCreate != 0 {
		return domain.FileChangeCreated
	}
	if o&stream.OpRemove != 0 {
		return domain.FileChangeDeleted
	}
	if o&stream.OpRename != 0 {
		return domain.FileChangeRenamed
	}
	return domain.FileChangeModified
}
