package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type SwapRecords interface {
	Rollback(
		ctx context.Context,
		extension domain.ExtensionID,
	) error
}
