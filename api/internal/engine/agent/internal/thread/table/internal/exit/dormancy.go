package exit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Dormancy interface {
	AwaitDormant(
		ctx context.Context,
		threadID string,
	) (
		runner model.Runner,
		live bool,
		err error,
	)
	AwaitUnused(
		ctx context.Context,
		providerID string,
	) (
		used bool,
		err error,
	)
}
