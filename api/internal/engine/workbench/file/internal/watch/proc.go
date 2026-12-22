package watch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

type Proc interface {
	Start(
		ctx context.Context,
	) error
	Stop()
}

func NewFileProc(
	path string,
	emit func(change filechange.Type),
) Proc {
	return &fileWatcher{path: path, emit: emit, loopDone: make(chan struct{})}
}
