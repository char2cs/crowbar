package runner

import (
	"context"
)

type Dirs interface {
	Create(
		dir string,
	) error
	Reap(
		ctx context.Context,
		home string,
		dir string,
	)
}
