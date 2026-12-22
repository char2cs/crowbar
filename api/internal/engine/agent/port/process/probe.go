package process

import "context"

type Probe interface {
	Run(
		ctx context.Context,
		argv []string,
	) (
		[]byte,
		error,
	)
}
