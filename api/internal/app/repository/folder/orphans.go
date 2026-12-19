package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Orphans interface {
	RowsWithoutThread(
		ctx context.Context,
		space string,
		known []thread.ID,
	) (
		[]thread.ID,
		error,
	)
}
