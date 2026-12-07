package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Orphans interface {
	RowsWithoutThread(
		ctx context.Context,
		space string,
		known []domain.ThreadID,
	) (
		[]domain.ThreadID,
		error,
	)
}
