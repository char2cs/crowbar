package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

type Runner interface {
	Run(
		ctx context.Context,
		spec launch.Spec,
	) (
		proc *Process,
		err error,
	)
	Drain(
		ctx context.Context,
		scope launch.StopScope,
	)
}
