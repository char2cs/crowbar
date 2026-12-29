package settlement

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type BootOpSetup interface {
	Restore(
		ctx context.Context,
		op domainoperation.Operation,
		held agent.Thread,
	) (
		started bool,
		err error,
	)
}
