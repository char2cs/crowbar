package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Threads interface {
	Get(
		ctx context.Context,
		id thread.ID,
	) (
		info threadview.Info,
		err error,
	)
	InSpace(
		ctx context.Context,
		space string,
	) (
		infos []threadview.Info,
		err error,
	)
}
