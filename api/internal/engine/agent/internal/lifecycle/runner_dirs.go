package lifecycle

import "context"

type RunnerDirs interface {
	Create(
		dir string,
	) error
	Reap(
		ctx context.Context,
		home string,
		dir string,
	)
}
