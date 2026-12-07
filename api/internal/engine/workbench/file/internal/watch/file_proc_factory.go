package watch

import "github.com/char2cs/crowbar/api/internal/domain"

type FileProcFactory func(
	path string,
	emit func(change domain.FileChangeType),
) Proc

func NewFileProc(
	path string,
	emit func(change domain.FileChangeType),
) Proc {
	return NewFileWatcher(path, emit)
}
