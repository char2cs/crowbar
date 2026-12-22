package workdir

import (
	"context"
)

type RunnerTmpDirs interface {
	Create(
		dir string,
	) error

	Reap(
		ctx context.Context,
		home string,
		dir string,
	)
}
