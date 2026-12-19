package watch

import (
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

type FileProcFactory func(
	path string,
	emit func(change filechange.Type),
) Proc

func NewFileProc(
	path string,
	emit func(change filechange.Type),
) Proc {
	return NewFileWatcher(path, emit)
}
