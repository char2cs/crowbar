package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ProcessAllocations interface {
	Allocated(
		ctx context.Context,
		extension domain.ExtensionID,
		spaceID string,
	) (
		[]string,
		error,
	)
}
