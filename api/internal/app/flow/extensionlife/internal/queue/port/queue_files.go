package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
)

type QueueFiles interface {
	Pending(
		ctx context.Context,
	) (
		[]entry.QueueEntry,
		error,
	)
	Folder() (
		dir string,
		err error,
	)
}
