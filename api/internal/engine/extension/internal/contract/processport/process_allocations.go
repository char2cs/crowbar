package processport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ProcessAllocations interface {
	Allocated(
		ctx context.Context,
		extension extension.ID,
		spaceID string,
	) (
		[]string,
		error,
	)
}
