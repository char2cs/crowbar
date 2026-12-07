package toolset

import "context"

type Registry interface {
	Extensions(
		ctx context.Context,
	) (
		[]Extension,
		error,
	)
}
