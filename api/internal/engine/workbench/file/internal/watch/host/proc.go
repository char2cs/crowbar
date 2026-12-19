package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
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
	emit func(change filechange.Type),
) Proc

func NewFileProc(
	path string,
	emit func(change filechange.Type),
) Proc {
	return file.New(path, emit)
}
