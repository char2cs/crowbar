package port

import "context"

type ProbeRunner interface {
	Run(
		ctx context.Context,
		argv []string,
	) (
		[]byte,
		error,
	)
}
