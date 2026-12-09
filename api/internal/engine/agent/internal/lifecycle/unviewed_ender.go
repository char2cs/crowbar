package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type UnviewedEnder interface {
	Retire(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) (
		exited <-chan struct{},
		err error,
	)
}
