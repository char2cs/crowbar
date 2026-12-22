package supplier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	portoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

type Ledger interface {
	portoperation.Starter
	portoperation.Finisher
	portoperation.Lease

	End(
		ctx context.Context,
		owner extension.ID,
		name string,
	) error

	Take(
		owner extension.ID,
	) (
		ids []string,
	)
}
