package gitlink

import "context"

type Tree interface {
	Start(
		ctx context.Context,
	) error
	Retire()
	Stop()
}
