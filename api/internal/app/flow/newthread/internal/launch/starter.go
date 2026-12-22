package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/domain/event"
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
}
