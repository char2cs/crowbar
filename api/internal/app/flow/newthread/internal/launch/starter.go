package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Starter interface {
	Run(
		ctx context.Context,
		in input.Launch,
	) (
		started bool,
		err error,
	)
	Heard(
		ctx context.Context,
		fact event.Fact,
	) error
	Restore(
		ctx context.Context,
		op domainoperation.Operation,
		held agent.Thread,
	) (
		started bool,
		err error,
	)
}
