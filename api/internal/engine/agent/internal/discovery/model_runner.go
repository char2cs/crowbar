package discovery

import "context"

type ModelRunner interface {
	Run(
		ctx context.Context,
		argv []string,
	) (
		[]byte,
		error,
	)
}
