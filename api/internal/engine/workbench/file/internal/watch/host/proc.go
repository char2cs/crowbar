package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/file"
)

type Proc interface {
	Start(
		ctx context.Context,
	) error
	Stop()
}

type FileProcFactory func(
	path string,
	emit func(change domain.FileChangeType),
) Proc

func NewFileProc(
	path string,
	emit func(change domain.FileChangeType),
) Proc {
	return file.New(path, emit)
}
