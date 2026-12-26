package backend

import (
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func Classify(
	o stream.Op,
) filechange.Type {
	if o&stream.OpCreate != 0 {
		return filechange.Created
	}
	if o&stream.OpRemove != 0 {
		return filechange.Deleted
	}
	if o&stream.OpRename != 0 {
		return filechange.Renamed
	}
	return filechange.Modified
}
