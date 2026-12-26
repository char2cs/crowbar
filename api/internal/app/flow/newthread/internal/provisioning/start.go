package provisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
)

type Start interface {
	Run(
		ctx context.Context,
		in input.Launch,
	) (
		bool,
		error,
	)
}
