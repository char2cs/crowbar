package runproc

import "context"

type Runner interface {
	Run(
		ctx context.Context,
		argv []string,
	) (
		[]byte,
		error,
	)
}
